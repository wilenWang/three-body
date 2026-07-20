package dynasty

import (
	"math/rand"
	"testing"
	"time"

	"github.com/wilenWang/three-body/internal/bazi"
	"github.com/wilenWang/three-body/internal/domain"
)

func TestWeightsFor(t *testing.T) {
	b, _ := bazi.Derive(time.Date(1990, 5, 20, 14, 30, 0, 0, time.Local))
	m := WeightsFor(b)
	if len(m) != 6 {
		t.Errorf("want 6 dynasties, got %d", len(m))
	}
	for d, w := range m {
		if w <= 0 {
			t.Errorf("%s weight <= 0: %d", d, w)
		}
	}
}

func TestPickRandomDeterministicWithSeed(t *testing.T) {
	b, _ := bazi.Derive(time.Date(1990, 5, 20, 14, 30, 0, 0, time.Local))
	r1 := rand.New(rand.NewSource(42))
	r2 := rand.New(rand.NewSource(42))
	d1 := PickRandom(b, r1)
	d2 := PickRandom(b, r2)
	if d1 != d2 {
		t.Errorf("not deterministic: %v vs %v", d1, d2)
	}
}

func TestInfoOfCoversAll(t *testing.T) {
	for _, d := range domain.AllDynasties() {
		info := InfoOf(d)
		if info.Name == "" {
			t.Errorf("no info for %s", d)
		}
	}
	// unknown
	if InfoOf(domain.Dynasty(-1)).Name == "" {
		t.Error("unknown dynasty name empty")
	}
}
