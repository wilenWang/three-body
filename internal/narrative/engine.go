package narrative

import (
	"context"
	"math/rand"
	"strings"

	"github.com/wilenWang/three-body/internal/domain"
	"github.com/wilenWang/three-body/internal/llm"
)

// Engine 剧情引擎
type Engine struct {
	Provider llm.Provider
	rng      *rand.Rand
}

// NewEngine 构造
func NewEngine(p llm.Provider, seed int64) *Engine {
	return &Engine{Provider: p, rng: rand.New(rand.NewSource(seed))}
}

// RequestEvent 生成本回合事件;LLM 失败时返回兜底
func (e *Engine) RequestEvent(ctx context.Context, l *domain.Life) llm.Event {
	req := llm.EventReq{
		SystemPrompt:   SystemPrompt,
		CharacterCard:  BuildCharacterCard(l.Player),
		CurrentContext: BuildCurrentContext(l),
		Age:            l.Turn.Age,
		Season:         l.Turn.Season.String(),
	}
	ev, err := e.Provider.GenerateEvent(ctx, req)
	if err == nil && ev.Text != "" && len(ev.Choices) > 0 {
		return ev
	}
	// 兜底
	return e.fallback(l)
}

// RequestOutcome 玩家选择后的后果
func (e *Engine) RequestOutcome(ctx context.Context, l *domain.Life, ev llm.Event, choiceID string) llm.Outcome {
	label := ""
	for _, c := range ev.Choices {
		if c.ID == choiceID {
			label = c.Label
			break
		}
	}
	req := llm.OutcomeReq{
		SystemPrompt:   SystemPrompt,
		CharacterCard:  BuildCharacterCard(l.Player),
		CurrentContext: BuildCurrentContext(l),
		Event:          ev,
		ChoiceID:       choiceID,
		ChoiceLabel:    label,
	}
	oc, err := e.Provider.GenerateOutcome(ctx, req)
	if err == nil && oc.Narrative != "" {
		return oc
	}
	// 兜底
	return llm.Outcome{
		Narrative: "事已了结,你继续走自己的路。",
		ChronicleEntry: llm.ChronicleData{
			Category: ev.Category,
			Summary:  "遭遇一事,选择「" + label + "」",
			Tags:     ev.Tags,
		},
	}
}

// Apply 把 outcome 应用到 Life
func (e *Engine) Apply(l *domain.Life, ev llm.Event, choiceID string, oc llm.Outcome) {
	if len(oc.AttributeDelta) > 0 {
		l.ApplyAttributeDelta(oc.AttributeDelta)
	}
	if len(oc.FlagsSet) > 0 {
		l.SetFlags(oc.FlagsSet)
	}
	// 找选中的 label
	label := choiceID
	for _, c := range ev.Choices {
		if c.ID == choiceID {
			label = c.Label
			break
		}
	}
	full := strings.TrimSpace(ev.Text + "\n\n" + oc.Narrative)
	l.Chronicle.Append(domain.ChronicleEntry{
		Age:         l.Turn.Age,
		Season:      l.Turn.Season,
		Category:    domain.EventCategory(oc.ChronicleEntry.Category),
		Summary:     oc.ChronicleEntry.Summary,
		FullText:    full,
		EventText:   ev.Text,
		Choice:      label,
		Consequence: oc.Narrative,
		Tags:        oc.ChronicleEntry.Tags,
		Fixed:       oc.Special == "death" || oc.Special == "marriage",
	})
	if oc.Special == "death" {
		l.Player.Alive = false
	}
}

// Prologue 复活开场白
func (e *Engine) Prologue(ctx context.Context, l *domain.Life) string {
	txt, err := e.Provider.GeneratePrologue(ctx, BuildCharacterCard(l.Player))
	if err != nil || txt == "" {
		return "你自梦中醒来,发觉自己身处一个陌生的时代。"
	}
	return txt
}
