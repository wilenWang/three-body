package domain

import "testing"

func TestChronicleAppendAndRetrieve(t *testing.T) {
	c := &Chronicle{}
	c.Append(ChronicleEntry{Age: 1, Category: CatBirth, Summary: "生于寒门", Fixed: true, Tags: []string{"出身"}})
	c.Append(ChronicleEntry{Age: 6, Category: CatEdu, Summary: "入蒙学", Tags: []string{"读书"}})
	c.Append(ChronicleEntry{Age: 18, Category: CatCareer, Summary: "举孝廉", Tags: []string{"仕途"}})
	c.Append(ChronicleEntry{Age: 22, Category: CatCareer, Summary: "任县丞", Tags: []string{"仕途"}})

	got := c.Retrieve(RetrieveOpts{
		CurrentAge: 24,
		Category:   CatCareer,
		Tags:       []string{"仕途"},
		Limit:      5,
		MaxChars:   200,
	})
	if len(got) < 2 {
		t.Fatalf("expected >=2 entries, got %d", len(got))
	}
	// 第一个应为 Fixed 出生
	if !got[0].Fixed {
		t.Errorf("first should be fixed, got %+v", got[0])
	}
	// 后续按分数排序,「任县丞」得分应高于「入蒙学」
	found := false
	for _, e := range got {
		if e.Summary == "任县丞" {
			found = true
		}
	}
	if !found {
		t.Error("expected 任县丞 to be retrieved")
	}
}

func TestChronicleRetrieveLimit(t *testing.T) {
	c := &Chronicle{}
	for i := 0; i < 20; i++ {
		c.Append(ChronicleEntry{Age: i, Category: CatOther, Summary: "e", Tags: []string{"a"}})
	}
	got := c.Retrieve(RetrieveOpts{CurrentAge: 20, Tags: []string{"a"}, Limit: 3, MaxChars: 1000})
	if len(got) != 3 {
		t.Errorf("limit=3 got %d", len(got))
	}
}

func TestChronicleRetrieveMaxChars(t *testing.T) {
	c := &Chronicle{}
	c.Append(ChronicleEntry{Age: 1, Summary: "aaaaaaaaaa"}) // 10 chars
	c.Append(ChronicleEntry{Age: 2, Summary: "bbbbbbbbbb"})
	got := c.Retrieve(RetrieveOpts{CurrentAge: 3, Limit: 10, MaxChars: 15})
	if len(got) != 1 {
		t.Errorf("maxchars enforced: got %d", len(got))
	}
}
