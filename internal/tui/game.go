package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/wilenWang/three-body/internal/domain"
	"github.com/wilenWang/three-body/internal/dynasty"
	"github.com/wilenWang/three-body/internal/llm"
	"github.com/wilenWang/three-body/internal/save"
)

type gameState int

const (
	gsIdle      gameState = iota // 等待生成事件
	gsGenEvent                   // 等待 LLM 响应
	gsShowText                   // 打字机播放事件
	gsAwaitPick                  // 已展示完事件,等玩家选择
	gsGenOut                     // 等 outcome
	gsShowOut                    // 播 outcome 打字机
	gsDone                       // 一回合结束,准备推进
)

type Game struct {
	shared  *SharedState
	state   gameState
	event   llm.Event
	outcome llm.Outcome

	segments []segment // 已沉淀的小说历史段落,只增不改
	// 打字机:正在播放的当前段(事件或结局)
	liveText  string
	liveShown int

	choiceIdx int
	// followBottom 为 true 时小说区贴底跟随最新;为 false 时 topLine 锚定视口顶行的绝对行号,
	// 历史增长不影响玩家当前阅读位置
	followBottom bool
	topLine      int
	err          string
	pickID       string

	// 小说区渲染缓存:已沉淀段落的渲染结果。段落只增不改,增量追加;
	// 打字机 tick 只重渲当前段,避免每帧全量重排历史
	settledWidth int
	settledCount int
	settledLines []string
}

func NewGame(s *SharedState) *Game { return &Game{shared: s} }

func (g *Game) Init() tea.Cmd {
	g.state = gsIdle
	g.err = ""
	g.rebuildHistory()
	return g.startTurn()
}

// rebuildHistory 从大事记重建小说历史(读档或从大事记返回时调用);
// 旧档条目无 EventText 时用 FullText(已含事件+结局)整块降级显示
func (g *Game) rebuildHistory() {
	g.segments = nil
	g.liveText, g.liveShown = "", 0
	g.followBottom = true
	g.topLine = 0
	l := g.shared.Life
	if l == nil {
		return
	}
	for _, e := range l.Chronicle.Entries {
		g.segments = append(g.segments, segment{kind: segHeader, text: headerText(e.Age, e.Season)})
		switch {
		case e.EventText != "":
			g.segments = append(g.segments, segment{kind: segEvent, text: e.EventText})
			if e.Choice != "" {
				g.segments = append(g.segments, segment{kind: segChoice, text: e.Choice})
			}
			if e.Consequence != "" {
				g.segments = append(g.segments, segment{kind: segOutcome, text: e.Consequence})
			}
		case e.FullText != "":
			g.segments = append(g.segments, segment{kind: segEvent, text: e.FullText})
			if e.Choice != "" {
				g.segments = append(g.segments, segment{kind: segChoice, text: e.Choice})
			}
		case e.Summary != "":
			g.segments = append(g.segments, segment{kind: segEvent, text: e.Summary})
		}
	}
}

type gameEventMsg struct {
	ev  llm.Event
	err error
}
type gameOutcomeMsg struct {
	oc  llm.Outcome
	err error
}
type gameTickMsg struct{}

func (g *Game) startTurn() tea.Cmd {
	if g.shared.Life == nil || !g.shared.Life.Player.Alive {
		return SwitchTo(ScreenDeath)
	}
	// 年龄超过 100 → 强制寿终
	if g.shared.Life.Turn.Age > 100 {
		g.shared.Life.Player.Alive = false
		return SwitchTo(ScreenDeath)
	}
	// 引擎在主循环内就绪,避免与请求 goroutine 竞争共享状态
	if g.shared.Engine == nil {
		g.shared.EnsureLifeInit(g.shared.Life.Player)
	}
	g.state = gsGenEvent
	return g.fetchEvent()
}

func (g *Game) fetchEvent() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		ev := g.shared.Engine.RequestEvent(ctx, g.shared.Life)
		g.shared.LLMCalls.Add(1)
		return gameEventMsg{ev: ev}
	}
}

func (g *Game) fetchOutcome(choiceID string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		oc := g.shared.Engine.RequestOutcome(ctx, g.shared.Life, g.event, choiceID)
		g.shared.LLMCalls.Add(1)
		return gameOutcomeMsg{oc: oc}
	}
}

