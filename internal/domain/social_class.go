package domain

import "github.com/wilenWang/three-body/internal/bazi"

// DetermineSocialClass 按 spec §5.3 计算
// score = 财帛×0.4 + 气运×0.3 + 格局分×0.3
// 皇族:score >= 90 且有「帝王格」标签
func DetermineSocialClass(b bazi.BaZi, a bazi.Attributes) SocialClass {
	score := float64(a.Wealth)*0.4 + float64(a.Fortune)*0.3 + float64(b.Pattern.Score())*0.3

	hasEmperor := false
	for _, tag := range b.Personality {
		if tag == "帝王格" {
			hasEmperor = true
			break
		}
	}
	if score >= 90 && hasEmperor {
		return ClassImperial
	}
	switch {
	case score >= 75:
		return ClassNoble
	case score >= 55:
		// 智力/财帛偏向决定士/商
		if a.Intellect >= a.Wealth {
			return ClassScholar
		}
		return ClassMerchant
	case score >= 35:
		// 意志/体质偏向决定工/军
		if a.Willpower >= a.Constitution {
			return ClassSoldier
		}
		return ClassArtisan
	case score >= 15:
		return ClassPeasant
	default:
		return ClassSlave
	}
}
