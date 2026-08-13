package config

import (
	"os"
	"testing"

	"github.com/wilenWang/three-body/internal/save"
)

func setupTempHome(t *testing.T) {
	t.Helper()
	t.Setenv("THREE_BODY_HOME", t.TempDir())
}

func TestDefaultLoadSave(t *testing.T) {
	setupTempHome(t)
	c, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if c.Provider != "fake" {
		t.Errorf("provider default: %s", c.Provider)
	}
	c.Provider = "anthropic"
	c.Anthropic.APIKey = "sk-test"
	if err := Save(c); err != nil {
		t.Fatalf("save: %v", err)
	}
	c2, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c2.Provider != "anthropic" || c2.Anthropic.APIKey != "sk-test" {
		t.Errorf("roundtrip: %+v", c2)
	}
}

func TestProviderConfOf(t *testing.T) {
	c := Default()
	c.Provider = "anthropic"
	pc, err := c.ProviderConfOf()
	if err != nil || pc.Model == "" {
		t.Errorf("anthropic: %+v %v", pc, err)
	}
	c.Provider = "openai"
	if _, err := c.ProviderConfOf(); err != nil {
		t.Error(err)
	}
	c.Provider = "deepseek"
	if _, err := c.ProviderConfOf(); err != nil {
		t.Error(err)
	}
	c.Provider = "fake"
	if _, err := c.ProviderConfOf(); err != nil {
		t.Error(err)
	}
	c.Provider = "unknown"
	if _, err := c.ProviderConfOf(); err == nil {
		t.Error("expected error")
	}
}

// TestSaveFilePerm config.yaml 含 API Key,必须以 0600 落盘
func TestSaveFilePerm(t *testing.T) {
	setupTempHome(t)
	c := Default()
	c.Anthropic.APIKey = "sk-test"
	if err := Save(c); err != nil {
		t.Fatal(err)
	}
	p, err := save.ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("config perm = %o, want 600", got)
	}
}

func TestBuildProvider(t *testing.T) {
	c := Default()
	c.Provider = "anthropic"
	c.Anthropic.APIKey = "x"
	p, err := BuildProvider(c)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name() != "anthropic" {
		t.Errorf("name: %s", p.Name())
	}
	c.Provider = "openai"
	c.OpenAI.APIKey = "x"
	if p, _ := BuildProvider(c); p.Name() != "openai" {
		t.Error("openai")
	}
	c.Provider = "deepseek"
	c.Deepseek.APIKey = "x"
	if p, _ := BuildProvider(c); p.Name() != "deepseek" {
		t.Error("deepseek")
	}
	c.Provider = "fake"
	if p, _ := BuildProvider(c); p.Name() != "fake" {
		t.Error("fake")
	}
	if _, err := BuildProvider(nil); err != nil {
		t.Errorf("nil config: %v", err)
	}
}