func (g *Game) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case gameEventMsg:
		g.event = m.ev
		l := g.shared.Life
		g.segments = append(g.segments, segment{kind: segHeader, text: headerText(l.Turn.Age, l.Turn.Season)})
		g.liveText = m.ev.Text
		g.liveShown = 0
		g.state = gsShowText
		return g, tickGame(g.shared.tickSpeed())
	case gameOutcomeMsg:
		g.outcome = m.oc
		g.liveText = m.oc.Narrative
		g.liveShown = 0
		g.state = gsShowOut
		return g, tickGame(g.shared.tickSpeed())
	case gameTickMsg:
		if g.state == gsShowText || g.state == gsShowOut {
			rs := []rune(g.liveText)
			if g.liveShown < len(rs) {
				g.liveShown++
				return g, tickGame(g.shared.tickSpeed())
			}
			// 播完:沉淀进历史
			g.settleLive()
			if g.state == gsShowText {
				g.state = gsAwaitPick
			} else {
				return g, g.applyAndAdvance()
			}
		}
	case tea.KeyMsg:
		return g.handleKey(m)
	case tea.MouseMsg:
		if m.Action == tea.MouseActionPress {
			switch m.Button {
			case tea.MouseButtonWheelUp:
				g.scrollUp(3)
			case tea.MouseButtonWheelDown:
				g.scrollDown(3)
			}
		}
	}
	return g, nil
}

// settleLive 把播放完毕的当前段沉淀进小说历史
func (g *Game) settleLive() {
	kind := segEvent
	if g.state == gsShowOut {
		kind = segOutcome
	}
	if g.liveText != "" {
		g.segments = append(g.segments, segment{kind: kind, text: g.liveText})
	}
	g.liveText, g.liveShown = "", 0
}

// maxTop 小说区顶行可取的最大行号(内容不足一屏时为 0)
func (g *Game) maxTop() int {
	total := len(g.renderNovelLines(TVContentWidth(g.shared.Width) - 2))
	if m := total - g.novelHeight(); m > 0 {
		return m
	}
	return 0
}

// scrollUp 向上翻历史:贴底状态时先锚定当前视口,再上移 n 行
func (g *Game) scrollUp(n int) {
	if g.followBottom {
		g.topLine = g.maxTop()
		g.followBottom = false
	}
	g.topLine -= n
	if g.topLine < 0 {
		g.topLine = 0
	}
}

// scrollDown 向底部方向翻 n 行;到达底部后恢复贴底跟随
func (g *Game) scrollDown(n int) {
	if g.followBottom {
		return
	}
	g.topLine += n
	if g.topLine >= g.maxTop() {
		g.followBottom = true
		g.topLine = 0
	}
}

func (g *Game) handleKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "ctrl+h":
		return g, SwitchTo(ScreenChronicle)
	case "ctrl+s":
		return g, g.saveCmd(true)
	case "ctrl+q":
		return g, tea.Sequence(g.saveCmd(false), SwitchTo(ScreenWelcome))
	case " ", "space":
		// 加速打字机
		if g.state == gsShowText || g.state == gsShowOut {
			g.liveShown = len([]rune(g.liveText))
		}
	case "up", "k":
		if g.state == gsAwaitPick {
			if g.choiceIdx > 0 {
				g.choiceIdx--
			}
		} else {
			g.scrollUp(1)
		}
	case "down", "j":
		if g.state == gsAwaitPick {
			if g.choiceIdx < len(g.event.Choices)-1 {
				g.choiceIdx++
			}
		} else {
			g.scrollDown(1)
		}
	case "pgup":
		g.scrollUp(g.novelHeight())
	case "pgdown":
		g.scrollDown(g.novelHeight())
	case "enter":
		if g.state == gsAwaitPick {
			return g, g.pick(g.event.Choices[g.choiceIdx].ID)
		}
	case "a", "A":
		return g.quickPick("A")
	case "b", "B":
		return g.quickPick("B")
	case "c", "C":
		return g.quickPick("C")
	case "d", "D":
		return g.quickPick("D")
	}
	return g, nil
}

func (g *Game) quickPick(id string) (tea.Model, tea.Cmd) {
	if g.state != gsAwaitPick {
		return g, nil
	}
	for _, c := range g.event.Choices {
		if c.ID == id {
			return g, g.pick(id)
		}
	}
	return g, nil
}

func (g *Game) pick(id string) tea.Cmd {
	g.pickID = id
	label := id
	for _, c := range g.event.Choices {
		if c.ID == id {
			label = c.Label
			break
		}
	}
	g.segments = append(g.segments, segment{kind: segChoice, text: label})
	g.state = gsGenOut
	return g.fetchOutcome(id)
}

