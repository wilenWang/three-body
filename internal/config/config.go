package config

import (
	"errors"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/wilenWang/three-body/internal/llm"
	"github.com/wilenWang/three-body/internal/save"
)

// Config 配置文件结构(spec §7.4)
type Config struct {
	Version     int          `yaml:"version"`
	Provider    string       `yaml:"provider"`
	Anthropic   ProviderConf `yaml:"anthropic"`
	OpenAI      ProviderConf `yaml:"openai"`
	Deepseek    ProviderConf `yaml:"deepseek"`
	Preferences Preferences  `yaml:"preferences"`
}

// ProviderConf 单个 provider 的配置
type ProviderConf struct {
	APIKey      string   `yaml:"api_key"`
	Model       string   `yaml:"model"`
	BaseURL     string   `yaml:"base_url"`
	Temperature *float64 `yaml:"temperature,omitempty"`
}

// Preferences 用户偏好
type Preferences struct {
	Language        string `yaml:"language"`
	TypewriterSpeed int    `yaml:"typewriter_speed"`
	AutoSave        bool   `yaml:"auto_save"`
	ShowBaZiTooltip bool   `yaml:"show_bazi_tooltip"`
	SeasonPerTurn   int    `yaml:"season_per_turn"`
}

// Default 返回默认配置
func Default() *Config {
	return &Config{
		Version:  1,
		Provider: "fake",
		Anthropic: ProviderConf{
			Model: "claude-sonnet-5",
		},
		OpenAI: ProviderConf{
			Model: "gpt-4o-mini",
		},
		Deepseek: ProviderConf{
			Model:   "deepseek-chat",
			BaseURL: "https://api.deepseek.com",
		},
		Preferences: Preferences{
			Language:        "zh-CN",
			TypewriterSpeed: 40,
			AutoSave:        true,
			ShowBaZiTooltip: true,
			SeasonPerTurn:   1,
		},
	}
}

// Load 读取配置文件;不存在则返回默认(不写盘)
func Load() (*Config, error) {
	p, err := save.ConfigPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return Default(), nil
		}
		return nil, err
	}
	c := Default()
	if err := yaml.Unmarshal(data, c); err != nil {
		return nil, err
	}
	return c, nil
}

// Save 写配置
func Save(c *Config) error {
	p, err := save.ConfigPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	return atomicWrite(p, data)
}

func atomicWrite(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ProviderConfOf 按当前 provider 取对应字段
func (c *Config) ProviderConfOf() (ProviderConf, error) {
	switch c.Provider {
	case "anthropic":
		return c.Anthropic, nil
	case "openai":
		return c.OpenAI, nil
	case "deepseek":
		return c.Deepseek, nil
	case "fake", "":
		return ProviderConf{}, nil
	}
	return ProviderConf{}, errors.New("unknown provider: " + c.Provider)
}

// BuildProvider 根据 config 构造 Provider(声明在此避免 cycle;实现在 provider.go)
func BuildProvider(c *Config) (llm.Provider, error) {
	return buildProviderImpl(c)
}
