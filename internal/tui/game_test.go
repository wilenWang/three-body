package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/wilenWang/three-body/internal/domain"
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

// TestGameViewFitsTerminal 锁定 View 在最常见终端尺寸下不破框、不超高
func TestGameViewFitsTerminal(t *testing.T) {
	p := domain.Player{
		Name: "测试", Gender: domain.GenderMale, Dynasty: domain.DynastyMing,
		SocialClass: domain.ClassScholar, Alive: true,
	}
	life := domain.NewLife(p, 42)
	g := &Game{
		shared: &SharedState{Life: life, Width: 80, Height: 24},
		state:  gsAwaitPick,
		event: llm.Event{
			Text: "床前明月光,疑是地上霜。举头望明月,低头思故乡。",
			Choices: []llm.Choice{
				{ID: "A", Label: "冷静应对", Hint: "意志考验"},
				{ID: "B", Label: "退避三舍", Hint: "损气运"},
				{ID: "C", Label: "求助他人", Hint: "耗魅力"},
				{ID: "D", Label: "静观其变"},
			},
		},
	}
	out := g.View()
	lines := strings.Split(out, "\n")
	if len(lines) > 24 {
		t.Errorf("80x24 下 View 行数 = %d, want ≤ 24", len(lines))
	}
	for i, ln := range lines {
		if w := lipgloss.Width(ln); w > 80 {
			t.Errorf("第 %d 行宽度 = %d, want ≤ 80", i, w)
		}
	}
}
