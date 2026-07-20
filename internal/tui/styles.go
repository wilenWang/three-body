package tui

import "github.com/charmbracelet/lipgloss"

var (
	Colors = struct {
		Primary lipgloss.Color
		Accent  lipgloss.Color
		Muted   lipgloss.Color
		Warn    lipgloss.Color
		OK      lipgloss.Color
		Text    lipgloss.Color
	}{
		Primary: lipgloss.Color("205"), // 粉紫
		Accent:  lipgloss.Color("214"), // 橙
		Muted:   lipgloss.Color("240"),
		Warn:    lipgloss.Color("196"),
		OK:      lipgloss.Color("42"),
		Text:    lipgloss.Color("252"),
	}

	Title = lipgloss.NewStyle().Bold(true).Foreground(Colors.Primary)
	Sub   = lipgloss.NewStyle().Foreground(Colors.Accent)
	Muted = lipgloss.NewStyle().Foreground(Colors.Muted)
	Warn  = lipgloss.NewStyle().Foreground(Colors.Warn)
	OK    = lipgloss.NewStyle().Foreground(Colors.OK)

	Box = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Colors.Muted).
		Padding(0, 1)

	Select = lipgloss.NewStyle().Foreground(Colors.Accent).Bold(true)
)