func (g *Game) applyAndAdvance() tea.Cmd {
	g.shared.Engine.Apply(g.shared.Life, g.event, g.pickID, g.outcome)
	if !g.shared.Life.Player.Alive {
		_ = g.saveCurrent(false)
		return SwitchTo(ScreenDeath)
	}
	g.shared.Life.Advance()
	// 自动存档
	if g.shared.Config == nil || g.shared.Config.Preferences.AutoSave {
		_ = g.saveCurrent(false)
	}
	// 下一回合
	return g.startTurn()
}

func (g *Game) saveCmd(userTriggered bool) tea.Cmd {
	return func() tea.Msg {
		if err := g.saveCurrent(userTriggered); err != nil {
			return ErrorMsg{Err: err}
		}
		if userTriggered {
			return InfoMsg{Text: "已保存"}
		}
		return nil
	}
}

func (g *Game) saveCurrent(newSlot bool) error {
	slot := g.shared.Slot
	if newSlot || slot == "" {
		slot = "" // 让 Save 自动分配
	}
	snap := &save.Snapshot{
		Life: *g.shared.Life,
		Meta: g.shared.Meta,
	}
	snap.Meta.LLMCalls = int(g.shared.LLMCalls.Load())
	snap.Meta.PlaytimeSeconds = int(time.Since(g.shared.StartTime).Seconds())
	path, err := save.Save(slot, snap)
	if err != nil {
		return err
	}
	if slot == "" {
		// 自动分配 slot 后,从返回路径反推 slot(用 filepath.Base,兼容 Windows 分隔符)
		g.shared.Slot = strings.TrimSuffix(filepath.Base(path), ".json")
	}
	return nil
}

func (g *Game) View() string {
	if g.shared.Life == nil {
		return "no life"
	}
	l := g.shared.Life
	cw := TVContentWidth(g.shared.Width)
	nh := g.novelHeight()

	var content []string
	// 状态区(2 行)+ 分隔线
	content = append(content, strings.Split(g.renderStatus(l), "\n")...)
	content = append(content, strings.Repeat("─", cw))

	// 小说滚动区:历史段落 + 打字机当前段;followBottom 贴底跟随,否则锚定 topLine,右缘 ▲▼ 指示
	lines := g.renderNovelLines(cw - 2)
	total := len(lines)
	top := total - nh // followBottom:贴底
	if top < 0 {
		top = 0
	}
	if !g.followBottom {
		top = clampOffset(g.topLine, total, nh)
	}
	for i := 0; i < nh; i++ {
		line := ""
		if idx := top + i; idx < total {
			line = lines[idx]
		}
		ind := " "
		if i == 0 && top > 0 {
			ind = "▲"
		}
		if i == nh-1 && top+nh < total {
			ind = "▼"
		}
		content = append(content, padLine(line, cw-2)+" "+ind)
	}

	// 选项区
	if g.state == gsAwaitPick {
		content = append(content, strings.Repeat("─", cw))
		for i, c := range g.event.Choices {
			line := fmt.Sprintf("  %s. %s", c.ID, c.Label)
			if c.Hint != "" {
				line += "   " + Muted.Render("("+c.Hint+")")
			}
			if i == g.choiceIdx {
				line = Select.Render("▶" + line[1:])
			} else {
				line = lipgloss.NewStyle().Foreground(Colors.Text).Render(line)
			}
			content = append(content, line)
		}
	}

	// 提示行
	content = append(content, strings.Repeat("─", cw), Muted.Render(g.hintLine()))
	return RenderTV(g.shared.Width, content)
}

