package tui

import "github.com/charmbracelet/bubbles/key"

type KeyMap struct {
	Up      key.Binding
	Down    key.Binding
	Left    key.Binding
	Right   key.Binding
	Enter   key.Binding
	Back    key.Binding
	Tab     key.Binding
	Space   key.Binding
	Quit    key.Binding
	Save    key.Binding
	History key.Binding
	Home    key.Binding
	Help    key.Binding
	// A/B/C/D 快捷
	QuickA key.Binding
	QuickB key.Binding
	QuickC key.Binding
	QuickD key.Binding
}

func DefaultKeys() KeyMap {
	return KeyMap{
		Up:      key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "上")),
		Down:    key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "下")),
		Left:    key.NewBinding(key.WithKeys("left", "h")),
		Right:   key.NewBinding(key.WithKeys("right", "l")),
		Enter:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("↵", "确认")),
		Back:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "返回")),
		Tab:     key.NewBinding(key.WithKeys("tab"), key.WithHelp("Tab", "切换")),
		Space:   key.NewBinding(key.WithKeys(" "), key.WithHelp("Space", "加速")),
		Quit:    key.NewBinding(key.WithKeys("ctrl+q"), key.WithHelp("Ctrl+Q", "退出")),
		Save:    key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("Ctrl+S", "存档")),
		History: key.NewBinding(key.WithKeys("ctrl+h"), key.WithHelp("Ctrl+H", "大事记")),
		Home:    key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("Ctrl+C", "强退")),
		Help:    key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "帮助")),
		QuickA:  key.NewBinding(key.WithKeys("a", "A")),
		QuickB:  key.NewBinding(key.WithKeys("b", "B")),
		QuickC:  key.NewBinding(key.WithKeys("c", "C")),
		QuickD:  key.NewBinding(key.WithKeys("d", "D")),
	}
}
