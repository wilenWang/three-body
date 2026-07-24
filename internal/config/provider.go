package config

import (
	"github.com/wilenWang/three-body/internal/llm"
	"github.com/wilenWang/three-body/internal/llm/providers"
)

// buildProviderImpl 根据 config 构造 Provider
func buildProviderImpl(c *Config) (llm.Provider, error) {
	if c == nil {
		return providers.NewFake(), nil
	}
	pc, err := c.ProviderConfOf()
	if err != nil {
		return nil, err
	}
	switch c.Provider {
	case "anthropic":
		return providers.NewAnthropic(pc.APIKey, pc.Model, pc.BaseURL), nil
	case "openai":
		return providers.NewOpenAI(pc.APIKey, pc.Model, pc.BaseURL, pc.Temperature), nil
	case "deepseek":
		return providers.NewDeepseek(pc.APIKey, pc.Model, pc.BaseURL, pc.Temperature), nil
	default:
		return providers.NewFake(), nil
	}
}
