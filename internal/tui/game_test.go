package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilenWang/three-body/internal/llm"
)

// TestGameScrollKeys 验证 PgUp/PgDown 仅在等选状态下调整文本滚动偏移
func TestGameScrollKeys(t *testing.T) {
	g := &Game{shared: &SharedState{}, state: gsAwaitPick}
	g.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if g.textOffset != g.textHeight() {
		t.Errorf("pgdown 后 textOffset = %d, want %d", g.textOffset, g.textHeight())
	}
	g.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	if g.textOffset != 0 {
		t.Errorf("pgup 后 textOffset = %d, want 0", g.textOffset)
	}
	// 顶部再往上翻保持 0
	g.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	if g.textOffset != 0 {
		t.Errorf("顶部 pgup 后 textOffset = %d, want 0", g.textOffset)
	}
	// 打字机播放中不响应滚屏
	g2 := &Game{shared: &SharedState{}, state: gsShowText}
	g2.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if g2.textOffset != 0 {
		t.Errorf("gsShowText 下 pgdown 不应滚动, got %d", g2.textOffset)
	}
}

// TestGameScrollResetOnNewEvent 验证新事件/新结局会重置滚动偏移
func TestGameScrollResetOnNewEvent(t *testing.T) {
	g := &Game{shared: &SharedState{}, state: gsAwaitPick, textOffset: 5}
	g.Update(gameEventMsg{ev: llm.Event{Text: "新事件"}})
	if g.textOffset != 0 {
		t.Errorf("新事件后 textOffset = %d, want 0", g.textOffset)
	}
	g.state = gsAwaitPick
	g.textOffset = 3
	g.Update(gameOutcomeMsg{oc: llm.Outcome{Narrative: "结局"}})
	if g.textOffset != 0 {
		t.Errorf("新结局后 textOffset = %d, want 0", g.textOffset)
	}
}
