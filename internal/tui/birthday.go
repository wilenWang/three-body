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
	// fields: year, month, day, hour, minute, gender (name handled separately)
	fields []int // 值
	cursor int   // 0-6, 6 = name
	name   string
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

var fieldLabels = []string{"年", "月", "日", "时", "分", "性别", "姓名"}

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

	// 姓名行直接打字输入
	if b.cursor == 6 {
		switch k.Type {
		case tea.KeyBackspace:
			if len(b.name) > 0 {
				rs := []rune(b.name)
				b.name = string(rs[:len(rs)-1])
			}
			return b, nil
		case tea.KeyRunes:
			b.name += string(k.Runes)
			return b, nil
		case tea.KeySpace:
			b.name += " "
			return b, nil
		}
	}

	switch k.String() {
	case "up", "k":
		if b.cursor > 0 {
			b.cursor--
		}
	case "down", "j":
		if b.cursor < 6 {
			b.cursor++
		}
	case "left", "h":
		if b.cursor == 6 {
			return b, nil
		}
		v := b.fields[b.cursor] - 1
		if v < fieldMin(b.cursor) {
			v = fieldMax(b.cursor)
		}
		b.fields[b.cursor] = v
	case "right", "l", "tab":
		if b.cursor == 6 {
			return b, nil
		}
		v := b.fields[b.cursor] + 1
		if v > fieldMax(b.cursor) {
			v = fieldMin(b.cursor)
		}
		b.fields[b.cursor] = v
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
	for i := 0; i <= 6; i++ {
		label := fieldLabels[i]
		var item string
		if i == 6 {
			name := b.name
			if name == "" {
				name = "(留空则默认「无名氏」)"
			}
			if i == b.cursor {
				item = fmt.Sprintf("%s: %s▍", label, name)
			} else {
				item = fmt.Sprintf("%s: %s", label, name)
			}
		} else {
			v := b.fields[i]
			val := fmt.Sprintf("%d", v)
			if i == 5 {
				if v == 0 {
					val = "男"
				} else {
					val = "女"
				}
			}
			item = fmt.Sprintf("%s: %s", label, val)
		}
		if i == b.cursor {
			sb.WriteString(Select.Render(" ▶ " + item))
		} else {
			sb.WriteString("   " + Muted.Render(item))
		}
		sb.WriteString("\n")
	}
	sb.WriteString("\n")
	sb.WriteString(Muted.Render("↑↓ 切换字段   ← → 调整值/选项   姓名行直接打字   Enter 确认   Esc 返回"))
	return sb.String()
}
