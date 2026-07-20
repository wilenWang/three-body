package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilenWang/three-body/internal/bazi"
	"github.com/wilenWang/three-body/internal/domain"
)

type Birthday struct {
	shared *SharedState
	// fields: year, month, day, hour, minute, gender, name
	fields []int // 值
	cursor int
	name   string
	nameOn bool
}

func NewBirthday(s *SharedState) *Birthday {
	return &Birthday{
		shared: s,
		fields: []int{1990, 5, 20, 14, 30, 0}, // last: gender 0 男 / 1 女
		cursor: 0,
	}
}

func (b *Birthday) Init() tea.Cmd {
	b.name = ""
	return nil
}

var fieldLabels = []string{"年", "月", "日", "时", "分", "性别"}

func fieldMax(i int) int {
	switch i {
	case 0:
		return 2025
	case 1:
		return 12
	case 2:
		return 31
	case 3:
		return 23
	case 4:
		return 59
	case 5:
		return 1
	}
	return 0
}
func fieldMin(i int) int {
	switch i {
	case 0:
		return 1900
	case 1, 2:
		return 1
	default:
		return 0
	}
}

func (b *Birthday) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return b, nil
	}
	// 姓名输入模式
	if b.nameOn {
		switch k.Type {
		case tea.KeyEsc:
			b.nameOn = false
		case tea.KeyEnter:
			b.nameOn = false
		case tea.KeyBackspace:
			if len(b.name) > 0 {
				rs := []rune(b.name)
				b.name = string(rs[:len(rs)-1])
			}
		case tea.KeyRunes:
			b.name += string(k.Runes)
		case tea.KeySpace:
			b.name += " "
		}
		return b, nil
	}
	switch k.String() {
	case "left", "h":
		if b.cursor > 0 {
			b.cursor--
		}
	case "right", "l", "tab":
		if b.cursor < len(b.fields)-1 {
			b.cursor++
		}
	case "up", "k":
		v := b.fields[b.cursor] + 1
		if v > fieldMax(b.cursor) {
			v = fieldMin(b.cursor)
		}
		b.fields[b.cursor] = v
	case "down", "j":
		v := b.fields[b.cursor] - 1
		if v < fieldMin(b.cursor) {
			v = fieldMax(b.cursor)
		}
		b.fields[b.cursor] = v
	case "n":
		b.nameOn = true
	case "esc":
		return b, SwitchTo(ScreenWelcome)
	case "enter":
		return b, b.confirm()
	}
	return b, nil
}

func (b *Birthday) confirm() tea.Cmd {
	t := time.Date(b.fields[0], time.Month(b.fields[1]), b.fields[2], b.fields[3], b.fields[4], 0, 0, time.Local)
	bz, at := bazi.Derive(t)
	gender := domain.Gender(b.fields[5])
	name := strings.TrimSpace(b.name)
	if name == "" {
		name = "无名氏"
	}
	// 先只填 BaZi+attrs+name+gender,朝代先空(Dynasty 屏再定)
	player := domain.Player{
		BaZi: bz, Attributes: at, Name: name, Gender: gender, Alive: true,
	}
	b.shared.EnsureFake()
	b.shared.Life = domain.NewLife(player, time.Now().UnixNano())
	b.shared.BirthdayInput = t.Format("2006-01-02 15:04")
	return SwitchTo(ScreenBaZi)
}

func (b *Birthday) View() string {
	var sb strings.Builder
	sb.WriteString(Title.Render("输入出生日期") + "\n\n")
	for i, v := range b.fields {
		label := fieldLabels[i]
		val := fmt.Sprintf("%d", v)
		if i == 5 {
			if v == 0 {
				val = "男"
			} else {
				val = "女"
			}
		}
		item := fmt.Sprintf("%s: %s", label, val)
		if i == b.cursor {
			sb.WriteString(Select.Render("[" + item + "]"))
		} else {
			sb.WriteString(Muted.Render(" " + item + " "))
		}
		sb.WriteString("  ")
	}
	sb.WriteString("\n\n")
	sb.WriteString("姓名: ")
	if b.nameOn {
		sb.WriteString(Select.Render(b.name + "▍"))
	} else {
		if b.name == "" {
			sb.WriteString(Muted.Render("(留空则默认「无名氏」,按 n 输入)"))
		} else {
			sb.WriteString(b.name)
		}
	}
	sb.WriteString("\n\n")
	sb.WriteString(Muted.Render("←→ 切字段   ↑↓ 增减   n 姓名   Enter 确认   Esc 返回"))
	return sb.String()
}
