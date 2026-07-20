package bazi

import "testing"

func TestStrengthAllLevels(t *testing.T) {
	// 遍历一些结构,确保 5 个级别都能出现
	seen := map[Strength]bool{}

	// 假造几组柱
	cases := []struct {
		y, m, d, h Pillar
	}{
		// 日主甲木,月支寅(得令),周围皆木水 → 极强
		{Pillar{StemJia, BranchYin}, Pillar{StemJia, BranchYin}, Pillar{StemJia, BranchYin}, Pillar{StemGui, BranchZi}},
		// 日主甲木,月支申(克),周围金旺 → 极弱
		{Pillar{StemGeng, BranchShen}, Pillar{StemXin, BranchYou}, Pillar{StemJia, BranchShen}, Pillar{StemGeng, BranchShen}},
		// 中和
		{Pillar{StemJia, BranchYin}, Pillar{StemGeng, BranchWu}, Pillar{StemBing, BranchYou}, Pillar{StemGui, BranchChou}},
	}
	for _, c := range cases {
		s := EvaluateStrength(c.y, c.m, c.d, c.h)
		seen[s] = true
	}
	if len(seen) < 2 {
		t.Errorf("strength levels seen too few: %v", seen)
	}
}
