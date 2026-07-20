package domain

import (
	"testing"

	"github.com/wilenWang/three-body/internal/bazi"
)

func TestDetermineSocialClass(t *testing.T) {
	cases := []struct {
		name    string
		b       bazi.BaZi
		a       bazi.Attributes
		wantMin SocialClass
		wantMax SocialClass
	}{
		{
			name:    "low all → peasant/slave",
			b:       bazi.BaZi{Pattern: bazi.PatternNone},
			a:       bazi.Attributes{Wealth: 20, Fortune: 20, Intellect: 20, Constitution: 20, Willpower: 20},
			wantMin: ClassSlave, wantMax: ClassPeasant,
		},
		{
			name:    "high wealth+fortune → noble",
			b:       bazi.BaZi{Pattern: bazi.PatternZhengGuan},
			a:       bazi.Attributes{Wealth: 90, Fortune: 90, Intellect: 80, Willpower: 80},
			wantMin: ClassScholar, wantMax: ClassNoble,
		},
		{
			name: "emperor",
			b: bazi.BaZi{
				Pattern:     bazi.PatternCong,
				Personality: []string{"帝王格"},
			},
			a:       bazi.Attributes{Wealth: 95, Fortune: 95, Intellect: 90, Willpower: 90},
			wantMin: ClassImperial, wantMax: ClassImperial,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DetermineSocialClass(c.b, c.a)
			if got < c.wantMin || got > c.wantMax {
				t.Errorf("got %s, want %s-%s", got, c.wantMin, c.wantMax)
			}
		})
	}
}

func TestClassAndDynastyStrings(t *testing.T) {
	for _, c := range []SocialClass{ClassSlave, ClassPeasant, ClassArtisan, ClassSoldier, ClassMerchant, ClassScholar, ClassNoble, ClassImperial} {
		if c.String() == "?" {
			t.Errorf("bad class name for %d", c)
		}
	}
	if SocialClass(-1).String() != "?" {
		t.Error("invalid class")
	}
	for _, d := range AllDynasties() {
		if d.String() == "?" {
			t.Errorf("bad dynasty name for %d", d)
		}
	}
	if Dynasty(-1).String() != "?" {
		t.Error("invalid dynasty")
	}
	if Gender(0).String() != "男" || Gender(1).String() != "女" {
		t.Error("gender name")
	}
	for _, s := range []Season{SeasonSpring, SeasonSummer, SeasonAutumn, SeasonWinter} {
		if s.String() == "?" {
			t.Errorf("bad season %d", s)
		}
	}
	if Season(-1).String() != "?" {
		t.Error("invalid season")
	}
}
