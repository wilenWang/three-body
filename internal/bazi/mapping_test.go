package bazi

import "testing"

func TestComputeAttributesClamp(t *testing.T) {
	// 极端五行:全火(实际不可能,只是极端 stress test)
	wu := [5]int{0, 0, 0, 100, 0}
	a := ComputeAttributes(wu, StrengthBalanced, PatternNone, StemBing)
	if a.Constitution > 95 || a.Charisma > 95 {
		t.Errorf("clamp not applied: %+v", a)
	}
	// 全零
	wu = [5]int{}
	a = ComputeAttributes(wu, StrengthExtWeak, PatternNone, StemJia)
	// Base 40 - 10(极弱)= 40 for others, 30 for fortune
	if a.Fortune < 10 {
		t.Errorf("fortune under floor: %d", a.Fortune)
	}
}

func TestCaiElement(t *testing.T) {
	if caiElement(ElementWood) != ElementEarth {
		t.Error("wood cai should be earth")
	}
	if caiElement(ElementFire) != ElementMetal {
		t.Error("fire cai should be metal")
	}
	if caiElement(ElementWater) != ElementFire {
		t.Error("water cai should be fire")
	}
}
