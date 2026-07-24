package providers

// Deepseek OpenAI 兼容 API
type Deepseek struct {
	*OpenAI
}

func NewDeepseek(apiKey, model, baseURL string, temperature *float64) *Deepseek {
	if model == "" {
		model = "deepseek-chat"
	}
	if baseURL == "" {
		baseURL = "https://api.deepseek.com"
	}
	return &Deepseek{OpenAI: NewOpenAI(apiKey, model, baseURL, temperature)}
}

func (d *Deepseek) Name() string { return "deepseek" }
