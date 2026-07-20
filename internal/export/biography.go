package export

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wilenWang/three-body/internal/domain"
	"github.com/wilenWang/three-body/internal/dynasty"
	"github.com/wilenWang/three-body/internal/llm"
	"github.com/wilenWang/three-body/internal/save"
)

// Biography 生成传记 Markdown 并写盘;若 polish 为 true 且 provider 可用,则调用润色
func Biography(l *domain.Life, polish bool, provider llm.Provider) (string, error) {
	if l == nil {
		return "", fmt.Errorf("nil life")
	}
	raw := Assemble(l)
	if polish && provider != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		if p, err := provider.PolishBiography(ctx, raw); err == nil && p != "" {
			raw = p
		}
	}
	path, err := writeFile(l, raw)
	if err != nil {
		return "", err
	}
	return path, nil
}

// Assemble 拼接离线 Markdown
func Assemble(l *domain.Life) string {
	p := l.Player
	info := dynasty.InfoOf(p.Dynasty)
	var sb strings.Builder
	fmt.Fprintf(&sb, "# %s 传\n\n", p.Name)
	fmt.Fprintf(&sb, "- 朝代:%s(%d–%d)\n", info.Name, info.EraStart, info.EraEnd)
	fmt.Fprintf(&sb, "- 性别:%s\n", p.Gender)
	fmt.Fprintf(&sb, "- 阶层:%s\n", p.SocialClass)
	fmt.Fprintf(&sb, "- 享年:%d 岁\n", l.Turn.Age)
	fmt.Fprintf(&sb, "- 八字:%s · %s · %s · %s\n", p.BaZi.Year, p.BaZi.Month, p.BaZi.Day, p.BaZi.Hour)
	fmt.Fprintf(&sb, "- 格局:%s · 日主 %s %s\n\n", p.BaZi.Pattern, p.BaZi.DayMasterElement, p.BaZi.DayMasterStrength)
	sb.WriteString("---\n\n")

	buckets := map[string][]domain.ChronicleEntry{
		"少年": nil, "及冠": nil, "壮年": nil, "晚年": nil,
	}
	order := []string{"少年", "及冠", "壮年", "晚年"}
	for _, e := range l.Chronicle.Entries {
		switch {
		case e.Age < 16:
			buckets["少年"] = append(buckets["少年"], e)
		case e.Age < 30:
			buckets["及冠"] = append(buckets["及冠"], e)
		case e.Age < 50:
			buckets["壮年"] = append(buckets["壮年"], e)
		default:
			buckets["晚年"] = append(buckets["晚年"], e)
		}
	}
	for _, name := range order {
		list := buckets[name]
		if len(list) == 0 {
			continue
		}
		fmt.Fprintf(&sb, "## 卷 · %s\n\n", name)
		for _, e := range list {
			fmt.Fprintf(&sb, "**%d岁 %s** %s\n\n", e.Age, e.Season, e.Summary)
			if e.FullText != "" {
				sb.WriteString(e.FullText + "\n\n")
			}
			if e.Choice != "" {
				fmt.Fprintf(&sb, "> 选择:%s\n\n", e.Choice)
			}
		}
	}

	a := p.Attributes
	sb.WriteString("---\n\n")
	sb.WriteString("## 附录 · 命理\n\n")
	fmt.Fprintf(&sb, "- 命理标签:%s\n", strings.Join(p.BaZi.Personality, "、"))
	fmt.Fprintf(&sb, "- 属性终值:体%d · 智%d · 魅%d · 意%d · 运%d · 财%d\n",
		a.Constitution, a.Intellect, a.Charisma, a.Willpower, a.Fortune, a.Wealth)
	return sb.String()
}

func writeFile(l *domain.Life, content string) (string, error) {
	dir, err := save.ExportsDir()
	if err != nil {
		return "", err
	}
	if err := save.EnsureDir(dir); err != nil {
		return "", err
	}
	info := dynasty.InfoOf(l.Player.Dynasty)
	base := fmt.Sprintf("%s-%s-传", info.Name, sanitize(l.Player.Name))
	path := filepath.Join(dir, base+".md")
	// 重名递增
	if _, err := os.Stat(path); err == nil {
		for i := 2; i < 999; i++ {
			try := filepath.Join(dir, fmt.Sprintf("%s(%d).md", base, i))
			if _, err := os.Stat(try); os.IsNotExist(err) {
				path = try
				break
			}
		}
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func sanitize(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, "\\", "_")
	if s == "" {
		return "无名"
	}
	return s
}
