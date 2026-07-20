package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const logoASCII = `
   三 · 体 · 人 · 生
   ═══════════════════════
   命由天定  身随世转
`

type Welcome struct {
	shared *SharedState
	cursor int
	items  []welcomeItem
}

type welcomeItem struct {
	label  string
	target Screen
}

func NewWelcome(s *SharedState) *Welcome {
	return &Welcome{
		shared: s,
		items: []welcomeItem{
			{"开始新的一生", ScreenBirthday},
			{"载入存档", ScreenSaves},
			{"设置", ScreenSettings},
			{"配置 API Key", ScreenConfig},
		},
	}
}

func (w *Welcome) Init() tea.Cmd { return nil }

func (w *Welcome) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "up", "k":
			if w.cursor > 0 {
				w.cursor--
			}
		case "down", "j":
			if w.cursor < len(w.items)-1 {
				w.cursor++
			}
		case "enter":
			return w, SwitchTo(w.items[w.cursor].target)
		case "q":
			return w, tea.Quit
		}
	}
	return w, nil
}

func (w *Welcome) View() string {
	var b strings.Builder
	b.WriteString(Title.Render(logoASCII))
	b.WriteString("\n\n")
	for i, it := range w.items {
		prefix := "   "
		style := lipgloss.NewStyle().Foreground(Colors.Text)
		if i == w.cursor {
			prefix = " ▶ "
			style = Select
		}
		b.WriteString(prefix + style.Render(it.label) + "\n")
	}
	b.WriteString("\n" + Muted.Render("↑↓ 选择   Enter 确认   q 退出"))
	return b.String()
}
