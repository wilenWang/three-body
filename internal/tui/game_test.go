package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/wilenWang/three-body/internal/domain"
	"github.com/wilenWang/three-body/internal/dynasty"
	"github.com/wilenWang/three-body/internal/llm"
	"github.com/wilenWang/three-body/internal/save"
)

func testGameLife() *domain.Life {
	p := domain.Player{
		Name: "测试", Gender: domain.GenderMale, Dynasty: domain.DynastyMing,
		SocialClass: domain.ClassScholar, Alive: true,
	}
	return domain.NewLife(p, 42)
}

// scrollTestGame 造一个含 10 段单行历史、贴底跟随的 Game(高度兜底 8 → maxTop=2)
func scrollTestGame(state gameState) *Game {
	g := &Game{shared: &SharedState{}, state: state, followBottom: true}
	for i := 0; i < 10; i++ {
		g.segments = append(g.segments, segment{kind: segEvent, text: "床前明月光疑是地上霜床前明月光疑是地上霜"})
	}
	return g
}

// TestGameScrollKeys 验证 PgUp/PgDn 与鼠标滚轮的锚定式滚动:上滚锚定顶行、回到底部恢复跟随
func TestGameScrollKeys(t *testing.T) {
	g := scrollTestGame(gsAwaitPick) // maxTop = 2
	g.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	if g.followBottom || g.topLine != 0 {
		t.Errorf("pgup 后 followBottom=%v topLine=%d, want false/0(锚定并钳到顶)", g.followBottom, g.topLine)
	}
	g.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if !g.followBottom {
		t.Errorf("pgdown 回到底部后应恢复贴底跟随")
	}
	// 贴底时 pgdown 无副作用
	g.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if !g.followBottom || g.topLine != 0 {
		t.Errorf("贴底 pgdown 后 followBottom=%v topLine=%d, want true/0", g.followBottom, g.topLine)
	}
	// 打字机播放中也可滚屏
	g2 := scrollTestGame(gsShowText)
	g2.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	if g2.followBottom {
		t.Errorf("gsShowText 下 pgup 应锚定退出贴底")
	}
	// 鼠标滚轮:一次 3 行;maxTop=2,滚 3 行钳到 0
	g3 := scrollTestGame(gsAwaitPick)
	g3.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp})
	if g3.followBottom || g3.topLine != 0 {
		t.Errorf("滚轮上翻后 followBottom=%v topLine=%d, want false/0", g3.followBottom, g3.topLine)
	}
	g3.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown})
	if !g3.followBottom {
		t.Errorf("滚轮下翻到底后应恢复贴底跟随")
	}
}

// TestGameScrollAnchoredOnNewEvent 验证上滚阅读时新内容到达不改变玩家视角(顶行行号锚定)
func TestGameScrollAnchoredOnNewEvent(t *testing.T) {
	g := scrollTestGame(gsAwaitPick)
	g.shared.Life = testGameLife()
	g.Update(tea.KeyMsg{Type: tea.KeyPgUp}) // 退出贴底,锚定
	g.topLine = 1                           // 锚到第 1 行
	w := TVContentWidth(g.shared.Width) - 2
	before := g.renderNovelLines(w)[1]
	g.Update(gameEventMsg{ev: llm.Event{Text: "新事件"}})
	if g.followBottom || g.topLine != 1 {
		t.Fatalf("新事件后 followBottom=%v topLine=%d, want false/1(视角不动)", g.followBottom, g.topLine)
	}
	after := g.renderNovelLines(w)[1]
	if after != before {
		t.Errorf("新事件后顶行内容变化: %q → %q", before, after)
	}
}

// TestSpaceFastForward 验证空格快进后下一 tick 恰好沉淀一次并转入等选
func TestSpaceFastForward(t *testing.T) {
	g := &Game{shared: &SharedState{Life: testGameLife()}, state: gsShowText, liveText: "你好世界"}
	g.Update(tea.KeyMsg{Type: tea.KeySpace})
	if g.liveShown != 4 {
		t.Fatalf("空格后 liveShown = %d, want 4", g.liveShown)
	}
	g.Update(gameTickMsg{})
	if g.state != gsAwaitPick {
		t.Errorf("快进后 tick state = %d, want gsAwaitPick(%d)", g.state, gsAwaitPick)
	}
	if len(g.segments) != 1 || g.segments[0].kind != segEvent || g.segments[0].text != "你好世界" {
		t.Errorf("segments = %+v, want 1 条事件段「你好世界」", g.segments)
	}
	// 转入等选后再按空格不应重复沉淀
	g.Update(tea.KeyMsg{Type: tea.KeySpace})
	if len(g.segments) != 1 {
		t.Errorf("重复空格后 segments 数 = %d, want 1", len(g.segments))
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
	if !g.followBottom {
		t.Errorf("Init 重建历史后应贴底跟随")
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

// TestEraDesc 验证朝代内相对年份 → 公元纪年的换算
func TestEraDesc(t *testing.T) {
	cases := []struct {
		info dynasty.Info
		year int
		want string
	}{
		{dynasty.Info{Name: "秦", EraStart: -221}, 1, "公元前221年"},
		{dynasty.Info{Name: "秦", EraStart: -221}, 30, "公元前192年"},
		{dynasty.Info{Name: "唐", EraStart: 618}, 1, "公元618年"},
		{dynasty.Info{Name: "唐", EraStart: 618}, 50, "公元667年"},
		{dynasty.Info{Name: "?", EraStart: 0}, 3, "第3年"},
	}
	for _, c := range cases {
		if got := eraDesc(c.info, c.year); got != c.want {
			t.Errorf("eraDesc(%s, %d) = %q, want %q", c.info.Name, c.year, got, c.want)
		}
	}
}

// TestSaveCurrentAssignsSlot 首次存档自动分配 slot 并回填;已有 slot 时原地覆盖
func TestSaveCurrentAssignsSlot(t *testing.T) {
	t.Setenv("THREE_BODY_HOME", t.TempDir())
	g := &Game{shared: &SharedState{Life: testGameLife(), Meta: save.Meta{}}}
	if err := g.saveCurrent(false); err != nil {
		t.Fatal(err)
	}
	if g.shared.Slot != "save_001" {
		t.Errorf("slot = %q, want save_001", g.shared.Slot)
	}
	if err := g.saveCurrent(false); err != nil {
		t.Fatal(err)
	}
	if g.shared.Slot != "save_001" {
		t.Errorf("覆盖保存后 slot = %q, want save_001", g.shared.Slot)
	}
}
