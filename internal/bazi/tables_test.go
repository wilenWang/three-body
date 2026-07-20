package bazi

import "testing"

func TestStemBranchNames(t *testing.T) {
	// 覆盖所有 String / *FromName / Element / HiddenStems
	for i := 0; i < 10; i++ {
		s := Stem(i)
		if s.String() == "?" {
			t.Errorf("stem %d string invalid", i)
		}
		if StemFromName(s.String()) != s {
			t.Errorf("round trip stem %d", i)
		}
		_ = s.Element()
		_ = s.IsYang()
	}
	for i := 0; i < 12; i++ {
		b := Branch(i)
		if b.String() == "?" {
			t.Errorf("branch %d string invalid", i)
		}
		if BranchFromName(b.String()) != b {
			t.Errorf("round trip branch %d", i)
		}
		_ = b.Element()
		if len(b.HiddenStems()) == 0 {
			t.Errorf("branch %d has no hidden stems", i)
		}
	}
	// invalid
	if Stem(-1).String() != "?" {
		t.Error("invalid stem")
	}
	if Branch(-1).String() != "?" {
		t.Error("invalid branch")
	}
	if StemFromName("X") != -1 {
		t.Error("unknown stem name")
	}
	if BranchFromName("X") != -1 {
		t.Error("unknown branch name")
	}
	if Element(-1).String() != "?" {
		t.Error("invalid element")
	}
}

func TestPatternString(t *testing.T) {
	patterns := []Pattern{PatternNone, PatternZhengGuan, PatternQiSha, PatternShangGuan,
		PatternShiShen, PatternZhengCai, PatternPianCai, PatternZhengYin,
		PatternPianYin, PatternCong, PatternHua}
	for _, p := range patterns {
		if p.String() == "" {
			t.Errorf("pattern %d empty string", p)
		}
	}
	if Pattern(99).String() != "杂格" {
		t.Error("invalid pattern default")
	}
}

func TestStrengthString(t *testing.T) {
	for i := 0; i < 5; i++ {
		if Strength(i).String() == "?" {
			t.Errorf("strength %d invalid", i)
		}
	}
	if Strength(-1).String() != "?" {
		t.Error("invalid strength")
	}
}

func TestGuanYinCaiAllElements(t *testing.T) {
	for i := 0; i < 5; i++ {
		e := Element(i)
		_ = guanElement(e)
		_ = yinElement(e)
		_ = caiElement(e)
	}
}
