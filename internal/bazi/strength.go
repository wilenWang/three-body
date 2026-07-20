package bazi

// Strength 日主强弱
type Strength int

const (
	StrengthExtWeak   Strength = iota // 极弱
	StrengthWeak                      // 偏弱
	StrengthBalanced                  // 中和
	StrengthStrong                    // 偏强
	StrengthExtStrong                 // 极强
)

var strengthNames = [5]string{"极弱", "偏弱", "中和", "偏强", "极强"}

func (s Strength) String() string {
	if s < 0 || int(s) >= len(strengthNames) {
		return "?"
	}
	return strengthNames[s]
}

// EvaluateStrength 简化的日主强弱评估
// 计分规则:
//   - 得令(月支五行 == 日干五行或生日干)+3;月支克/耗/泄日干 -1
//   - 每个天干/地支主气与日干同类或生日干 +1,克/耗/泄 -1
//   - 得地(日支同类或生日干)+2
//
// 最终分数映射:<-4 极弱, -4~-2 偏弱, -1~1 中和, 2~4 偏强, >4 极强
func EvaluateStrength(year, month, day, hour Pillar) Strength {
	dayEl := day.Stem.Element()
	score := 0

	// 月令
	monthEl := month.Branch.Element()
	score += relationScore(monthEl, dayEl) * 3

	// 各柱天干
	for _, s := range []Stem{year.Stem, month.Stem, hour.Stem} {
		score += relationScore(s.Element(), dayEl)
	}
	// 各柱地支主气(除月支已单独计)
	for _, b := range []Branch{year.Branch, day.Branch, hour.Branch} {
		score += relationScore(b.Element(), dayEl)
	}

	// 得地
	if relationScore(day.Branch.Element(), dayEl) >= 1 {
		score += 2
	}

	switch {
	case score <= -5:
		return StrengthExtWeak
	case score <= -2:
		return StrengthWeak
	case score <= 1:
		return StrengthBalanced
	case score <= 4:
		return StrengthStrong
	default:
		return StrengthExtStrong
	}
}

// relationScore 判断 other 对 self 的关系:
//   - 同类 / 生我 → +1
//   - 我生 / 我克 → -1(耗、泄)
//   - 克我 → -1
func relationScore(other, self Element) int {
	if other == self {
		return 1
	}
	if generates(other, self) { // 生我
		return 1
	}
	if generates(self, other) { // 我生(泄)
		return -1
	}
	if overcomes(other, self) { // 克我
		return -1
	}
	if overcomes(self, other) { // 我克(耗)
		return -1
	}
	return 0
}

// generates 相生:木生火, 火生土, 土生金, 金生水, 水生木
func generates(a, b Element) bool {
	switch a {
	case ElementWood:
		return b == ElementFire
	case ElementFire:
		return b == ElementEarth
	case ElementEarth:
		return b == ElementMetal
	case ElementMetal:
		return b == ElementWater
	case ElementWater:
		return b == ElementWood
	}
	return false
}

// overcomes 相克:木克土, 土克水, 水克火, 火克金, 金克木
func overcomes(a, b Element) bool {
	switch a {
	case ElementWood:
		return b == ElementEarth
	case ElementEarth:
		return b == ElementWater
	case ElementWater:
		return b == ElementFire
	case ElementFire:
		return b == ElementMetal
	case ElementMetal:
		return b == ElementWood
	}
	return false
}
