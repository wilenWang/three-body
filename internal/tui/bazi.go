package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilenWang/three-body/internal/bazi"
)

type BaZiScreen struct {
	shared      *SharedState
	showTooltip bool
	tooltipIdx  int
}

func NewBaZiScreen(s *SharedState) *BaZiScreen { return &BaZiScreen{shared: s} }

func (b *BaZiScreen) Init() tea.Cmd { return nil }

func (b *BaZiScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return b, nil
	}
	switch k.String() {
	case "tab":
		b.showTooltip = !b.showTooltip
	case "left", "h":
		if b.tooltipIdx > 0 {
			b.tooltipIdx--
		}
	case "right", "l":
		b.tooltipIdx++
	case "enter":
		return b, SwitchTo(ScreenDynasty)
	case "esc":
		return b, SwitchTo(ScreenBirthday)
	}
	return b, nil
}

func (b *BaZiScreen) View() string {
	if b.shared.Life == nil {
		return "no life"
	}
	bz := b.shared.Life.Player.BaZi
	a := b.shared.Life.Player.Attributes
	var sb strings.Builder
	sb.WriteString(Title.Render("命盘 · 八字与属性") + "\n\n")
	// 四柱表格
	sb.WriteString(pillarTable(bz))
	sb.WriteString("\n")
	// 五行雷达
	sb.WriteString(wuxingRadar(bz.FiveElements))
	sb.WriteString("\n")
	// 日主/格局/标签
	sb.WriteString(fmt.Sprintf("日主: %s %s   格局: %s\n",
		Sub.Render(bz.DayMasterElement.String()),
		Sub.Render(bz.DayMasterStrength.String()),
		Sub.Render(bz.Pattern.String())))
	sb.WriteString("标签: ")
	for i, tag := range bz.Personality {
		if i > 0 {
			sb.WriteString(" · ")
		}
		sb.WriteString(Sub.Render(tag))
	}
	sb.WriteString("\n\n")
	// 属性条
	sb.WriteString(attrBars(a))
	sb.WriteString("\n")
	if b.showTooltip {
		sb.WriteString(Box.Render(tooltipFor(bz, b.tooltipIdx)))
		sb.WriteString("\n")
	}
	sb.WriteString(Muted.Render("Tab 命理详解   ← → 切换   Enter 选择朝代   Esc 返回"))
	return sb.String()
}

func pillarTable(b bazi.BaZi) string {
	head := "┌────────┬────────┬────────┬────────┐"
	sep := "├────────┼────────┼────────┼────────┤"
	end := "└────────┴────────┴────────┴────────┘"
	rowLabel := "│  年柱  │  月柱  │  日柱  │  时柱  │"
	fmtRow := func(cells ...string) string {
		row := "│"
		for _, c := range cells {
			row += center(c, 8) + "│"
		}
		return row
	}
	return head + "\n" + rowLabel + "\n" + sep + "\n" +
		fmtRow(b.Year.String(), b.Month.String(), b.Day.String(), b.Hour.String()) + "\n" + end
}

func center(s string, width int) string {
	// runewidth aware
	w := runeWidth(s)
	if w >= width {
		return s
	}
	pad := width - w
	l := pad / 2
	r := pad - l
	return strings.Repeat(" ", l) + s + strings.Repeat(" ", r)
}

func wuxingRadar(wu [5]int) string {
	names := []string{"金", "木", "水", "火", "土"}
	max := wu[0]
	for _, v := range wu {
		if v > max {
			max = v
		}
	}
	if max == 0 {
		max = 1
	}
	var sb strings.Builder
	sb.WriteString("五行:\n")
	for i, n := range names {
		bar := ""
		bars := wu[i] * 10 / max
		for j := 0; j < bars; j++ {
			bar += "█"
		}
		for j := bars; j < 10; j++ {
			bar += "░"
		}
		sb.WriteString(fmt.Sprintf("  %s  %s  %d\n", n, bar, wu[i]))
	}
	return sb.String()
}

func attrBars(a bazi.Attributes) string {
	items := []struct {
		name string
		v    int
	}{
		{"体质", a.Constitution}, {"智力", a.Intellect}, {"魅力", a.Charisma},
		{"意志", a.Willpower}, {"气运", a.Fortune}, {"财帛", a.Wealth},
	}
	var sb strings.Builder
	sb.WriteString("属性:\n")
	for _, it := range items {
		bar := ""
		bars := it.v / 5
		for j := 0; j < bars; j++ {
			bar += "█"
		}
		for j := bars; j < 20; j++ {
			bar += "░"
		}
		sb.WriteString(fmt.Sprintf("  %s  %s  %d\n", it.name, bar, it.v))
	}
	return sb.String()
}

func tooltipFor(b bazi.BaZi, i int) string {
	// 循环显示:格局/日主/五行/标签
	sections := []string{
		"格局: " + b.Pattern.String() + " — " + patternExplain(b.Pattern),
		"日主: " + b.DayMasterElement.String() + " " + b.DayMasterStrength.String() +
			" — " + strengthExplain(b.DayMasterStrength),
		"五行: " + wuxingExplain(b.FiveElements),
		"标签: " + strings.Join(b.Personality, "、"),
	}
	i = i % len(sections)
	if i < 0 {
		i = 0
	}
	return sections[i]
}

func patternExplain(p bazi.Pattern) string {
	switch p {
	case bazi.PatternZhengGuan:
		return "月令官星,宜为官吏,守正规矩"
	case bazi.PatternQiSha:
		return "月令七杀,性情刚烈,宜武宜争"
	case bazi.PatternShangGuan:
		return "月令伤官,才思敏捷,傲慢难驯"
	case bazi.PatternShiShen:
		return "月令食神,温厚多才,有口福"
	case bazi.PatternZhengCai:
		return "月令正财,勤俭持家,财源正道"
	case bazi.PatternPianCai:
		return "月令偏财,机敏善贾,财来财去"
	case bazi.PatternZhengYin:
		return "月令正印,喜读诗书,近文墨"
	case bazi.PatternPianYin:
		return "月令偏印,思虑深沉,善偏门"
	case bazi.PatternCong:
		return "从格,命随大势,大起大落"
	case bazi.PatternHua:
		return "化格,变化莫测,机缘异常"
	}
	return "杂格,无明显格局"
}

func strengthExplain(s bazi.Strength) string {
	switch s {
	case bazi.StrengthExtStrong:
		return "极旺,性情刚愎"
	case bazi.StrengthStrong:
		return "偏旺,自立自强"
	case bazi.StrengthBalanced:
		return "中和,身心安泰"
	case bazi.StrengthWeak:
		return "偏弱,依赖他人"
	case bazi.StrengthExtWeak:
		return "极弱,身心多病"
	}
	return ""
}

func wuxingExplain(wu [5]int) string {
	names := []string{"金", "木", "水", "火", "土"}
	max := 0
	maxIdx := 0
	for i, v := range wu {
		if v > max {
			max = v
			maxIdx = i
		}
	}
	return names[maxIdx] + " 偏旺,主导性格倾向"
}
