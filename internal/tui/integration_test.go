package tui

import (
	"context"
	"testing"
	"time"

	"github.com/wilenWang/three-body/internal/bazi"
	"github.com/wilenWang/three-body/internal/domain"
	"github.com/wilenWang/three-body/internal/llm"
	"github.com/wilenWang/three-body/internal/llm/providers"
	"github.com/wilenWang/three-body/internal/narrative"
)

// TestGameLoopWithFakeProvider 模拟主游戏循环 5 回合:请求事件 -> apply -> advance
func TestGameLoopWithFakeProvider(t *testing.T) {
	b, a := bazi.Derive(time.Date(1990, 5, 20, 14, 30, 0, 0, time.Local))
	p := domain.Player{
		BaZi: b, Attributes: a, Dynasty: domain.DynastySong, SocialClass: domain.ClassScholar,
		Name: "test", Gender: domain.GenderMale, Alive: true,
	}
	life := domain.NewLife(p, 42)
	fake := providers.NewFake()
	eng := narrative.NewEngine(fake, 42)
	ctx := context.Background()

	for i := 0; i < 20; i++ {
		ev := eng.RequestEvent(ctx, life)
		if ev.Text == "" {
			t.Fatalf("empty event at turn %d", i)
		}
		oc := eng.RequestOutcome(ctx, life, ev, ev.Choices[0].ID)
		eng.Apply(life, ev, ev.Choices[0].ID, oc)
		life.Advance()
	}
	if len(life.Chronicle.Entries) != 20 {
		t.Errorf("chronicle: %d", len(life.Chronicle.Entries))
	}
	if life.Turn.Age < 6 { // 20 season = 5 year → age 6
		t.Errorf("age not advanced: %d", life.Turn.Age)
	}
}

// TestForceDeath 验证 special=death 能让 Alive=false
func TestForceDeath(t *testing.T) {
	b, a := bazi.Derive(time.Date(1990, 5, 20, 14, 30, 0, 0, time.Local))
	p := domain.Player{BaZi: b, Attributes: a, Dynasty: domain.DynastyTang, Name: "t", Alive: true}
	life := domain.NewLife(p, 42)
	fake := providers.NewFake()
	fake.NextOutcome = &llm.Outcome{
		Narrative: "溘然长逝。",
		ChronicleEntry: llm.ChronicleData{
			Category: "death", Summary: "寿终",
		},
		Special: "death",
	}
	eng := narrative.NewEngine(fake, 42)
	ev := eng.RequestEvent(context.Background(), life)
	oc := eng.RequestOutcome(context.Background(), life, ev, "A")
	eng.Apply(life, ev, "A", oc)
	if life.Player.Alive {
		t.Error("should be dead")
	}
}
