package tui

import (
	"strings"
	"testing"

	"github.com/wilenWang/three-body/internal/config"
)

// TestAPIKeyInputMasked 编辑 API Key 时明文不得回显(防终端滚动历史/录屏泄露)
func TestAPIKeyInputMasked(t *testing.T) {
	s := &SharedState{Config: config.Default()}
	s.Config.Provider = "anthropic"
	c := NewConfigScreen(s)
	c.cursor = 1
	c.action() // 进入 apikey 编辑
	c.buf = "sk-supersecret"
	out := c.View()
	if strings.Contains(out, "sk-supersecret") {
		t.Errorf("API Key 不应明文回显: %q", out)
	}
	if !strings.Contains(out, "••") {
		t.Errorf("应显示掩码: %q", out)
	}
}

// TestNonSecretFieldNotMasked 非敏感字段(如 model)保持明文编辑
func TestNonSecretFieldNotMasked(t *testing.T) {
	s := &SharedState{Config: config.Default()}
	c := NewConfigScreen(s)
	c.cursor = 2
	c.action() // 进入 model 编辑
	c.buf = "claude-sonnet-5"
	out := c.View()
	if !strings.Contains(out, "claude-sonnet-5") {
		t.Errorf("model 字段应明文显示: %q", out)
	}
}
