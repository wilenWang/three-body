package bazi

import "testing"

func TestCountFiveElementsBasic(t *testing.T) {
	// 甲子 甲子 甲子 甲子:天干全木,地支全水(子藏癸水)
	p := Pillar{Stem: StemJia, Branch: BranchZi}
	wu := CountFiveElements(p, p, p, p)
	// 木 = 4(天干) + 0(藏) = 4
	// 水 = 0 + 4×1 = 4
	if wu[ElementWood] != 4 {
		t.Errorf("wood want 4 got %d", wu[ElementWood])
	}
	if wu[ElementWater] != 4 {
		t.Errorf("water want 4 got %d", wu[ElementWater])
	}
}

func TestRelationScore(t *testing.T) {
	if relationScore(ElementWood, ElementWood) != 1 {
		t.Error("same should be +1")
	}
	if relationScore(ElementWater, ElementWood) != 1 {
		t.Error("water gen wood should be +1")
	}
	if relationScore(ElementMetal, ElementWood) != -1 {
		t.Error("metal overcomes wood should be -1")
	}
	if relationScore(ElementWood, ElementMetal) != -1 {
		t.Error("wood overcome by metal should be -1")
	}
}
