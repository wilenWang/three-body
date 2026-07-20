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

// httpJSON 通用 POST JSON,返回 response body
func httpJSON(ctx context.Context, method, url string, headers map[string]string, body any) ([]byte, error) {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, url, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("http %d: %s", resp.StatusCode, truncate(string(data), 300))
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
