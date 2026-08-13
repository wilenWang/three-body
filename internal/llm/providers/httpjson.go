package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/wilenWang/three-body/internal/llm"
)

// SystemPromptText 与 narrative.SystemPrompt 保持同步(此处复制以避免循环依赖)
const SystemPromptText = `你是一位为文字冒险游戏生成剧情的作者。
风格:古典白话,简洁,写实,不滥用成语。
规则:严格按 JSON 输出;每个事件叙述不超过 120 字;选项 2-4 个,后果差异明显。
禁止:使用现代词汇(如"电话"、"公司")、跨朝代人物、破碎的 JSON。
输出必须是且仅是一个合法的 JSON 对象,不要额外解释、不要 Markdown 代码块。`

// jsonExtract 从 LLM 响应文本中提取第一个合法 JSON 对象
func jsonExtract(s string) string {
	s = strings.TrimSpace(s)
	// 去掉 ``` 包裹
	if strings.HasPrefix(s, "```") {
		if i := strings.Index(s, "\n"); i > 0 {
			s = s[i+1:]
		}
		s = strings.TrimSuffix(s, "```")
		s = strings.TrimSpace(s)
	}
	// 找第一个 { 和最后一个 }
	l := strings.Index(s, "{")
	r := strings.LastIndex(s, "}")
	if l < 0 || r < 0 || r <= l {
		return ""
	}
	return s[l : r+1]
}

// parseEvent 从 LLM 文本中解析 Event
func parseEvent(txt string) (llm.Event, error) {
	jt := jsonExtract(txt)
	if jt == "" {
		return llm.Event{}, errors.New("no JSON found")
	}
	var e llm.Event
	if err := json.Unmarshal([]byte(jt), &e); err != nil {
		return llm.Event{}, err
	}
	if e.Text == "" || len(e.Choices) == 0 {
		return llm.Event{}, errors.New("incomplete event")
	}
	return e, nil
}

// parseOutcome 从 LLM 文本中解析 Outcome
func parseOutcome(txt string) (llm.Outcome, error) {
	jt := jsonExtract(txt)
	if jt == "" {
		return llm.Outcome{}, errors.New("no JSON found")
	}
	var o llm.Outcome
	if err := json.Unmarshal([]byte(jt), &o); err != nil {
		return llm.Outcome{}, err
	}
	if o.Narrative == "" {
		return llm.Outcome{}, errors.New("empty narrative")
	}
	return o, nil
}

// sharedHTTPClient 全局复用连接池(keep-alive),避免每次请求新建 client
var sharedHTTPClient = &http.Client{Timeout: 60 * time.Second}

// retryBackoff 瞬态失败(网络错误/429/5xx)的重试等待间隔
var retryBackoff = []time.Duration{500 * time.Millisecond, time.Second}

// transientError 标记瞬态失败,httpJSON 据此退避重试
type transientError struct{ err error }

func (e *transientError) Error() string { return e.err.Error() }
func (e *transientError) Unwrap() error { return e.err }

// isTransientStatus 可重试的 HTTP 状态码
func isTransientStatus(code int) bool {
	return code == http.StatusTooManyRequests ||
		code == http.StatusInternalServerError ||
		code == http.StatusBadGateway ||
		code == http.StatusServiceUnavailable ||
		code == http.StatusGatewayTimeout
}

// httpJSON 通用 POST JSON,返回 response body;对瞬态失败按 retryBackoff 退避重试
func httpJSON(ctx context.Context, method, url string, headers map[string]string, body any) ([]byte, error) {
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return nil, err
		}
	}
	for attempt := 0; ; attempt++ {
		data, err := postOnce(ctx, method, url, headers, payload)
		if err == nil {
			return data, nil
		}
		var te *transientError
		if !errors.As(err, &te) || attempt >= len(retryBackoff) {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(retryBackoff[attempt]):
		}
	}
}

// postOnce 单次 HTTP 请求;传输层错误与可重试状态码包装为 transientError
func postOnce(ctx context.Context, method, url string, headers map[string]string, payload []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := sharedHTTPClient.Do(req)
	if err != nil {
		return nil, &transientError{err}
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &transientError{err}
	}
	if resp.StatusCode >= 400 {
		err = fmt.Errorf("http %d: %s", resp.StatusCode, truncate(string(data), 300))
		if isTransientStatus(resp.StatusCode) {
			return nil, &transientError{err}
		}
		return nil, err
	}
	return data, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// eventPromptFor 组装事件请求(用户 message 内容)
func eventPromptFor(req llm.EventReq) string {
	return fmt.Sprintf(`%s

【人物卡】
%s

【当前】
%s

【任务】生成一个 %s %d岁 时的事件,严格按以下 JSON 输出,不要额外解释,不要 Markdown:
{
  "event_id": "字符串id",
  "category": "childhood|education|career|marriage|family|health|fortune|other",
  "text": "≤120字的叙述",
  "choices": [
    {"id": "A", "label": "选项文字", "hint": "简短提示"},
    {"id": "B", "label": "..."}
  ],
  "tags": ["标签1","标签2"]
}`, req.SystemPrompt, req.CharacterCard, req.CurrentContext, req.Season, req.Age)
}

// outcomePromptFor 组装后果请求
func outcomePromptFor(req llm.OutcomeReq) string {
	evText := req.Event.Text
	return fmt.Sprintf(`%s

【人物卡】
%s

【当前】
%s

【上一事件】
%s

玩家选择:%s(%s)

【任务】生成本次选择的后果,严格 JSON 输出,不要 Markdown:
{
  "narrative": "≤120字",
  "attribute_delta": {"constitution":0,"intellect":0,"charisma":0,"willpower":0,"fortune":0,"wealth":0},
  "flags_set": {},
  "chronicle_entry": {"category":"...","summary":"≤40字","tags":["..."]},
  "special": null
}
special 可为 "death"|"marriage"|"great_fortune"|null,依情境决定。`,
		req.SystemPrompt, req.CharacterCard, req.CurrentContext, evText, req.ChoiceID, req.ChoiceLabel)
}
