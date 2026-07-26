package tui

import (
	"strings"
	"testing"
)

// TestRenderSegment 验证三种段落的渲染规则:正文换行、选择带前缀样式、标题前置空行并居中
func TestRenderSegment(t *testing.T) {
	// 事件段:按宽度换行(每汉字 2 列,8 列宽 → 4 字/行)
	lines := renderSegment(segment{kind: segEvent, text: "床前明月光疑是地上霜"}, 8)
	if len(lines) != 3 {
		t.Fatalf("事件段行数 = %d, want 3: %q", len(lines), lines)
	}
	// 选择段:带「▸ 你选择了「」」前缀
	lines = renderSegment(segment{kind: segChoice, text: "闭门苦读"}, 40)
	if len(lines) != 1 || !strings.Contains(lines[0], "你选择了「闭门苦读」") {
		t.Fatalf("选择段渲染异常: %q", lines)
	}
	// 标题段:前置空行,标题含正文
	lines = renderSegment(segment{kind: segHeader, text: "15岁 · 春"}, 40)
	if len(lines) != 2 || lines[0] != "" || !strings.Contains(lines[1], "15岁 · 春") {
		t.Fatalf("标题段渲染异常: %q", lines)
	}
	// 宽度 40 时居中 padding 生效:标题前有前导空格(在样式文本内部,不受 ANSI 码影响)
	if !strings.Contains(lines[1], " ─── 15岁") {
		t.Errorf("标题段应有居中前导空格: %q", lines[1])
	}
	// 窄宽度下 pad 钳 0,不 panic 且仍返回 2 行
	lines = renderSegment(segment{kind: segHeader, text: "15岁 · 春"}, 10)
	if len(lines) != 2 {
		t.Errorf("窄宽度标题段行数 = %d, want 2: %q", len(lines), lines)
	}
}

// TestHeaderText 验证回合标题格式
func TestHeaderText(t *testing.T) {
	got := headerText(15, 0) // 0 = SeasonSpring
	if got != "15岁 · 春" {
		t.Errorf("headerText = %q, want %q", got, "15岁 · 春")
	}
}
