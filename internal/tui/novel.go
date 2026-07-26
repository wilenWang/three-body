package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/wilenWang/three-body/internal/domain"
)

// segKind 小说历史段落类型
type segKind int

const (
	segHeader  segKind = iota // 回合标题(如「15岁 · 春」)
	segEvent                  // 事件原文
	segChoice                 // 玩家选择
	segOutcome                // 结局叙述
)

// segment 一段已沉淀的小说文字;text 存逻辑原文,渲染时按当前宽度换行
type segment struct {
	kind segKind
	text string
}

// headerText 回合标题文本,如 "15岁 · 春"
func headerText(age int, s domain.Season) string {
	return fmt.Sprintf("%d岁 · %s", age, s)
}

// renderSegment 把一段渲染为显示行;先按宽度换行再加样式,避免 ANSI 干扰宽度计算
func renderSegment(seg segment, width int) []string {
	switch seg.kind {
	case segHeader:
		t := "─── " + seg.text + " ───"
		pad := (width - lipgloss.Width(t)) / 2
		if pad < 0 {
			pad = 0
		}
		return []string{"", Muted.Render(strings.Repeat(" ", pad) + t)}
	case segChoice:
		lines := wrapText("▸ 你选择了「"+seg.text+"」", width)
		for i := range lines {
			lines[i] = Select.Render(lines[i])
		}
		return lines
	default:
		return wrapText(seg.text, width)
	}
}
