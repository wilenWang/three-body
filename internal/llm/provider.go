package llm

import "context"

// Choice 选项
type Choice struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Hint  string `json:"hint,omitempty"`
}

// Event LLM 生成的一个事件
type Event struct {
	EventID  string   `json:"event_id"`
	Category string   `json:"category"`
	Text     string   `json:"text"`
	Choices  []Choice `json:"choices"`
	Tags     []string `json:"tags,omitempty"`
}

// Outcome 玩家选择后的后果
type Outcome struct {
	Narrative      string         `json:"narrative"`
	AttributeDelta map[string]int `json:"attribute_delta,omitempty"`
	FlagsSet       map[string]any `json:"flags_set,omitempty"`
	ChronicleEntry ChronicleData  `json:"chronicle_entry"`
	Special        string         `json:"special,omitempty"` // death / marriage / great_fortune
}

// ChronicleData Outcome 里嵌套的 chronicle 条目
type ChronicleData struct {
	Category string   `json:"category"`
	Summary  string   `json:"summary"`
	Tags     []string `json:"tags,omitempty"`
}

// EventReq 生成事件请求
type EventReq struct {
	SystemPrompt   string
	CharacterCard  string
	CurrentContext string
	Age            int
	Season         string
}

// OutcomeReq 生成后果请求
type OutcomeReq struct {
	SystemPrompt   string
	CharacterCard  string
	CurrentContext string
	Event          Event
	ChoiceID       string
	ChoiceLabel    string
}

// Provider LLM 服务接口
type Provider interface {
	Name() string
	GenerateEvent(ctx context.Context, req EventReq) (Event, error)
	GenerateOutcome(ctx context.Context, req OutcomeReq) (Outcome, error)
	// GeneratePrologue 复活开场白 100 字
	GeneratePrologue(ctx context.Context, characterCard string) (string, error)
	// PolishBiography Chronicle 摘要 → 古文润色
	PolishBiography(ctx context.Context, raw string) (string, error)
	// Ping 极短 prompt 验证连接
	Ping(ctx context.Context) error
}
