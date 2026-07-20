package domain

import "testing"

func TestApplyAttributeDelta(t *testing.T) {
	l := &Life{}
	l.Player.Attributes.Constitution = 50
	l.ApplyAttributeDelta(map[string]int{"constitution": 10, "intellect": 5, "unknown": 100})
	if l.Player.Attributes.Constitution != 60 {
		t.Errorf("constitution: %d", l.Player.Attributes.Constitution)
	}
	if l.Player.Attributes.Intellect != 5 {
		t.Errorf("intellect: %d", l.Player.Attributes.Intellect)
	}
	// clamp lower
	l.ApplyAttributeDelta(map[string]int{"constitution": -1000})
	if l.Player.Attributes.Constitution != 0 {
		t.Errorf("clamp low: %d", l.Player.Attributes.Constitution)
	}
	// clamp upper
	l.ApplyAttributeDelta(map[string]int{"constitution": 10000})
	if l.Player.Attributes.Constitution != 100 {
		t.Errorf("clamp high: %d", l.Player.Attributes.Constitution)
	}
}

func TestSetFlags(t *testing.T) {
	l := &Life{}
	l.SetFlags(map[string]any{"married": true, "rank": "从六品"})
	if l.Flags["married"] != true || l.Flags["rank"] != "从六品" {
		t.Errorf("flags not set: %v", l.Flags)
	}
	l.SetFlags(map[string]any{"married": nil})
	if _, ok := l.Flags["married"]; ok {
		t.Error("nil should delete")
	}
}

func TestAdvance(t *testing.T) {
	l := NewLife(Player{}, 42)
	if l.Turn.Season != SeasonSpring || l.Turn.Year != 1 {
		t.Errorf("initial: %+v", l.Turn)
	}
	l.Advance()
	l.Advance()
	l.Advance()
	if l.Turn.Season != SeasonWinter || l.Turn.Year != 1 {
		t.Errorf("after 3: %+v", l.Turn)
	}
	l.Advance()
	if l.Turn.Season != SeasonSpring || l.Turn.Year != 2 || l.Turn.Age != 2 {
		t.Errorf("after 4: %+v", l.Turn)
	}
}
