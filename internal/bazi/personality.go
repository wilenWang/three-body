package bazi

// DerivePersonality 根据格局、五行、日主生成 3-6 个中文命理标签
func DerivePersonality(wu [5]int, strength Strength, pattern Pattern, dayStem Stem) []string {
	var tags []string

	switch pattern {
	case PatternZhengGuan:
		tags = append(tags, "端方守正,宜为官吏")
	case PatternQiSha:
		tags = append(tags, "性情刚烈,不畏权贵")
	case PatternShangGuan:
		tags = append(tags, "才思敏捷,言辞犀利")
	case PatternShiShen:
		tags = append(tags, "温厚多才,有口福")
	case PatternZhengCai:
		tags = append(tags, "勤俭持家,财源正道")
	case PatternPianCai:
		tags = append(tags, "机敏善贾,财来财去")
	case PatternZhengYin:
		tags = append(tags, "喜读诗书,近文墨")
	case PatternPianYin:
		tags = append(tags, "思虑深沉,善偏门之学")
	case PatternCong:
		tags = append(tags, "命随大势,大起大落")
	case PatternHua:
		tags = append(tags, "变化莫测,机缘异常")
	}

	// 五行偏向
	maxIdx := 0
	minIdx := 0
	for i := 1; i < 5; i++ {
		if wu[i] > wu[maxIdx] {
			maxIdx = i
		}
		if wu[i] < wu[minIdx] {
			minIdx = i
		}
	}
	switch Element(maxIdx) {
	case ElementMetal:
		tags = append(tags, "金气凛然,决断果敢")
	case ElementWood:
		tags = append(tags, "木气发越,仁而好生")
	case ElementWater:
		tags = append(tags, "水性智巧,好学善思")
	case ElementFire:
		tags = append(tags, "火性外扬,热烈坦率")
	case ElementEarth:
		tags = append(tags, "土性厚重,信实端凝")
	}
	if wu[minIdx] == 0 {
		tags = append(tags, "缺"+Element(minIdx).String()+",此路多蹇")
	}

	// 日主强弱
	switch strength {
	case StrengthExtStrong:
		tags = append(tags, "日主极旺,性情刚愎")
	case StrengthStrong:
		tags = append(tags, "日主偏旺,自立自强")
	case StrengthBalanced:
		tags = append(tags, "日主中和,身心安泰")
	case StrengthWeak:
		tags = append(tags, "日主偏弱,依赖他人")
	case StrengthExtWeak:
		tags = append(tags, "日主极弱,身心多病")
	}

	// 帝王格候选(from + 极强/极弱)
	if (pattern == PatternCong || pattern == PatternHua) &&
		(strength == StrengthExtStrong || strength == StrengthExtWeak) {
		// 至少财官印中两旺
		dayEl := dayStem.Element()
		strong := 0
		if wu[caiElement(dayEl)] >= 2 {
			strong++
		}
		if wu[guanElement(dayEl)] >= 2 {
			strong++
		}
		if wu[yinElement(dayEl)] >= 2 {
			strong++
		}
		if strong >= 2 {
			tags = append(tags, "帝王格")
		}
	}

	return tags
}

func guanElement(day Element) Element {
	// 克我 = 官
	switch day {
	case ElementWood:
		return ElementMetal
	case ElementFire:
		return ElementWater
	case ElementEarth:
		return ElementWood
	case ElementMetal:
		return ElementFire
	case ElementWater:
		return ElementEarth
	}
	return ElementEarth
}

func yinElement(day Element) Element {
	// 生我 = 印
	switch day {
	case ElementWood:
		return ElementWater
	case ElementFire:
		return ElementWood
	case ElementEarth:
		return ElementFire
	case ElementMetal:
		return ElementEarth
	case ElementWater:
		return ElementMetal
	}
	return ElementEarth
}
