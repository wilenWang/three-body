package bazi

import (
	"strings"
	"testing"
)

func TestPersonalityContainsPatternTag(t *testing.T) {
	wu := [5]int{2, 2, 2, 1, 1}
	tags := DerivePersonality(wu, StrengthBalanced, PatternShangGuan, StemJia)
	joined := strings.Join(tags, "|")
	if !strings.Contains(joined, "才思敏捷") {
		t.Errorf("expect 伤官格 tag: %v", tags)
	}
}

func TestPersonalityEmperorTag(t *testing.T) {
	// 从格 + 极强 + 财官印各 >=2
	dayStem := StemJia
	// 甲木:财=土,官=金,印=水
	wu := [5]int{3, 0, 3, 0, 3} // 金3, 水3, 土3
	tags := DerivePersonality(wu, StrengthExtStrong, PatternCong, dayStem)
	found := false
	for _, tag := range tags {
		if tag == "帝王格" {
			found = true
		}
	}
	if !found {
		t.Errorf("expect 帝王格: %v", tags)
	}
}

func TestGuanYinElement(t *testing.T) {
	if guanElement(ElementWood) != ElementMetal {
		t.Error("wood guan should be metal")
	}
	if yinElement(ElementFire) != ElementWood {
		t.Error("fire yin should be wood")
	}
}
