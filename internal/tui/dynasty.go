package tui

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilenWang/three-body/internal/domain"
	"github.com/wilenWang/three-body/internal/dynasty"
)

type DynastyScreen struct {
	shared *SharedState
	cursor int // 0 = 随机, 1..6 = 六朝
}

func NewDynastyScreen(s *SharedState) *DynastyScreen { return &DynastyScreen{shared: s} }

func (d *DynastyScreen) Init() tea.Cmd { return nil }

func (d *DynastyScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return d, nil
	}
	switch k.String() {
	case "up", "k":
		if d.cursor > 0 {
			d.cursor--
		}
	case "down", "j":
		if d.cursor < 6 {
			d.cursor++
		}
	case "enter":
		return d, d.pick()
	case "esc":
		return d, SwitchTo(ScreenBaZi)
	}
	return d, nil
}

func (d *DynastyScreen) pick() tea.Cmd {
	dl := d.shared.Life
	if dl == nil {
		return nil
	}
	var chosen domain.Dynasty
	random := false
	if d.cursor == 0 {
		r := rand.New(rand.NewSource(dl.RNGSeed ^ time.Now().UnixNano()))
		chosen = dynasty.PickRandom(dl.Player.BaZi, r)
		random = true
	} else {
		chosen = domain.AllDynasties()[d.cursor-1]
	}
	// 完善 Player
	dl.Player.Dynasty = chosen
	dl.Player.SocialClass = domain.DetermineSocialClass(dl.Player.BaZi, dl.Player.Attributes)
	d.shared.Meta.DynastyChosen = chosen.String()
	d.shared.Meta.DynastyRandom = random
	d.shared.Meta.BirthdayInput = d.shared.BirthdayInput
	return SwitchTo(ScreenReveal)
}

func (d *DynastyScreen) View() string {
	var sb strings.Builder
	sb.WriteString(Title.Render("选择朝代") + "\n\n")
	items := append([]string{"🎲 随机(按八字加权)"}, dynastyNames()...)
	for i, item := range items {
		prefix := "   "
		style := Muted
		if i == d.cursor {
			prefix = " ▶ "
			style = Select
		}
		sb.WriteString(prefix + style.Render(item) + "\n")
	}
	sb.WriteString("\n")
	// 右侧简介
	if d.cursor > 0 {
		info := dynasty.InfoOf(domain.AllDynasties()[d.cursor-1])
		era := fmt.Sprintf("(约 %d–%d)", info.EraStart, info.EraEnd)
		sb.WriteString(Box.Render(fmt.Sprintf("%s %s\n%s\n关键词: %s",
			Sub.Render(info.Name), Muted.Render(era), info.Brief, strings.Join(info.Notes, " · "))))
		sb.WriteString("\n")
	} else {
		sb.WriteString(Muted.Render("按八字五行/格局加权随机抽取一个朝代。"))
		sb.WriteString("\n\n")
	}
	sb.WriteString(Muted.Render("↑↓ 选择   Enter 确认   Esc 返回"))
	return sb.String()
}

func dynastyNames() []string {
	out := []string{}
	for _, d := range domain.AllDynasties() {
		out = append(out, d.String())
	}
	return out
}
