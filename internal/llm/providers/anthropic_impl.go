package providers

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/wilenWang/three-body/internal/llm"
)

// Anthropic Claude API provider
type Anthropic struct {
	APIKey  string
	Model   string
	BaseURL string
}

// NewAnthropic 构造
func NewAnthropic(apiKey, model, baseURL string) *Anthropic {
	if model == "" {
		model = "claude-sonnet-5"
	}
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}
	return &Anthropic{APIKey: apiKey, Model: model, BaseURL: baseURL}
}

func (a *Anthropic) Name() string { return "anthropic" }

type anthropicMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicReq struct {
	Model     string         `json:"model"`
	MaxTokens int            `json:"max_tokens"`
	System    string         `json:"system,omitempty"`
	Messages  []anthropicMsg `json:"messages"`
}

type anthropicResp struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (a *Anthropic) chat(ctx context.Context, system, user string, maxTokens int) (string, error) {
	if a.APIKey == "" {
		return "", errors.New("anthropic: empty api key")
	}
	body := anthropicReq{
		Model:     a.Model,
		MaxTokens: maxTokens,
		System:    system,
		Messages:  []anthropicMsg{{Role: "user", Content: user}},
	}
	headers := map[string]string{
		"x-api-key":         a.APIKey,
		"anthropic-version": "2023-06-01",
	}
	data, err := httpJSON(ctx, "POST", a.BaseURL+"/v1/messages", headers, body)
	if err != nil {
		return "", err
	}
	var r anthropicResp
	if err := json.Unmarshal(data, &r); err != nil {
		return "", err
	}
	if r.Error.Message != "" {
		return "", errors.New(r.Error.Message)
	}
	if len(r.Content) == 0 {
		return "", errors.New("empty response")
	}
	return r.Content[0].Text, nil
}

func (a *Anthropic) Ping(ctx context.Context) error {
	_, err := a.chat(ctx, "", "Reply with a single word: OK", 10)
	return err
}

func (a *Anthropic) GenerateEvent(ctx context.Context, req llm.EventReq) (llm.Event, error) {
	txt, err := a.chat(ctx, SystemPromptText, eventPromptFor(req), 600)
	if err != nil {
		return llm.Event{}, err
	}
	ev, err := parseEvent(txt)
	if err != nil {
		// 重试 1 次
		txt2, err2 := a.chat(ctx, SystemPromptText,
			eventPromptFor(req)+"\n\n(前一次输出格式错误:"+err.Error()+",请严格返回 JSON)", 600)
		if err2 != nil {
			return llm.Event{}, err2
		}
		return parseEvent(txt2)
	}
	return ev, nil
}

func (a *Anthropic) GenerateOutcome(ctx context.Context, req llm.OutcomeReq) (llm.Outcome, error) {
	txt, err := a.chat(ctx, SystemPromptText, outcomePromptFor(req), 600)
	if err != nil {
		return llm.Outcome{}, err
	}
	oc, err := parseOutcome(txt)
	if err != nil {
		txt2, err2 := a.chat(ctx, SystemPromptText,
			outcomePromptFor(req)+"\n\n(前一次输出格式错误:"+err.Error()+",请严格返回 JSON)", 600)
		if err2 != nil {
			return llm.Outcome{}, err2
		}
		return parseOutcome(txt2)
	}
	return oc, nil
}

func (a *Anthropic) GeneratePrologue(ctx context.Context, card string) (string, error) {
	prompt := "以下是玩家的人物卡:\n" + card + "\n\n" +
		"请写 100 字以内的开场白,交代出生地、家世、朝代年号(如\"某某帝某某年\")。古典白话,写实。不要 Markdown,直接输出正文。"
	return a.chat(ctx, SystemPromptText, prompt, 400)
}

func (a *Anthropic) PolishBiography(ctx context.Context, raw string) (string, error) {
	prompt := "将以下人物大事记润色成一篇流畅的古典白话传记,分卷少年/及冠/壮年/晚年。保留时间、人物、事件不改。\n\n" + raw
	return a.chat(ctx, SystemPromptText, prompt, 4000)
}
