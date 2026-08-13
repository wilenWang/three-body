package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilenWang/three-body/internal/export"
	"github.com/wilenWang/three-body/internal/save"
)

type DeathScreen struct {
	shared   *SharedState
	cursor   int
	msg      string
	polished bool
}

func NewDeath(s *SharedState) *DeathScreen { return &DeathScreen{shared: s} }

func (d *DeathScreen) Init() tea.Cmd {
	d.cursor = 0
	d.msg = ""
	return nil
}

type deathExportedMsg struct {
	path string
	err  error
}

type deathPolishedMsg struct {
	text string
	err  error
}

func (d *DeathScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case deathExportedMsg:
		if m.err != nil {
			d.msg = "导出失败: " + m.err.Error()
		} else {
			d.msg = "已导出到: " + m.path
		}
	case deathPolishedMsg:
		if m.err != nil {
			d.msg = "润色失败: " + m.err.Error()
		} else {
			d.polished = true
			d.msg = "润色完成,已同时导出。"
		}
	case tea.KeyMsg:
		switch m.String() {
		case "up", "k":
			if d.cursor > 0 {
				d.cursor--
			}
		case "down", "j":
			if d.cursor < 2 {
				d.cursor++
			}
		case "enter":
			return d, d.action()
		case "esc":
			return d, SwitchTo(ScreenWelcome)
		}
	}
	return d, nil
}

func (d *DeathScreen) action() tea.Cmd {
	switch d.cursor {
	case 0:
		// 导出传记
		return func() tea.Msg {
			path, err := export.Biography(d.shared.Life, false, d.shared.Provider)
			return deathExportedMsg{path: path, err: err}
		}
	case 1:
		// 润色导出
		return func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			_ = ctx
			path, err := export.Biography(d.shared.Life, true, d.shared.Provider)
			if err != nil {
				return deathPolishedMsg{err: err}
			}
			return deathPolishedMsg{text: path}
		}
	case 2:
		return SwitchTo(ScreenWelcome)
	}
	return nil
}

func (d *DeathScreen) View() string {
	if d.shared.Life == nil {
		return "no life"
	}
	l := d.shared.Life
	p := l.Player
	a := p.Attributes
	var sb strings.Builder
	sb.WriteString(Title.Render("此生落幕") + "\n\n")
	sb.WriteString(Box.Render(fmt.Sprintf(`  ▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄
   %s 之墓
   %s · %s
   享年 %d 岁
  ▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀`, p.Name, p.Dynasty, p.SocialClass, l.Turn.Age)))
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("最终属性: 体%d 智%d 魅%d 意%d 运%d 财%d\n",
		a.Constitution, a.Intellect, a.Charisma, a.Willpower, a.Fortune, a.Wealth))
	sb.WriteString(fmt.Sprintf("大事记条目: %d\n", len(l.Chronicle.Entries)))
	sb.WriteString(fmt.Sprintf("LLM 调用: %d 次\n\n", d.shared.LLMCalls.Load()))

	items := []string{"导出传记(离线)", "润色导出(LLM)", "返回主菜单"}
	for i, item := range items {
		if i == d.cursor {
			sb.WriteString(Select.Render(" ▶ " + item))
		} else {
			sb.WriteString("   " + item)
		}
		sb.WriteString("\n")
	}
	if d.msg != "" {
		sb.WriteString("\n" + Sub.Render(d.msg) + "\n")
	}
	sb.WriteString("\n" + Muted.Render("↑↓ 选择  Enter 确认  Esc 主菜单"))
	// 清理 slot(死亡不再自动续存)
	_ = save.List
	return sb.String()
}
