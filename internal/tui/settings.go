package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilenWang/three-body/internal/config"
)

type SettingsScreen struct {
	shared *SharedState
	cursor int
	msg    string
}

func NewSettings(s *SharedState) *SettingsScreen { return &SettingsScreen{shared: s} }

func (s *SettingsScreen) Init() tea.Cmd {
	if s.shared.Config == nil {
		s.shared.Config = config.Default()
	}
	return nil
}

func (s *SettingsScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}
	cfg := s.shared.Config
	switch k.String() {
	case "up", "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case "down", "j":
		if s.cursor < 4 {
			s.cursor++
		}
	case "left", "h":
		s.adjust(cfg, -1)
	case "right", "l":
		s.adjust(cfg, 1)
	case "enter":
		return s, s.save()
	case "esc":
		return s, SwitchTo(ScreenWelcome)
	}
	return s, nil
}

func (s *SettingsScreen) adjust(cfg *config.Config, delta int) {
	switch s.cursor {
	case 0:
		v := cfg.Preferences.TypewriterSpeed + delta*5
		if v < 0 {
			v = 0
		}
		if v > 200 {
			v = 200
		}
		cfg.Preferences.TypewriterSpeed = v
	case 1:
		cfg.Preferences.AutoSave = !cfg.Preferences.AutoSave
	case 2:
		cfg.Preferences.ShowBaZiTooltip = !cfg.Preferences.ShowBaZiTooltip
	}
}

func (s *SettingsScreen) save() tea.Cmd {
	if err := config.Save(s.shared.Config); err != nil {
		s.msg = "保存失败: " + err.Error()
	} else {
		s.msg = "已保存"
	}
	return nil
}

func (s *SettingsScreen) View() string {
	cfg := s.shared.Config
	var sb strings.Builder
	sb.WriteString(Title.Render("设置") + "\n\n")
	items := []string{
		fmt.Sprintf("打字机速度: < %d 字/秒 >(0 = 关闭)", cfg.Preferences.TypewriterSpeed),
		fmt.Sprintf("自动存档: %s", boolStr(cfg.Preferences.AutoSave)),
		fmt.Sprintf("命理术语 tooltip: %s", boolStr(cfg.Preferences.ShowBaZiTooltip)),
		"[ 保存 ]",
		"[ 配置 Provider ]",
	}
	for i, it := range items {
		if i == s.cursor {
			sb.WriteString(Select.Render(" ▶ " + it))
		} else {
			sb.WriteString("   " + it)
		}
		sb.WriteString("\n")
	}
	if s.msg != "" {
		sb.WriteString("\n" + Muted.Render(s.msg) + "\n")
	}
	sb.WriteString("\n" + Muted.Render("↑↓ 选择  ← → 调节  Enter 保存/进入  Esc 返回"))
	if s.cursor == 4 {
		return sb.String() + "\n" + Muted.Render("按 Enter 进入 Provider 配置")
	}
	return sb.String()
}

func boolStr(b bool) string {
	if b {
		return "开"
	}
	return "关"
}
