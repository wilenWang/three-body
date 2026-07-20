package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Screen int

const (
	ScreenWelcome Screen = iota
	ScreenConfig
	ScreenBirthday
	ScreenBaZi
	ScreenDynasty
	ScreenReveal
	ScreenGame
	ScreenChronicle
	ScreenDeath
	ScreenSaves
	ScreenSettings
)

type Root struct {
	active Screen
	width  int
	height int
}

func NewRoot() *Root {
	return &Root{active: ScreenWelcome}
}

func (r *Root) Init() tea.Cmd { return nil }

func (r *Root) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		r.width = m.Width
		r.height = m.Height
	case tea.KeyMsg:
		switch m.String() {
		case "q", "ctrl+c":
			return r, tea.Quit
		}
	}
	return r, nil
}

var titleStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("205")).
	MarginBottom(1)

var hintStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("240"))

func (r *Root) View() string {
	return titleStyle.Render("三体人生 · Hello TUI") + "\n" +
		hintStyle.Render("(M0 骨架 · 按 q 退出)")
}
