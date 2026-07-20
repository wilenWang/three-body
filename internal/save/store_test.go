package save

import (
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/wilenWang/three-body/internal/domain"
)

func setupTempHome(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("THREE_BODY_HOME", dir)
}

func makeSnap() *Snapshot {
	p := domain.Player{Name: "李承霖", Dynasty: domain.DynastySong, Alive: true}
	l := domain.NewLife(p, 42)
	l.Player.Attributes.Constitution = 55
	l.Chronicle.Append(domain.ChronicleEntry{Age: 1, Summary: "生于寒门", Fixed: true})
	return &Snapshot{
		Life: *l,
		Meta: Meta{BirthdayInput: "1990-05-20 14:30", DynastyChosen: "宋"},
	}
}

func TestSaveLoadRoundtrip(t *testing.T) {
	setupTempHome(t)
	s := makeSnap()
	path, err := Save("save_001", s)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file: %v", err)
	}

	loaded, err := Load("save_001")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Life.Player.Name != s.Life.Player.Name {
		t.Errorf("name mismatch")
	}
	if !reflect.DeepEqual(loaded.Life.Chronicle.Entries, s.Life.Chronicle.Entries) {
		t.Errorf("chronicle mismatch")
	}
}

func TestSaveAutoSlot(t *testing.T) {
	setupTempHome(t)
	for i := 1; i <= 3; i++ {
		s := makeSnap()
		if _, err := Save("", s); err != nil {
			t.Fatalf("save %d: %v", i, err)
		}
	}
	items, err := List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 3 {
		t.Errorf("expect 3, got %d", len(items))
	}
}

func TestList(t *testing.T) {
	setupTempHome(t)
	s := makeSnap()
	if _, err := Save("save_001", s); err != nil {
		t.Fatalf("save: %v", err)
	}
	time.Sleep(10 * time.Millisecond)
	s2 := makeSnap()
	if _, err := Save("save_002", s2); err != nil {
		t.Fatalf("save2: %v", err)
	}
	items, err := List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d", len(items))
	}
	// 最新在前
	if items[0].Slot != "save_002" {
		t.Errorf("order: %+v", items)
	}
}

func TestDelete(t *testing.T) {
	setupTempHome(t)
	s := makeSnap()
	if _, err := Save("save_001", s); err != nil {
		t.Fatal(err)
	}
	if err := Delete("save_001"); err != nil {
		t.Fatal(err)
	}
	items, _ := List()
	if len(items) != 0 {
		t.Error("delete failed")
	}
}

func TestLoadCorrupt(t *testing.T) {
	setupTempHome(t)
	dir, _ := SavesDir()
	_ = EnsureDir(dir)
	if err := os.WriteFile(dir+"/save_bad.json", []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load("save_bad")
	if err == nil {
		t.Error("expected error")
	}
	// 原文件应被搬走
	if _, err := os.Stat(dir + "/save_bad.json"); !os.IsNotExist(err) {
		t.Error("corrupt file should be renamed")
	}
	if _, err := os.Stat(dir + "/save_bad.corrupt.json"); err != nil {
		t.Error("corrupt copy missing")
	}
}

func TestLoadNewerVersion(t *testing.T) {
	setupTempHome(t)
	s := makeSnap()
	s.Version = 999
	if _, err := Save("save_001", s); err != nil {
		t.Fatal(err)
	}
	// 已经写入 v1 因 Save 会重置... 不,Save 只在 Version == 0 时写默认;这里 999 应保留
	_, err := Load("save_001")
	if err == nil {
		t.Error("expected version error")
	}
}

func TestPaths(t *testing.T) {
	setupTempHome(t)
	for _, fn := range []func() (string, error){SavesDir, ExportsDir, LogsDir, ConfigPath, BaseDir} {
		p, err := fn()
		if err != nil {
			t.Errorf("fn err: %v", err)
		}
		if p == "" {
			t.Error("empty path")
		}
	}
}
