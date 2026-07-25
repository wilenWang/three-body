package tui

import (
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestWrapText(t *testing.T) {
	cases := []struct {
		name  string
		in    string
		width int
		want  []string
	}{
		{"空串", "", 10, []string{""}},
		{"短行不换", "你好", 10, []string{"你好"}},
		{"中文按宽度断行", "你好世界啊", 4, []string{"你好", "世界", "啊"}},
		{"英文按宽度断行", "hello", 3, []string{"hel", "lo"}},
		{"中英混排", "ab你cd", 4, []string{"ab你", "cd"}},
		{"显式换行", "一\n二", 10, []string{"一", "二"}},
		{"宽度兜底为1", "abc", 0, []string{"a", "b", "c"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := wrapText(c.in, c.width)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("wrapText(%q, %d) = %q, want %q", c.in, c.width, got, c.want)
			}
		})
	}
}

func TestClampOffset(t *testing.T) {
	cases := []struct {
		name               string
		offset, total, win int
		want               int
	}{
		{"正常", 3, 20, 8, 3},
		{"负值归零", -2, 20, 8, 0},
		{"超界钳到最大", 99, 20, 8, 12},
		{"内容不足一屏", 5, 6, 8, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := clampOffset(c.offset, c.total, c.win); got != c.want {
				t.Errorf("clampOffset(%d, %d, %d) = %d, want %d", c.offset, c.total, c.win, got, c.want)
			}
		})
	}
}

func TestTVContentWidth(t *testing.T) {
	cases := []struct {
		term, want int
	}{
		{0, 70},  // 未收到 WindowSizeMsg 时按 80 列兜底
		{80, 70}, // 完整电视:80-2外框-4装饰-2屏幕框-2内边距
		{72, 62}, // 完整电视下限
		{71, 67}, // 降级:71-2边框-2内边距
		{60, 56},
	}
	for _, c := range cases {
		if got := TVContentWidth(c.term); got != c.want {
			t.Errorf("TVContentWidth(%d) = %d, want %d", c.term, got, c.want)
		}
	}
}

func TestRenderTVFull(t *testing.T) {
	// 6 行内容 → 屏幕框共 8 行,旋钮 ○ □、扬声器 ▓、旋钮 ◎ 各居其位互不重叠
	out := RenderTV(80, []string{"hello", "世界", "c", "d", "e", "f"})
	for _, marker := range []string{"┴", "○", "□", "▓", "◎", "╱", "hello", "世界"} {
		if !strings.Contains(out, marker) {
			t.Errorf("完整电视机缺少元素 %q", marker)
		}
	}
	// 天线 2 行 + 外框上沿 1 行 + (屏幕框 2 行 + 内容 6 行) + 外框下沿 1 行 + 支脚 1 行
	if n := len(strings.Split(out, "\n")); n != 13 {
		t.Errorf("行数 = %d, want 13", n)
	}
}

func TestRenderTVDegraded(t *testing.T) {
	out := RenderTV(60, []string{"hello"})
	if strings.Contains(out, "┴") || strings.Contains(out, "○") {
		t.Error("窄终端不应出现天线/旋钮装饰")
	}
	if !strings.Contains(out, "╭") || !strings.Contains(out, "╰") {
		t.Error("降级模式应保留圆角边框")
	}
	// 屏幕框 2 行 + 内容 1 行
	if n := len(strings.Split(out, "\n")); n != 3 {
		t.Errorf("行数 = %d, want 3", n)
	}
}

// TestRenderTVLineWidths 验证完整模式下外框各行显示宽度一致(防止右边框锯齿)
func TestRenderTVLineWidths(t *testing.T) {
	out := RenderTV(80, []string{"hello", "世界", "c", "d", "e", "f"})
	lines := strings.Split(out, "\n")
	// 天线(前两行)与支脚(末行)为内缩装饰,其余行(外框上沿至下沿)宽度应一致
	for i := 2; i < len(lines)-1; i++ {
		if w := lipgloss.Width(lines[i]); w != 80 {
			t.Errorf("第 %d 行宽度 = %d, want 80: %q", i, w, lines[i])
		}
	}
}
