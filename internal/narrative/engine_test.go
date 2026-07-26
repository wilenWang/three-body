package narrative

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/wilenWang/three-body/internal/bazi"
	"github.com/wilenWang/three-body/internal/domain"
	"github.com/wilenWang/three-body/internal/llm"
	"github.com/wilenWang/three-body/internal/llm/providers"
)

func mkLife(t *testing.T) *domain.Life {
	t.Helper()
	b, a := bazi.Derive(time.Date(1990, 5, 20, 14, 30, 0, 0, time.Local))
	p := domain.Player{
		BaZi: b, Attributes: a,
		Dynasty: domain.DynastySong, Gender: domain.GenderMale, Name: "李某",
		SocialClass: domain.ClassScholar, Alive: true,
	}
	return domain.NewLife(p, 42)
}

func TestEngineRequestApply(t *testing.T) {
	l := mkLife(t)
	eng := NewEngine(providers.NewFake(), 1)
	ctx := context.Background()

	ev := eng.RequestEvent(ctx, l)
	if ev.Text == "" || len(ev.Choices) == 0 {
		t.Fatal("empty event")
	}
	oc := eng.RequestOutcome(ctx, l, ev, "A")
	before := l.Player.Attributes
	eng.Apply(l, ev, "A", oc)
	if len(l.Chronicle.Entries) != 1 {
		t.Errorf("chronicle entries=%d", len(l.Chronicle.Entries))
	}
	if l.Player.Attributes == before {
		t.Log("attributes unchanged (ok if no delta)")
	}
}

func TestEngineDeath(t *testing.T) {
	l := mkLife(t)
	fake := providers.NewFake()
	fake.NextOutcome = &llm.Outcome{
		Narrative: "你溘然长逝。",
		ChronicleEntry: llm.ChronicleData{
			Category: "death", Summary: "寿终正寝",
		},
		Special: "death",
	}
	eng := NewEngine(fake, 1)
	ev := llm.Event{Choices: []llm.Choice{{ID: "A", Label: "顺其自然"}}}
	oc := eng.RequestOutcome(context.Background(), l, ev, "A")
	eng.Apply(l, ev, "A", oc)
	if l.Player.Alive {
		t.Error("player should be dead")
	}
}

func TestPromptContainsCharacterInfo(t *testing.T) {
	l := mkLife(t)
	card := BuildCharacterCard(l.Player)
	if !strings.Contains(card, "李某") || !strings.Contains(card, "宋") {
		t.Errorf("card missing basics: %s", card)
	}
	if !strings.Contains(card, "四柱") {
		t.Error("card missing 四柱")
	}
	ctx := BuildCurrentContext(l)
	if !strings.Contains(ctx, "岁") {
		t.Errorf("context missing age: %s", ctx)
	}
}

func TestFallbackByAge(t *testing.T) {
	l := mkLife(t)
	l.Turn.Age = 8
	eng := NewEngine(providers.NewFake(), 1)
	ev := eng.fallback(l)
	if len(ev.Choices) == 0 {
		t.Error("fallback empty")
	}
}

func TestEngineFallbackWhenProviderFails(t *testing.T) {
	l := mkLife(t)
	fake := providers.NewFake()
	// 注入空 Event(返回 empty 会走 fallback)
	fake.NextEvent = &llm.Event{}
	eng := NewEngine(fake, 1)
	ev := eng.RequestEvent(context.Background(), l)
	if ev.Text == "" {
		t.Error("fallback should provide text")
	}
}

func TestPrologue(t *testing.T) {
	l := mkLife(t)
	eng := NewEngine(providers.NewFake(), 1)
	p := eng.Prologue(context.Background(), l)
	if p == "" {
		t.Error("prologue empty")
	}
}

// TestApplyStoresEventText 验证 Apply 把事件原文单独存入条目(供小说式历史重建)
func TestApplyStoresEventText(t *testing.T) {
	l := mkLife(t)
	eng := NewEngine(providers.NewFake(), 1)
	ev := llm.Event{
		Text:    "村口来了一位游方道士。",
		Choices: []llm.Choice{{ID: "A", Label: "上前搭话"}},
	}
	oc := llm.Outcome{Narrative: "道士赠你一本残破拳谱。"}
	eng.Apply(l, ev, "A", oc)
	if len(l.Chronicle.Entries) != 1 {
		t.Fatalf("entries=%d, want 1", len(l.Chronicle.Entries))
	}
	e := l.Chronicle.Entries[0]
	if e.EventText != "村口来了一位游方道士。" {
		t.Errorf("EventText = %q, want %q", e.EventText, "村口来了一位游方道士。")
	}
	if e.Consequence != "道士赠你一本残破拳谱。" {
		t.Errorf("Consequence = %q, want %q", e.Consequence, "道士赠你一本残破拳谱。")
	}
}
