package export

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/wilenWang/three-body/internal/bazi"
	"github.com/wilenWang/three-body/internal/domain"
)

func mkLife(t *testing.T) *domain.Life {
	t.Helper()
	b, a := bazi.Derive(time.Date(1990, 5, 20, 14, 30, 0, 0, time.Local))
	p := domain.Player{
		BaZi: b, Attributes: a,
		Name: "李某", Gender: domain.GenderMale,
		Dynasty: domain.DynastySong, SocialClass: domain.ClassScholar, Alive: false,
	}
	l := domain.NewLife(p, 42)
	l.Turn.Age = 60
	l.Chronicle.Append(domain.ChronicleEntry{Age: 1, Season: domain.SeasonSpring, Summary: "生于寒门", FullText: "生于宋真宗天禧四年春。"})
	l.Chronicle.Append(domain.ChronicleEntry{Age: 18, Season: domain.SeasonAutumn, Summary: "举孝廉", FullText: "十八岁举孝廉。", Choice: "赴京应试"})
	l.Chronicle.Append(domain.ChronicleEntry{Age: 40, Season: domain.SeasonSummer, Summary: "任京兆尹"})
	l.Chronicle.Append(domain.ChronicleEntry{Age: 60, Season: domain.SeasonWinter, Summary: "寿终正寝"})
	return l
}

func TestAssembleMarkdown(t *testing.T) {
	l := mkLife(t)
	md := Assemble(l)
	if !strings.Contains(md, "李某 传") {
		t.Error("missing title")
	}
	if !strings.Contains(md, "少年") || !strings.Contains(md, "及冠") ||
		!strings.Contains(md, "壮年") || !strings.Contains(md, "晚年") {
		t.Error("missing volume")
	}
	if !strings.Contains(md, "举孝廉") {
		t.Error("missing entry")
	}
	if !strings.Contains(md, "附录") {
		t.Error("missing appendix")
	}
}

func TestBiographyWrite(t *testing.T) {
	t.Setenv("THREE_BODY_HOME", t.TempDir())
	l := mkLife(t)
	path, err := Biography(l, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Error("file missing")
	}
	// 重名递增
	path2, _ := Biography(l, false, nil)
	if path == path2 {
		t.Error("expected different filename")
	}
}

func TestSanitize(t *testing.T) {
	if sanitize("") != "无名" {
		t.Error("empty")
	}
	if sanitize("a/b") != "a_b" {
		t.Error("slash")
	}
}
