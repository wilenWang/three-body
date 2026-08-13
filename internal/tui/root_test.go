package tui

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRootInitCorruptConfigFlashes 配置损坏时应有错误提示并落回默认配置,而非静默降级
func TestRootInitCorruptConfigFlashes(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("THREE_BODY_HOME", dir)
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(":\n  bad: [yaml"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := NewRoot()
	if cmd := r.Init(); cmd == nil {
		// Welcome.Init 返回 nil 时,Batch(nil, clearFlashCmd) 也应非 nil(闪提示需要计时器)
		t.Error("Init 应返回清除提示的 Cmd")
	}
	if r.flash == "" {
		t.Error("配置损坏时应有错误提示")
	}
	if r.shared.Config == nil {
		t.Error("配置损坏时应落回默认配置")
	}
	if r.shared.Provider != nil {
		t.Error("配置损坏时不应构造出 provider")
	}
}

// TestRootInitUnknownProviderFlashes 未知 provider 时提示并保持 fake 兜底
func TestRootInitUnknownProviderFlashes(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("THREE_BODY_HOME", dir)
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("provider: unknown-provider\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := NewRoot()
	r.Init()
	if r.flash == "" {
		t.Error("未知 provider 时应有错误提示")
	}
	if r.shared.Provider != nil {
		t.Error("未知 provider 时 provider 应保持 nil(fake 兜底)")
	}
}
