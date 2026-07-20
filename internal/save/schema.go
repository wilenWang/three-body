package save

import (
	"time"

	"github.com/wilenWang/three-body/internal/domain"
)

// CurrentVersion 存档版本
const CurrentVersion = 1

// Snapshot 存档主结构(spec §7.2)
type Snapshot struct {
	Version   int         `json:"version"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
	Life      domain.Life `json:"life"`
	Meta      Meta        `json:"meta"`
}

// Meta 元信息
type Meta struct {
	BirthdayInput   string `json:"birthday_input"`
	DynastyChosen   string `json:"dynasty_chosen"`
	DynastyRandom   bool   `json:"dynasty_random"`
	LLMCalls        int    `json:"llm_calls"`
	PlaytimeSeconds int    `json:"playtime_seconds"`
}
