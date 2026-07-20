package save

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/wilenWang/three-body/internal/domain"
)

func TestMigrateFromOlderVersion(t *testing.T) {
	setupTempHome(t)
	dir, _ := SavesDir()
	_ = EnsureDir(dir)
	// 手写一个 v0(其实就是 v1 缺 version 字段)
	snap := Snapshot{
		Version: 0,
		Life:    *domain.NewLife(domain.Player{Name: "旧"}, 1),
	}
	data, _ := json.Marshal(snap)
	if err := os.WriteFile(filepath.Join(dir, "old.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load("old")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Version != CurrentVersion {
		t.Errorf("version not migrated: %d", loaded.Version)
	}
}

func TestListEmptyDir(t *testing.T) {
	setupTempHome(t)
	// SavesDir 目录不存在
	items, err := List()
	if err != nil {
		t.Fatalf("list on missing dir: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("expected empty, got %d", len(items))
	}
}

func TestListSkipsCorruptAndTmp(t *testing.T) {
	setupTempHome(t)
	dir, _ := SavesDir()
	_ = EnsureDir(dir)
	_ = os.WriteFile(filepath.Join(dir, "save_001.corrupt.json"), []byte("{}"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "save_001.json.tmp"), []byte("{}"), 0o644)
	items, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Errorf("expected 0, got %d: %+v", len(items), items)
	}
}
