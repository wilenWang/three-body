package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilenWang/three-body/internal/narrative"
	"github.com/wilenWang/three-body/internal/save"
)

type SavesScreen struct {
	shared *SharedState
	items  []save.ListItem
	cursor int
	msg    string
}

func NewSaves(s *SharedState) *SavesScreen { return &SavesScreen{shared: s} }

func (v *SavesScreen) Init() tea.Cmd {
	v.reload()
	return nil
}

func (v *SavesScreen) reload() {
	items, err := save.List()
	if err != nil {
		v.msg = "读取失败: " + err.Error()
		return
	}
	v.items = items
	if v.cursor >= len(items) {
		v.cursor = 0
	}
}

func (v *SavesScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return v, nil
	}
	switch k.String() {
	case "up", "k":
		if v.cursor > 0 {
			v.cursor--
		}
	case "down", "j":
		if v.cursor < len(v.items)-1 {
			v.cursor++
		}
	case "enter":
		return v, v.load()
	case "d":
		return v, v.del()
	case "esc":
		return v, SwitchTo(ScreenWelcome)
	}
	return v, nil
}

func (v *SavesScreen) load() tea.Cmd {
	if len(v.items) == 0 {
		return nil
	}
	item := v.items[v.cursor]
	snap, err := save.Load(item.Slot)
	if err != nil {
		v.msg = "载入失败: " + err.Error()
		return nil
	}
	life := snap.Life
	// 修复 map(可能为 nil)
	if life.Flags == nil {
		life.Flags = map[string]any{}
	}
	v.shared.Life = &life
	v.shared.Meta = snap.Meta
	v.shared.Slot = item.Slot
	v.shared.LLMCalls.Store(int64(snap.Meta.LLMCalls))
	if v.shared.Provider == nil {
		v.shared.EnsureFake()
	}
	v.shared.Engine = narrative.NewEngine(v.shared.Provider, life.RNGSeed)
	if !life.Player.Alive {
		return SwitchTo(ScreenDeath)
	}
	return SwitchTo(ScreenGame)
}

func (v *SavesScreen) del() tea.Cmd {
	if len(v.items) == 0 {
		return nil
	}
	item := v.items[v.cursor]
	if err := save.Delete(item.Slot); err != nil {
		v.msg = "删除失败: " + err.Error()
		return nil
	}
	v.msg = "已删除 " + item.Slot
	v.reload()
	return nil
}

func (v *SavesScreen) View() string {
	var sb strings.Builder
	sb.WriteString(Title.Render("存档") + "\n\n")
	if len(v.items) == 0 {
		sb.WriteString(Muted.Render("暂无存档。"))
	} else {
		for i, it := range v.items {
			label := fmt.Sprintf("%s  %s · %s · %d岁 · %s  %s",
				it.Slot, it.Name, it.Dynasty, it.Age, aliveText(it.Alive), it.UpdatedAt.Format("2006-01-02 15:04"))
			if it.Corrupt {
				label = it.Slot + "  ⚠ 已损坏"
			}
			if i == v.cursor {
				sb.WriteString(Select.Render(" ▶ " + label))
			} else {
				sb.WriteString("   " + label)
			}
			sb.WriteString("\n")
		}
	}
	if v.msg != "" {
		sb.WriteString("\n" + Muted.Render(v.msg))
	}
	sb.WriteString("\n\n" + Muted.Render("↑↓ 选择  Enter 载入  d 删除  Esc 返回"))
	return sb.String()
}

func aliveText(a bool) string {
	if a {
		return "在世"
	}
	return "已故"
}

