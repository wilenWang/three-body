package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type ChronicleScreen struct {
	shared *SharedState
	offset int
}

func NewChronicle(s *SharedState) *ChronicleScreen { return &ChronicleScreen{shared: s} }

func (c *ChronicleScreen) Init() tea.Cmd { c.offset = 0; return nil }

func (c *ChronicleScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return c, nil
	}
	entries := c.entries()
	switch k.String() {
	case "up", "k":
		if c.offset > 0 {
			c.offset--
		}
	case "down", "j":
		if c.offset < len(entries)-1 {
			c.offset++
		}
	case "esc", "ctrl+h":
		return c, SwitchTo(ScreenGame)
	case "pgdown":
		c.offset += 10
		if c.offset > len(entries)-1 {
			c.offset = len(entries) - 1
		}
	case "pgup":
		c.offset -= 10
		if c.offset < 0 {
			c.offset = 0
		}
	}
	return c, nil
}

func (c *ChronicleScreen) entries() []int {
	if c.shared.Life == nil {
		return nil
	}
	out := make([]int, len(c.shared.Life.Chronicle.Entries))
	for i := range out {
		out[i] = i
	}
	return out
}

func (c *ChronicleScreen) View() string {
	var sb strings.Builder
	sb.WriteString(Title.Render("人生大事记") + "\n\n")
	if c.shared.Life == nil || len(c.shared.Life.Chronicle.Entries) == 0 {
		sb.WriteString(Muted.Render("尚无记事。"))
		sb.WriteString("\n\n" + Muted.Render("Esc/Ctrl+H 返回"))
		return sb.String()
	}
	entries := c.shared.Life.Chronicle.Entries
	start := c.offset
	end := start + 15
	if end > len(entries) {
		end = len(entries)
	}
	for i := start; i < end; i++ {
		e := entries[i]
		sb.WriteString(fmt.Sprintf("%d岁·%s  %s\n", e.Age, e.Season, Sub.Render(e.Summary)))
		if e.Choice != "" {
			sb.WriteString(Muted.Render("     ↳ 选择: "+e.Choice) + "\n")
		}
	}
	sb.WriteString("\n" + Muted.Render(fmt.Sprintf("%d/%d   ↑↓ 滚动   PgUp/PgDn 快翻   Esc 返回", c.offset+1, len(entries))))
	return sb.String()
}
