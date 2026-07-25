package tui

import (
	"context"
	"fmt"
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
	// 打字机
	textFull  string
	textShown int

	choiceIdx int
	// 剧情文本区滚动偏移(仅在 gsAwaitPick 下由 PgUp/PgDown 调整)
	textOffset int
	err        string
	pickID     string
}

func NewGame(s *SharedState) *Game { return &Game{shared: s} }

func (g *Game) Init() tea.Cmd {
	g.state = gsIdle
	g.err = ""
	return g.startTurn()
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
	g.state = gsGenEvent
	return g.fetchEvent()
}

func (g *Game) fetchEvent() tea.Cmd {
	return func() tea.Msg {
		if g.shared.Engine == nil {
			g.shared.EnsureLifeInit(g.shared.Life.Player)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		ev := g.shared.Engine.RequestEvent(ctx, g.shared.Life)
		g.shared.LLMCalls++
		return gameEventMsg{ev: ev}
	}
}

func (g *Game) fetchOutcome(choiceID string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		oc := g.shared.Engine.RequestOutcome(ctx, g.shared.Life, g.event, choiceID)
		g.shared.LLMCalls++
		return gameOutcomeMsg{oc: oc}
	}
}

func (g *Game) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case gameEventMsg:
		g.event = m.ev
		g.textFull = m.ev.Text
		g.textShown = 0
		g.textOffset = 0
		g.state = gsShowText
		return g, tickGame(g.shared.tickSpeed())
	case gameOutcomeMsg:
		g.outcome = m.oc
		g.textFull = m.oc.Narrative
		g.textShown = 0
		g.textOffset = 0
		g.state = gsShowOut
		return g, tickGame(g.shared.tickSpeed())
	case gameTickMsg:
		if g.state == gsShowText || g.state == gsShowOut {
			rs := []rune(g.textFull)
			if g.textShown < len(rs) {
				g.textShown++
				return g, tickGame(g.shared.tickSpeed())
			}
			// done
			if g.state == gsShowText {
				g.state = gsAwaitPick
			} else if g.state == gsShowOut {
				return g, g.applyAndAdvance()
			}
		}
	case tea.KeyMsg:
		return g.handleKey(m)
	}
	return g, nil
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
			g.textShown = len([]rune(g.textFull))
		}
	case "up", "k":
		if g.state == gsAwaitPick && g.choiceIdx > 0 {
			g.choiceIdx--
		}
	case "down", "j":
		if g.state == gsAwaitPick && g.choiceIdx < len(g.event.Choices)-1 {
			g.choiceIdx++
		}
	case "pgup":
		if g.state == gsAwaitPick {
			g.textOffset -= g.textHeight()
			if g.textOffset < 0 {
				g.textOffset = 0
			}
		}
	case "pgdown":
		if g.state == gsAwaitPick {
			g.textOffset += g.textHeight() // 上界在 View 中按实际行数钳制
		}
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
	snap.Meta.LLMCalls = g.shared.LLMCalls
	snap.Meta.PlaytimeSeconds = int(time.Since(g.shared.StartTime).Seconds())
	path, err := save.Save(slot, snap)
	if err != nil {
		return err
	}
	if slot == "" {
		// 提取 slot
		base := path
		if i := lastIndex(base, "/"); i >= 0 {
			base = base[i+1:]
		}
		base = strings.TrimSuffix(base, ".json")
		g.shared.Slot = base
	}
	return nil
}

func lastIndex(s, sep string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if strings.HasPrefix(s[i:], sep) {
			return i
		}
	}
	return -1
}

func (g *Game) View() string {
	if g.shared.Life == nil {
		return "no life"
	}
	l := g.shared.Life
	cw := TVContentWidth(g.shared.Width)
	th := g.textHeight()

	var content []string
	// 状态区(2 行)+ 分隔线
	content = append(content, strings.Split(g.renderStatus(l), "\n")...)
	content = append(content, strings.Repeat("─", cw))

	// 剧情文本区:固定高度,右缘 ▲▼ 指示可滚动方向
	var zone []string
	switch g.state {
	case gsGenEvent, gsIdle:
		zone = []string{Muted.Render("正在推演此季命运……")}
	case gsGenOut:
		zone = []string{Muted.Render("命运推演中……")}
	default:
		rs := []rune(g.textFull)
		if g.textShown > len(rs) {
			g.textShown = len(rs)
		}
		zone = wrapText(string(rs[:g.textShown]), cw-2)
	}
	offset := 0
	if g.state == gsShowText || g.state == gsShowOut {
		// 打字机播放中跟随最新内容
		offset = clampOffset(len(zone)-th, len(zone), th)
	} else if g.state == gsAwaitPick {
		offset = clampOffset(g.textOffset, len(zone), th)
	}
	for i := 0; i < th; i++ {
		line := ""
		if idx := offset + i; idx < len(zone) {
			line = zone[idx]
		}
		ind := " "
		if i == 0 && offset > 0 {
			ind = "▲"
		}
		if i == th-1 && offset+th < len(zone) {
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

func (g *Game) hintLine() string {
	switch g.state {
	case gsShowText, gsShowOut:
		return "Space 加速   Ctrl+H 大事记   Ctrl+S 存档   Ctrl+Q 退出"
	case gsAwaitPick:
		return "↑↓选择 Enter确认 PgUp/Dn滚屏 ^H大事记 ^S存档 ^Q退出"
	}
	return "Ctrl+H 大事记  Ctrl+S 存档  Ctrl+Q 退出"
}

// textHeight 返回剧情文本区的固定行数,终端高度不足时收缩。
// 固定开销 17 行(内容固定 10:状态2+分隔1+选项分隔1+选项4+分隔1+提示1;
// RenderTV 外壳 7:天线2+外框2+屏幕框2+支脚1);h<20 时不再保证不溢出(下限 3 行时总高 20)
func (g *Game) textHeight() int {
	const def = 8
	h := g.shared.Height
	if h <= 0 {
		return def
	}
	if v := h - 17; v < def {
		if v < 3 {
			return 3
		}
		return v
	}
	return def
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

func eraDesc(info dynasty.Info, year int) string {
	if info.EraStart == 0 {
		return fmt.Sprintf("元年%+d", year-1)
	}
	// year 是相对朝代内年份,粗略映射
	return fmt.Sprintf("元年+%d", year-1)
}

func tickGame(speed int) tea.Cmd {
	if speed <= 0 {
		speed = 40
	}
	dur := time.Duration(1000/speed) * time.Millisecond
	return tea.Tick(dur, func(time.Time) tea.Msg { return gameTickMsg{} })
}
