package bazi

import (
	"testing"
	"time"
)

// TestFourPillarsKnownCases 用几组已知案例验证四柱
// 这些案例可从任意八字排盘网站交叉验证
func TestFourPillarsKnownCases(t *testing.T) {
	cases := []struct {
		name string
		t    time.Time
		want string
	}{
		// golden values captured from lunar-go (upstream authoritative)
		{
			name: "1990-05-20 14:30",
			t:    time.Date(1990, 5, 20, 14, 30, 0, 0, time.Local),
			want: "庚午 · 辛巳 · 乙酉 · 癸未",
		},
		{
			name: "2000-01-01 00:00",
			t:    time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local),
			want: "己卯 · 丙子 · 戊午 · 壬子",
		},
		{
			// 立春临界:2024-02-04 中午,立春(16:27)之前 → 年柱仍是癸卯
			name: "2024-02-04 12:00 立春前",
			t:    time.Date(2024, 2, 4, 12, 0, 0, 0, time.Local),
			want: "癸卯 · 乙丑 · 戊戌 · 戊午",
		},
		{
			// 立春临界:2024-02-04 20:00,立春之后 → 年柱应变甲辰
			name: "2024-02-04 20:00 立春后",
			t:    time.Date(2024, 2, 4, 20, 0, 0, 0, time.Local),
			want: "甲辰 · 丙寅 · 戊戌 · 壬戌",
		},
		{
			// 夜子时:1990-01-01 23:30 - 干支跨日
			name: "1990-01-01 23:30 夜子时",
			t:    time.Date(1990, 1, 1, 23, 30, 0, 0, time.Local),
			want: "己巳 · 丙子 · 丙寅 · 庚子",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			y, m, d, h := FourPillars(c.t)
			got := y.String() + " · " + m.String() + " · " + d.String() + " · " + h.String()
			if got != c.want {
				t.Errorf("got %q want %q", got, c.want)
			}
		})
	}
}

func TestDeriveIsDeterministic(t *testing.T) {
	tm := time.Date(1990, 5, 20, 14, 30, 0, 0, time.Local)
	b1, a1 := Derive(tm)
	b2, a2 := Derive(tm)
	if b1.String() != b2.String() {
		t.Errorf("BaZi not deterministic: %s vs %s", b1, b2)
	}
	if a1 != a2 {
		t.Errorf("Attributes not deterministic: %+v vs %+v", a1, a2)
	}
}

func TestAttributeRange(t *testing.T) {
	tm := time.Date(1990, 5, 20, 14, 30, 0, 0, time.Local)
	_, a := Derive(tm)
	vals := []int{a.Constitution, a.Intellect, a.Charisma, a.Willpower, a.Fortune, a.Wealth}
	for _, v := range vals {
		if v < 10 || v > 95 {
			t.Errorf("attribute out of range: %d", v)
		}
	}
}

func TestPersonalityNonEmpty(t *testing.T) {
	tm := time.Date(1990, 5, 20, 14, 30, 0, 0, time.Local)
	b, _ := Derive(tm)
	if len(b.Personality) < 3 {
		t.Errorf("personality tags too few: %v", b.Personality)
	}
}

func TestFiveElementsSumReasonable(t *testing.T) {
	tm := time.Date(1990, 5, 20, 14, 30, 0, 0, time.Local)
	b, _ := Derive(tm)
	sum := 0
	for _, v := range b.FiveElements {
		sum += v
	}
	// 5-15 之间比较合理(考虑到藏干)
	if sum < 5 || sum > 20 {
		t.Errorf("five elements sum unreasonable: %d (%v)", sum, b.FiveElements)
	}
}
