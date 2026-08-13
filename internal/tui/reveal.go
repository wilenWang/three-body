package tui

import (
	"context"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilenWang/three-body/internal/dynasty"
)

type Reveal struct {
	shared    *SharedState
	full      string
	shown     int
	done      bool
	generated bool
}

func NewReveal(s *SharedState) *Reveal { return &Reveal{shared: s} }

type revealTickMsg struct{}
type revealDoneMsg struct{ text string }

func (r *Reveal) Init() tea.Cmd {
	r.shown = 0
	r.done = false
	r.generated = false
	r.full = ""
	// 引擎在主循环内就绪,避免与请求 goroutine 竞争共享状态
	if r.shared.Engine == nil {
		r.shared.EnsureLifeInit(r.shared.Life.Player)
	}
	return tea.Batch(r.fetchPrologue(), tickReveal(40))
}

func (r *Reveal) fetchPrologue() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		txt := r.shared.Engine.Prologue(ctx, r.shared.Life)
		info := dynasty.InfoOf(r.shared.Life.Player.Dynasty)
		if info.Brief != "" && !strings.Contains(txt, info.Name) {
			txt = "【" + info.Name + "】" + info.Brief + "\n\n" + txt
		}
		return revealDoneMsg{text: txt}
	}
}

func tickReveal(speed int) tea.Cmd {
	if speed <= 0 {
		speed = 40
	}
	dur := time.Duration(1000/speed) * time.Millisecond
	return tea.Tick(dur, func(time.Time) tea.Msg { return revealTickMsg{} })
}

func (r *Reveal) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case revealDoneMsg:
		r.full = m.text
		r.generated = true
	case revealTickMsg:
		if r.generated && r.shown < len([]rune(r.full)) {
			r.shown++
		}
		if r.generated && r.shown >= len([]rune(r.full)) {
			r.done = true
			return r, nil
		}
		return r, tickReveal(r.shared.tickSpeed())
	case tea.KeyMsg:
		switch m.String() {
		case " ", "space", "enter":
			if !r.done {
				// skip 剩余打字机
				r.shown = len([]rune(r.full))
				r.done = true
				return r, nil
			}
			return r, SwitchTo(ScreenGame)
		case "esc":
			return r, SwitchTo(ScreenDynasty)
		}
	}
	return r, nil
}

func (r *Reveal) View() string {
	var sb strings.Builder
	sb.WriteString(Title.Render("命运启程") + "\n\n")
	if !r.generated {
		sb.WriteString(Muted.Render("正在推演命运……"))
	} else {
		rs := []rune(r.full)
		if r.shown > len(rs) {
			r.shown = len(rs)
		}
		sb.WriteString(Box.Render(string(rs[:r.shown])))
	}
	sb.WriteString("\n\n")
	if r.done {
		sb.WriteString(Select.Render("按 Enter 开始"))
	} else {
		sb.WriteString(Muted.Render("Space 加速   Esc 返回"))
	}
	return sb.String()
}

func (s *SharedState) tickSpeed() int {
	if s.Config != nil && s.Config.Preferences.TypewriterSpeed > 0 {
		return s.Config.Preferences.TypewriterSpeed
	}
	return 40
}
