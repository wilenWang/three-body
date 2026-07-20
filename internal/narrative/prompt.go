package narrative

import (
	"fmt"
	"sort"
	"strings"

	"github.com/wilenWang/three-body/internal/bazi"
	"github.com/wilenWang/three-body/internal/domain"
)

// SystemPrompt 稳定不变
const SystemPrompt = `你是一位为文字冒险游戏生成剧情的作者。
风格:古典白话,简洁,写实,不滥用成语。
规则:严格按 JSON 输出;每个事件叙述不超过 120 字;选项 2-4 个,后果差异明显。
禁止:使用现代词汇(如"电话"、"公司")、跨朝代人物、破碎的 JSON。
输出必须是且仅是一个合法的 JSON 对象,不要额外解释、不要 Markdown 代码块。`

// BuildCharacterCard 组装人物卡(每命固定)
func BuildCharacterCard(p domain.Player) string {
	b := p.BaZi
	var sb strings.Builder
	fmt.Fprintf(&sb, "姓名:%s\n", nameOrPending(p.Name))
	fmt.Fprintf(&sb, "性别:%s\n", p.Gender)
	fmt.Fprintf(&sb, "朝代:%s\n", p.Dynasty)
	fmt.Fprintf(&sb, "社会阶层:%s\n", p.SocialClass)
	fmt.Fprintf(&sb, "四柱:%s %s %s %s\n", b.Year, b.Month, b.Day, b.Hour)
	fmt.Fprintf(&sb, "五行:金%d 木%d 水%d 火%d 土%d\n",
		b.FiveElements[bazi.ElementMetal],
		b.FiveElements[bazi.ElementWood],
		b.FiveElements[bazi.ElementWater],
		b.FiveElements[bazi.ElementFire],
		b.FiveElements[bazi.ElementEarth])
	fmt.Fprintf(&sb, "日主:%s %s\n", b.DayMasterElement, b.DayMasterStrength)
	fmt.Fprintf(&sb, "格局:%s\n", b.Pattern)
	fmt.Fprintf(&sb, "命理标签:%s\n", strings.Join(b.Personality, "、"))
	return sb.String()
}

func nameOrPending(s string) string {
	if s == "" {
		return "(未定)"
	}
	return s
}

// BuildCurrentContext 组装本回合上下文
func BuildCurrentContext(l *domain.Life) string {
	a := l.Player.Attributes
	var sb strings.Builder
	fmt.Fprintf(&sb, "当前:%d岁 · %s\n", l.Turn.Age, l.Turn.Season)
	fmt.Fprintf(&sb, "属性:体%d 智%d 魅%d 意%d 运%d 财%d\n",
		a.Constitution, a.Intellect, a.Charisma, a.Willpower, a.Fortune, a.Wealth)
	if len(l.Flags) > 0 {
		fmt.Fprintf(&sb, "状态:%s\n", formatFlags(l.Flags))
	}
	// 相关往事
	rel := l.Chronicle.Retrieve(domain.RetrieveOpts{CurrentAge: l.Turn.Age, Limit: 5, MaxChars: 200})
	if len(rel) > 0 {
		sb.WriteString("往事:\n")
		for _, e := range rel {
			fmt.Fprintf(&sb, "  · %d岁 %s\n", e.Age, e.Summary)
		}
	}
	return sb.String()
}

func formatFlags(f map[string]any) string {
	keys := make([]string, 0, len(f))
	for k := range f {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, f[k]))
	}
	return strings.Join(parts, ", ")
}
