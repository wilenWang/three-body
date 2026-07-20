package providers

// Deepseek OpenAI 兼容 API
type Deepseek struct {
	*OpenAI
}

func NewDeepseek(apiKey, model, baseURL string) *Deepseek {
	if model == "" {
		model = "deepseek-chat"
	}
	if baseURL == "" {
		baseURL = "https://api.deepseek.com"
	}
	return &Deepseek{OpenAI: NewOpenAI(apiKey, model, baseURL)}
}

func (d *Deepseek) Name() string { return "deepseek" }
