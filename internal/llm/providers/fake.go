package providers

import (
	"context"
	"fmt"

	"github.com/wilenWang/three-body/internal/llm"
)

// Fake 确定性 fake provider,用于测试与 dev
type Fake struct {
	counter int
	// 可注入固定返回
	NextEvent   *llm.Event
	NextOutcome *llm.Outcome
	// 强制 Special = death 的年龄
	DieAtAge int
}

func NewFake() *Fake { return &Fake{} }

func (f *Fake) Name() string { return "fake" }

func (f *Fake) Ping(ctx context.Context) error { return nil }

func (f *Fake) GenerateEvent(ctx context.Context, req llm.EventReq) (llm.Event, error) {
	if f.NextEvent != nil {
		e := *f.NextEvent
		f.NextEvent = nil
		return e, nil
	}
	f.counter++
	return llm.Event{
		EventID:  fmt.Sprintf("fake_%d", f.counter),
		Category: "other",
		Text:     fmt.Sprintf("时值%s,你已%d岁,遇一奇事,不知如何是好。", req.Season, req.Age),
		Choices: []llm.Choice{
			{ID: "A", Label: "冷静应对", Hint: "意志考验"},
			{ID: "B", Label: "退避三舍", Hint: "损气运"},
			{ID: "C", Label: "求助他人", Hint: "耗魅力"},
		},
		Tags: []string{"日常"},
	}, nil
}

func (f *Fake) GenerateOutcome(ctx context.Context, req llm.OutcomeReq) (llm.Outcome, error) {
	if f.NextOutcome != nil {
		o := *f.NextOutcome
		f.NextOutcome = nil
		return o, nil
	}
	special := ""
	// 简单规则:如果选 B,损气运;如果 counter 到指定年龄 -> death(在 engine 层通过 flags 传)
	delta := map[string]int{}
	switch req.ChoiceID {
	case "A":
		delta["willpower"] = 2
	case "B":
		delta["fortune"] = -3
	case "C":
		delta["charisma"] = -2
	}
	return llm.Outcome{
		Narrative:      fmt.Sprintf("你选择了「%s」,事态渐平。", req.ChoiceLabel),
		AttributeDelta: delta,
		ChronicleEntry: llm.ChronicleData{
			Category: "other",
			Summary:  fmt.Sprintf("选择:%s", req.ChoiceLabel),
			Tags:     []string{"日常"},
		},
		Special: special,
	}, nil
}

func (f *Fake) GeneratePrologue(ctx context.Context, card string) (string, error) {
	return "你自梦中醒来,发觉自己身处一个陌生的时代。窗外炊烟袅袅,街上人语喧喧。你不由怔立良久,方才想起自己的身份。", nil
}

func (f *Fake) PolishBiography(ctx context.Context, raw string) (string, error) {
	return "[润色后的古文版本]\n" + raw, nil
}
