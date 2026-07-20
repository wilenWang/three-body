package providers

import (
	"context"
	"testing"

	"github.com/wilenWang/three-body/internal/llm"
)

func TestFakeBasicFlow(t *testing.T) {
	f := NewFake()
	ctx := context.Background()
	if f.Name() != "fake" {
		t.Error("name")
	}
	if err := f.Ping(ctx); err != nil {
		t.Error("ping")
	}
	ev, err := f.GenerateEvent(ctx, llm.EventReq{Age: 20, Season: "春"})
	if err != nil || ev.Text == "" || len(ev.Choices) < 2 {
		t.Errorf("bad event: %+v err=%v", ev, err)
	}
	oc, err := f.GenerateOutcome(ctx, llm.OutcomeReq{ChoiceID: "A", ChoiceLabel: "冷静应对"})
	if err != nil || oc.Narrative == "" {
		t.Errorf("bad outcome: %+v err=%v", oc, err)
	}
	prolog, _ := f.GeneratePrologue(ctx, "")
	if prolog == "" {
		t.Error("empty prologue")
	}
	polished, _ := f.PolishBiography(ctx, "raw")
	if polished == "" {
		t.Error("empty polish")
	}
}

func TestFakeInjected(t *testing.T) {
	f := NewFake()
	f.NextEvent = &llm.Event{EventID: "x", Text: "hi", Choices: []llm.Choice{{ID: "A", Label: "yes"}}}
	ev, _ := f.GenerateEvent(context.Background(), llm.EventReq{})
	if ev.EventID != "x" {
		t.Error("inject event")
	}
	f.NextOutcome = &llm.Outcome{Narrative: "n"}
	oc, _ := f.GenerateOutcome(context.Background(), llm.OutcomeReq{})
	if oc.Narrative != "n" {
		t.Error("inject outcome")
	}
}