// renderNovelLines 把历史段落与打字机当前段渲染为固定宽度的显示行。
// 已沉淀段落只增不改 → 渲染结果增量缓存;每帧只重渲打字机当前段(内容短),避免全量重排历史。
func (g *Game) renderNovelLines(width int) []string {
	// 1) 已沉淀部分:宽度变化或历史被重建(rebuildHistory)时整体重置,否则只补渲染新增段落
	if width != g.settledWidth || g.settledCount > len(g.segments) {
		g.settledWidth = width
		g.settledCount = 0
		g.settledLines = g.settledLines[:0]
	}
	for i := g.settledCount; i < len(g.segments); i++ {
		g.settledLines = append(g.settledLines, renderSegment(g.segments[i], width)...)
	}
	g.settledCount = len(g.segments)

	// 2) 当前段:等待提示或打字机前缀,每帧可能变化,单独渲染
	var live []string
	switch g.state {
	case gsIdle, gsGenEvent:
		live = []string{Muted.Render("正在推演此季命运……")}
	case gsGenOut:
		live = []string{Muted.Render("命运推演中……")}
	case gsShowText, gsShowOut:
		rs := []rune(g.liveText)
		shown := g.liveShown
		if shown > len(rs) {
			shown = len(rs)
		}
		kind := segEvent
		if g.state == gsShowOut {
			kind = segOutcome
		}
		live = renderSegment(segment{kind: kind, text: string(rs[:shown])}, width)
	}
	out := make([]string, 0, len(g.settledLines)+len(live))
	out = append(out, g.settledLines...)
	return append(out, live...)
}

func (g *Game) hintLine() string {
	switch g.state {
	case gsShowText, gsShowOut:
		return "Space 加速  PgUp/Dn 滚屏  Ctrl+H 大事记  Ctrl+S 存档  Ctrl+Q 退出"
	case gsAwaitPick:
		return "↑↓选择 Enter确认  PgUp/Dn 滚屏  Ctrl+H 大事记  Ctrl+S 存档  Ctrl+Q 退出"
	}
	return "PgUp/Dn 滚屏  Ctrl+H 大事记  Ctrl+S 存档  Ctrl+Q 退出"
}

// novelHeight 返回小说滚动区行数:终端高度减去固定开销 17 行
// (内容固定 10:状态2+分隔1+选项分隔1+选项4+分隔1+提示1;
// RenderTV 外壳 7:天线2+外框2+屏幕框2+支脚1),下限 3;h<=0 时按 8 兜底
func (g *Game) novelHeight() int {
	const def = 8
	h := g.shared.Height
	if h <= 0 {
		return def
	}
	v := h - 17
	if v < 3 {
		return 3
	}
	return v
}

func (g *Game) renderStatus(l *domain.Life) string {
	info := dynasty.InfoOf(l.Player.Dynasty)
	a := l.Player.Attributes
	line1 := fmt.Sprintf("%s · %s · %d岁 · %s %s",
		l.Player.Name, l.Player.Gender,
		l.Turn.Age, info.Name+"朝 "+eraDesc(info, l.Turn.Year), l.Turn.Season)
	line2 := fmt.Sprintf("体%d 智%d 魅%d 意%d 运%d 财%d",
		a.Constitution, a.Intellect, a.Charisma, a.Willpower, a.Fortune, a.Wealth)
	// 关键 flags
	extras := []string{}
	if v, ok := l.Flags["marriage"]; ok {
		extras = append(extras, fmt.Sprintf("婚:%v", v))
	}
	if v, ok := l.Flags["official_rank"]; ok {
		extras = append(extras, fmt.Sprintf("官:%v", v))
	}
	if v, ok := l.Flags["children"]; ok {
		extras = append(extras, fmt.Sprintf("子:%v", v))
	}
	class := "[" + l.Player.SocialClass.String() + "]"
	if len(extras) > 0 {
		return Title.Render(line1) + "  " + Muted.Render(class) + "\n" +
			Sub.Render(line2) + "   " + Muted.Render(strings.Join(extras, "  "))
	}
	return Title.Render(line1) + "  " + Muted.Render(class) + "\n" + Sub.Render(line2)
}

// eraDesc 把朝代内相对年份换算成公元纪年显示(朝代起止年为粗略值,
// 人生超出朝代年限时按相对年外推;未知朝代兜底显示朝代内年份)
func eraDesc(info dynasty.Info, year int) string {
	switch {
	case info.EraStart > 0:
		return fmt.Sprintf("公元%d年", info.EraStart+year-1)
	case info.EraStart < 0:
		// 数据用常规纪年:-221 即公元前221年
		x := -info.EraStart - (year - 1)
		if x <= 0 {
			// 人生超出朝代年限,外推会穿零,退回相对年
			return fmt.Sprintf("第%d年", year)
		}
		return fmt.Sprintf("公元前%d年", x)
	default:
		return fmt.Sprintf("第%d年", year)
	}
}

func tickGame(speed int) tea.Cmd {
	if speed <= 0 {
		speed = 40
	}
	dur := time.Duration(1000/speed) * time.Millisecond
	return tea.Tick(dur, func(time.Time) tea.Msg { return gameTickMsg{} })
}
