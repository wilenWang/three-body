package bazi

// Attributes 玩家 6 项数值属性
type Attributes struct {
	Constitution int // 体质
	Intellect    int // 智力
	Charisma     int // 魅力
	Willpower    int // 意志
	Fortune      int // 气运
	Wealth       int // 财帛
}

// clamp 到 [10, 95]
func clampAttr(v int) int {
	if v < 10 {
		return 10
	}
	if v > 95 {
		return 95
	}
	return v
}

// ComputeAttributes 从五行分布 + 日主强弱 + 格局 + 日干,推 6 项属性
// wu: 金木水火土
func ComputeAttributes(wu [5]int, strength Strength, pattern Pattern, dayStem Stem) Attributes {
	// 5.1 表:
	// 体质:火+5, 土+4, 金+2
	// 智力:水+5, 木+3
	// 魅力:火+4, 木+3, 水+1
	// 意志:金+4, 土+3
	// 气运:基础50 + 格局分*0.3(+强弱修正)
	// 财帛:基础40 + 财星数*8
	base := 40
	con := base + wu[ElementFire]*5 + wu[ElementEarth]*4 + wu[ElementMetal]*2
	intl := base + wu[ElementWater]*5 + wu[ElementWood]*3
	chr := base + wu[ElementFire]*4 + wu[ElementWood]*3 + wu[ElementWater]
	wil := base + wu[ElementMetal]*4 + wu[ElementEarth]*3

	// 财星:日主所克五行的数量
	dayEl := dayStem.Element()
	caiEl := caiElement(dayEl)
	wealth := base + wu[caiEl]*8

	fort := 50 + int(float64(pattern.Score())*0.3)

	// 格局修正
	switch pattern {
	case PatternZhengGuan:
		wil += 5
		chr += 3
	case PatternShangGuan:
		intl += 8
		chr += 5
		wil -= 5
	case PatternShiShen:
		chr += 5
		con += 5
	case PatternQiSha:
		wil += 8
		con += 3
	case PatternCong, PatternHua:
		fort += 15
	}

	// 日主强弱对气运的修正
	switch strength {
	case StrengthExtStrong, StrengthExtWeak:
		fort -= 10
	case StrengthBalanced:
		fort += 10
	}

	return Attributes{
		Constitution: clampAttr(con),
		Intellect:    clampAttr(intl),
		Charisma:     clampAttr(chr),
		Willpower:    clampAttr(wil),
		Fortune:      clampAttr(fort),
		Wealth:       clampAttr(wealth),
	}
}

// caiElement 日主所克 = 财星
func caiElement(day Element) Element {
	switch day {
	case ElementWood:
		return ElementEarth
	case ElementFire:
		return ElementMetal
	case ElementEarth:
		return ElementWater
	case ElementMetal:
		return ElementWood
	case ElementWater:
		return ElementFire
	}
	return ElementEarth
}
