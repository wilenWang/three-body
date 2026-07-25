package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	// tvFullMinWidth 渲染完整复古电视机所需的最小终端列数
	tvFullMinWidth = 72
	// tvMaxWidth 电视机最大列数
	tvMaxWidth = 80
	// tvMinWidth 电视机最小列数
	tvMinWidth = 20
	// tvSideWidth 电视右侧装饰列(旋钮/扬声器)占用列数
	tvSideWidth = 4
)

// TVContentWidth 返回电视机屏幕内容区的可用列数;termWidth <= 0 时按 80 列兜底
func TVContentWidth(termWidth int) int {
	w := tvOuterWidth(termWidth)
	if w >= tvFullMinWidth {
		return w - 2 /*外框*/ - tvSideWidth - 2 /*屏幕框*/ - 2 /*屏幕内边距*/
	}
	return w - 2 - 2 // 降级:单层边框 + 内边距
}

// tvOuterWidth 把终端宽度钳制到电视机外框宽度
func tvOuterWidth(termWidth int) int {
	if termWidth <= 0 {
		termWidth = 80
	}
	if termWidth > tvMaxWidth {
		return tvMaxWidth
	}
	if termWidth < tvMinWidth {
		return tvMinWidth
	}
	return termWidth
}

// wrapText 按终端显示宽度把文本切成若干行;显式换行符强制断行,宽字符(中文)按 2 列计
func wrapText(s string, width int) []string {
	if width <= 0 {
		width = 1
	}
	var lines []string
	var cur strings.Builder
	curW := 0
	for _, r := range s {
		if r == '\n' {
			lines = append(lines, cur.String())
			cur.Reset()
			curW = 0
			continue
		}
		rw := runeWidth(string(r))
		if curW+rw > width {
			lines = append(lines, cur.String())
			cur.Reset()
			curW = 0
		}
		cur.WriteRune(r)
		curW += rw
	}
	lines = append(lines, cur.String())
	return lines
}

// clampOffset 把滚动偏移钳制在 [0, totalLines-window] 区间
func clampOffset(offset, totalLines, window int) int {
	max := totalLines - window
	if max < 0 {
		max = 0
	}
	if offset > max {
		return max
	}
	if offset < 0 {
		return 0
	}
	return offset
}

// padLine 把行补齐到指定显示宽度;已超宽的行原样返回(调用方需保证不超宽)。
// 宽度用 lipgloss.Width 计算,兼容含 ANSI 转义的样式行。
func padLine(s string, width int) string {
	if d := width - lipgloss.Width(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// replaceRuneAt 把字符串第 i 个字符替换为 r(按 rune 计)
func replaceRuneAt(s string, i int, r rune) string {
	rs := []rune(s)
	if i < 0 || i >= len(rs) {
		return s
	}
	rs[i] = r
	return string(rs)
}

// RenderTV 把内容行渲染进复古电视机造型;终端宽度不足 tvFullMinWidth 时
// 自动降级为单层圆角边框。content 每行显示宽度应不超过 TVContentWidth(termWidth)。
func RenderTV(termWidth int, content []string) string {
	w := tvOuterWidth(termWidth)
	cw := TVContentWidth(termWidth)

	padded := make([]string, len(content))
	for i, ln := range content {
		padded[i] = padLine(ln, cw)
	}

	if w < tvFullMinWidth {
		// 降级:单层圆角边框
		var sb strings.Builder
		sb.WriteString("╭" + strings.Repeat("─", cw+2) + "╮\n")
		for _, ln := range padded {
			sb.WriteString("│ " + ln + " │\n")
		}
		sb.WriteString("╰" + strings.Repeat("─", cw+2) + "╯")
		return sb.String()
	}

	// 屏幕框(内层)
	var rows []string
	rows = append(rows, "╭"+strings.Repeat("─", cw+2)+"╮")
	for _, ln := range padded {
		rows = append(rows, "│ "+ln+" │")
	}
	rows = append(rows, "╰"+strings.Repeat("─", cw+2)+"╯")

	var sb strings.Builder
	// 天线
	mid := w / 2
	sb.WriteString(strings.Repeat(" ", mid-2) + `\ | /` + "\n")
	sb.WriteString(strings.Repeat(" ", mid-1) + `\|/` + "\n")
	// 外框上沿,中央与天线相接
	top := "╭" + strings.Repeat("─", w-2) + "╮"
	sb.WriteString(replaceRuneAt(top, mid, '┴') + "\n")
	// 外框内容行,右侧带装饰列
	for i, row := range rows {
		sb.WriteString("│" + row + tvDeco(i, len(rows)) + "│\n")
	}
	sb.WriteString("╰" + strings.Repeat("─", w-2) + "╯\n")
	// 支脚
	sb.WriteString(strings.Repeat(" ", 4) + "╱" + strings.Repeat(" ", w-10) + "╲")
	return sb.String()
}

// tvDeco 返回电视右侧装饰列第 i 行(共 total 行)的内容,固定 tvSideWidth 列宽
func tvDeco(i, total int) string {
	switch {
	case i == 1:
		return " ○  "
	case i == 2:
		return " □  "
	case i == total-2:
		return " ◎  "
	case i >= 4 && i <= total-4:
		return " ▓▓ "
	default:
		return "    "
	}
}
