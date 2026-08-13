package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wilenWang/three-body/internal/llm"
)

func TestJSONExtract(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{`{"a":1}`, `{"a":1}`},
		{"prefix `{\"a\":1}` suffix", `{"a":1}`},
		{"```json\n{\"a\":1}\n```", `{"a":1}`},
		{"no json here", ""},
	}
	for _, c := range cases {
		if got := jsonExtract(c.in); got != c.want {
			t.Errorf("in=%q got=%q want=%q", c.in, got, c.want)
		}
	}
}

func TestParseEvent(t *testing.T) {
	txt := `{"event_id":"e1","category":"other","text":"hi","choices":[{"id":"A","label":"go"}]}`
	e, err := parseEvent(txt)
	if err != nil {
		t.Fatal(err)
	}
	if e.EventID != "e1" || len(e.Choices) != 1 {
		t.Errorf("parsed: %+v", e)
	}
	if _, err := parseEvent("garbage"); err == nil {
		t.Error("expected error")
	}
	if _, err := parseEvent(`{"text":""}`); err == nil {
		t.Error("expected error for incomplete")
	}
}

func TestParseOutcome(t *testing.T) {
	txt := `{"narrative":"ok","chronicle_entry":{"summary":"s"}}`
	o, err := parseOutcome(txt)
	if err != nil {
		t.Fatal(err)
	}
	if o.Narrative != "ok" {
		t.Error("parsed")
	}
	if _, err := parseOutcome(`{"narrative":""}`); err == nil {
		t.Error("expected error")
	}
}

// TestAnthropicHTTP 使用 httptest 打桩验证请求/解析
func TestAnthropicHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "sk-xx" {
			t.Errorf("api-key header missing")
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		resp := map[string]any{
			"content": []map[string]any{
				{"type": "text", "text": `{"event_id":"e1","category":"other","text":"你路过市集。","choices":[{"id":"A","label":"进入"}]}`},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()
	p := NewAnthropic("sk-xx", "test-model", srv.URL)
	ev, err := p.GenerateEvent(context.Background(), llm.EventReq{Age: 20, Season: "春"})
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventID != "e1" {
		t.Errorf("event: %+v", ev)
	}
	if p.Name() != "anthropic" {
		t.Error("name")
	}
}

func TestOpenAIHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			t.Errorf("auth header missing")
		}
		resp := map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": `{"narrative":"事已了。","chronicle_entry":{"summary":"归家"}}`}},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()
	p := NewOpenAI("sk-xx", "test-model", srv.URL, nil)
	oc, err := p.GenerateOutcome(context.Background(), llm.OutcomeReq{ChoiceID: "A", ChoiceLabel: "回家"})
	if err != nil {
		t.Fatal(err)
	}
	if oc.Narrative == "" {
		t.Error("empty")
	}
	if p.Name() != "openai" {
		t.Error("name")
	}
}

func TestDeepseekName(t *testing.T) {
	p := NewDeepseek("k", "", "", nil)
	if p.Name() != "deepseek" {
		t.Error("name")
	}
	if p.Model == "" {
		t.Error("default model")
	}
}

func TestAnthropicEmptyKey(t *testing.T) {
	p := NewAnthropic("", "m", "http://localhost")
	if err := p.Ping(context.Background()); err == nil {
		t.Error("expected error on empty key")
	}
}

func TestAnthropicProloguePolish(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{
			"content": []map[string]any{
				{"type": "text", "text": "生于宋真宗天禧四年春。"},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()
	p := NewAnthropic("k", "m", srv.URL)
	got, err := p.GeneratePrologue(context.Background(), "card")
	if err != nil || got == "" {
		t.Errorf("prologue: %v %q", err, got)
	}
	got, err = p.PolishBiography(context.Background(), "raw")
	if err != nil || got == "" {
		t.Errorf("polish: %v %q", err, got)
	}
	if err := p.Ping(context.Background()); err != nil {
		t.Errorf("ping: %v", err)
	}
}

// fastRetry 把重试间隔压到 1ms,测试不退避等待
func fastRetry() func() {
	old := retryBackoff
	retryBackoff = []time.Duration{time.Millisecond, time.Millisecond}
	return func() { retryBackoff = old }
}

// TestHTTPRetryTransientThenSuccess 5xx 两次后成功 → 共 3 次请求
func TestHTTPRetryTransientThenSuccess(t *testing.T) {
	defer fastRetry()()
	var mu sync.Mutex
	count := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		count++
		n := count
		mu.Unlock()
		if n < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	data, err := httpJSON(context.Background(), "POST", srv.URL, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"ok":true}` {
		t.Errorf("data = %q", data)
	}
	if count != 3 {
		t.Errorf("requests = %d, want 3(首请求 + 2 次重试)", count)
	}
}

// TestHTTPNoRetryOnClientError 4xx 不重试
func TestHTTPNoRetryOnClientError(t *testing.T) {
	defer fastRetry()()
	count := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()
	if _, err := httpJSON(context.Background(), "POST", srv.URL, nil, nil); err == nil {
		t.Fatal("expected error")
	}
	if count != 1 {
		t.Errorf("requests = %d, want 1(4xx 不重试)", count)
	}
}

// TestHTTPRetryGivesUp 一直 500 → 用尽重试次数后返回错误
func TestHTTPRetryGivesUp(t *testing.T) {
	defer fastRetry()()
	count := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	if _, err := httpJSON(context.Background(), "POST", srv.URL, nil, nil); err == nil {
		t.Fatal("expected error")
	}
	if count != 3 {
		t.Errorf("requests = %d, want 3(首请求 + 2 次重试)", count)
	}
}
