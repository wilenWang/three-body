package bazi

import "testing"

func TestTenGodOf(t *testing.T) {
	// 日主甲木, 甲同类 → 比肩
	if tenGodOf(StemJia, StemJia) != "比肩" {
		t.Error("甲对甲 want 比肩")
	}
	// 日主甲木, 乙同类阴 → 劫财
	if tenGodOf(StemYi, StemJia) != "劫财" {
		t.Error("乙对甲 want 劫财")
	}
	// 日主甲木, 丙 我生同阳 → 食神
	if tenGodOf(StemBing, StemJia) != "食神" {
		t.Error("丙对甲 want 食神")
	}
	// 日主甲木, 庚 克我同阳 → 七杀
	if tenGodOf(StemGeng, StemJia) != "七杀" {
		t.Error("庚对甲 want 七杀")
	}
}

func TestPatternScoreCoversAll(t *testing.T) {
	patterns := []Pattern{
		PatternNone, PatternZhengGuan, PatternQiSha, PatternShangGuan,
		PatternShiShen, PatternZhengCai, PatternPianCai, PatternZhengYin,
		PatternPianYin, PatternCong, PatternHua,
	}
	for _, p := range patterns {
		if p.Score() <= 0 {
			t.Errorf("%s score should be > 0", p)
		}
	}
}
