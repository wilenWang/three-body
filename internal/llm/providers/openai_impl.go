package providers

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/wilenWang/three-body/internal/llm"
)

// OpenAI provider (OpenAI Chat Completions)
type OpenAI struct {
	APIKey      string
	Model       string
	BaseURL     string
	Temperature *float64
}

func NewOpenAI(apiKey, model, baseURL string, temperature *float64) *OpenAI {
	if model == "" {
		model = "gpt-4o-mini"
	}
	if baseURL == "" {
		baseURL = "https://api.openai.com"
	}
	return &OpenAI{APIKey: apiKey, Model: model, BaseURL: baseURL, Temperature: temperature}
}

func (o *OpenAI) Name() string { return "openai" }

type openaiMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openaiReq struct {
	Model       string      `json:"model"`
	Messages    []openaiMsg `json:"messages"`
	MaxTokens   int         `json:"max_tokens,omitempty"`
	Temperature *float64    `json:"temperature,omitempty"`
}

type openaiResp struct {
	Choices []struct {
		Message openaiMsg `json:"message"`
	} `json:"choices"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (o *OpenAI) chat(ctx context.Context, system, user string, maxTokens int) (string, error) {
	if o.APIKey == "" {
		return "", errors.New("openai: empty api key")
	}
	body := openaiReq{
		Model: o.Model,
		Messages: []openaiMsg{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		MaxTokens: maxTokens,
	}
	if o.Temperature != nil {
		body.Temperature = o.Temperature
	}
	headers := map[string]string{"Authorization": "Bearer " + o.APIKey}
	data, err := httpJSON(ctx, "POST", o.BaseURL+"/v1/chat/completions", headers, body)
	if err != nil {
		return "", err
	}
	var r openaiResp
	if err := json.Unmarshal(data, &r); err != nil {
		return "", err
	}
	if r.Error.Message != "" {
		return "", errors.New(r.Error.Message)
	}
	if len(r.Choices) == 0 {
		return "", errors.New("empty response")
	}
	return r.Choices[0].Message.Content, nil
}

func (o *OpenAI) Ping(ctx context.Context) error {
	_, err := o.chat(ctx, "", "Reply OK", 32)
	return err
}

func (o *OpenAI) GenerateEvent(ctx context.Context, req llm.EventReq) (llm.Event, error) {
	txt, err := o.chat(ctx, SystemPromptText, eventPromptFor(req), 600)
	if err != nil {
		return llm.Event{}, err
	}
	ev, err := parseEvent(txt)
	if err != nil {
		txt2, err2 := o.chat(ctx, SystemPromptText,
			eventPromptFor(req)+"\n\n(前一次输出格式错误:"+err.Error()+")", 600)
		if err2 != nil {
			return llm.Event{}, err2
		}
		return parseEvent(txt2)
	}
	return ev, nil
}

func (o *OpenAI) GenerateOutcome(ctx context.Context, req llm.OutcomeReq) (llm.Outcome, error) {
	txt, err := o.chat(ctx, SystemPromptText, outcomePromptFor(req), 600)
	if err != nil {
		return llm.Outcome{}, err
	}
	oc, err := parseOutcome(txt)
	if err != nil {
		txt2, err2 := o.chat(ctx, SystemPromptText,
			outcomePromptFor(req)+"\n\n(前一次输出格式错误:"+err.Error()+")", 600)
		if err2 != nil {
			return llm.Outcome{}, err2
		}
		return parseOutcome(txt2)
	}
	return oc, nil
}

func (o *OpenAI) GeneratePrologue(ctx context.Context, card string) (string, error) {
	prompt := "以下是玩家的人物卡:\n" + card + "\n\n请写 100 字以内的开场白,交代出生地、家世、朝代年号。古典白话。直接输出正文。"
	return o.chat(ctx, SystemPromptText, prompt, 400)
}

func (o *OpenAI) PolishBiography(ctx context.Context, raw string) (string, error) {
	prompt := "将以下人物大事记润色成一篇流畅的古典白话传记,分卷少年/及冠/壮年/晚年。保留时间、人物、事件不改。\n\n" + raw
	return o.chat(ctx, SystemPromptText, prompt, 4000)
}
