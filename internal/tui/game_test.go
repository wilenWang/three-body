package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/wilenWang/three-body/internal/domain"
	"github.com/wilenWang/three-body/internal/llm"
)

func testGameLife() *domain.Life {
	p := domain.Player{
		Name: "测试", Gender: domain.GenderMale, Dynasty: domain.DynastyMing,
		SocialClass: domain.ClassScholar, Alive: true,
	}
	return domain.NewLife(p, 42)
}

// TestGameScrollKeys 验证 PgUp/PgDn 与鼠标滚轮调整「距底部偏移」,各状态下均可滚屏
func TestGameScrollKeys(t *testing.T) {
	g := &Game{shared: &SharedState{}, state: gsAwaitPick}
	g.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	if g.scrollOffset != g.novelHeight() {
		t.Errorf("pgup 后 scrollOffset = %d, want %d", g.scrollOffset, g.novelHeight())
	}
	g.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if g.scrollOffset != 0 {
		t.Errorf("pgdown 后 scrollOffset = %d, want 0", g.scrollOffset)
	}
	// 底部再往下翻保持 0
	g.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if g.scrollOffset != 0 {
		t.Errorf("底部 pgdown 后 scrollOffset = %d, want 0", g.scrollOffset)
	}
	// 打字机播放中也可滚屏
	g2 := &Game{shared: &SharedState{}, state: gsShowText}
	g2.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	if g2.scrollOffset != g2.novelHeight() {
		t.Errorf("gsShowText 下 pgup 应滚动, got %d", g2.scrollOffset)
	}
	// 鼠标滚轮:一次 3 行
	g3 := &Game{shared: &SharedState{}, state: gsAwaitPick}
	g3.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp})
	if g3.scrollOffset != 3 {
		t.Errorf("滚轮上翻后 scrollOffset = %d, want 3", g3.scrollOffset)
	}
	g3.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown})
	if g3.scrollOffset != 0 {
		t.Errorf("滚轮下翻后 scrollOffset = %d, want 0", g3.scrollOffset)
	}
}

// TestGameScrollKeptOnNewEvent 验证新事件到达时保持玩家滚动视角,并追加回合标题段
func TestGameScrollKeptOnNewEvent(t *testing.T) {
	g := &Game{shared: &SharedState{Life: testGameLife()}, state: gsAwaitPick, scrollOffset: 5}
	g.Update(gameEventMsg{ev: llm.Event{Text: "新事件"}})
	if g.scrollOffset != 5 {
		t.Errorf("新事件后 scrollOffset = %d, want 5(保持视角)", g.scrollOffset)
	}
	if len(g.segments) != 1 || g.segments[0].kind != segHeader {
		t.Fatalf("新事件后 segments = %+v, want 1 条标题段", g.segments)
	}
	if g.state != gsShowText || g.liveText != "新事件" {
		t.Errorf("state = %d, liveText = %q; want gsShowText + 新事件", g.state, g.liveText)
	}
}

// TestSettleLive 验证打字机播完后当前段沉淀进历史
func TestSettleLive(t *testing.T) {
	g := &Game{
		shared: &SharedState{Life: testGameLife()},
		state:  gsShowText, liveText: "你好", liveShown: 2,
	}
	g.Update(gameTickMsg{})
	if g.state != gsAwaitPick {
		t.Errorf("tick 后 state = %d, want gsAwaitPick(%d)", g.state, gsAwaitPick)
	}
	if len(g.segments) != 1 || g.segments[0].kind != segEvent || g.segments[0].text != "你好" {
		t.Errorf("segments = %+v, want 1 条事件段「你好」", g.segments)
	}
	if g.liveText != "" || g.liveShown != 0 {
		t.Errorf("沉淀后 liveText = %q, liveShown = %d; want 空", g.liveText, g.liveShown)
	}
}

// TestPickAppendsChoice 验证确认选择后追加选择段(存选项 label)
func TestPickAppendsChoice(t *testing.T) {
	g := &Game{
		shared: &SharedState{},
		state:  gsAwaitPick,
		event: llm.Event{Choices: []llm.Choice{
			{ID: "A", Label: "冷静应对"},
			{ID: "B", Label: "退避三舍"},
		}},
		choiceIdx: 1,
	}
	g.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if g.state != gsGenOut {
		t.Errorf("state = %d, want gsGenOut(%d)", g.state, gsGenOut)
	}
	if len(g.segments) != 1 || g.segments[0].kind != segChoice || g.segments[0].text != "退避三舍" {
		t.Errorf("segments = %+v, want 1 条选择段「退避三舍」", g.segments)
	}
}

// TestRebuildHistory 验证 Init 从大事记重建滚动历史,含旧档(无 EventText)降级
func TestRebuildHistory(t *testing.T) {
	life := testGameLife()
	life.Chronicle.Append(domain.ChronicleEntry{
		Age: 15, Season: domain.SeasonSpring,
		EventText:   "村口来了一位游方道士。",
		Choice:      "上前搭话",
		Consequence: "道士赠你一本残破拳谱。",
	})
	life.Chronicle.Append(domain.ChronicleEntry{
		Age: 15, Season: domain.SeasonSummer,
		FullText: "夏日大旱。\n\n你随父亲祈雨。", // 旧档:无 EventText
		Choice:   "随父祈雨",
	})
	g := &Game{shared: &SharedState{Life: life}}
	_ = g.Init()
	want := []struct {
		kind segKind
		text string
	}{
		{segHeader, "15岁 · 春"},
		{segEvent, "村口来了一位游方道士。"},
		{segChoice, "上前搭话"},
		{segOutcome, "道士赠你一本残破拳谱。"},
		{segHeader, "15岁 · 夏"},
		{segEvent, "夏日大旱。\n\n你随父亲祈雨。"},
		{segChoice, "随父祈雨"},
	}
	if len(g.segments) != len(want) {
		t.Fatalf("segments 数 = %d, want %d: %+v", len(g.segments), len(want), g.segments)
	}
	for i, w := range want {
		if g.segments[i].kind != w.kind || g.segments[i].text != w.text {
			t.Errorf("segments[%d] = %+v, want %+v", i, g.segments[i], w)
		}
	}
	if g.state != gsGenEvent {
		t.Errorf("Init 后 state = %d, want gsGenEvent(%d)", g.state, gsGenEvent)
	}
}

// TestGameViewFitsTerminal 锁定 View 在最常见终端尺寸下不破框、不超高
func TestGameViewFitsTerminal(t *testing.T) {
	life := testGameLife()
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
