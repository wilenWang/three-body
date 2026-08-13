package tui

import (
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilenWang/three-body/internal/bazi"
	"github.com/wilenWang/three-body/internal/config"
	"github.com/wilenWang/three-body/internal/domain"
	"github.com/wilenWang/three-body/internal/llm"
	"github.com/wilenWang/three-body/internal/llm/providers"
	"github.com/wilenWang/three-body/internal/narrative"
	"github.com/wilenWang/three-body/internal/save"
)

type Screen int

const (
	ScreenWelcome Screen = iota
	ScreenConfig
	ScreenBirthday
	ScreenBaZi
	ScreenDynasty
	ScreenReveal
	ScreenGame
	ScreenChronicle
	ScreenDeath
	ScreenSaves
	ScreenSettings
)

// SharedState 各屏幕共享的可变状态
type SharedState struct {
	Keys      KeyMap
	Width     int
	Height    int
	Config    *config.Config
	Provider  llm.Provider
	Engine    *narrative.Engine
	Life      *domain.Life
	Slot      string // 当前存档 slot(空 = 未落盘)
	StartTime time.Time
	// LLMCalls 用原子计数:请求 goroutine 累加,存档 goroutine/主循环读取,避免数据竞争
	LLMCalls atomic.Int64
	// 玩家输入的原始信息
	BirthdayInput string
	Meta          save.Meta
}

// SwitchScreenMsg 请求切屏
type SwitchScreenMsg struct{ Target Screen }

// ErrorMsg 顶部弹出错误提示
type ErrorMsg struct{ Err error }

// InfoMsg 顶部信息提示
type InfoMsg struct{ Text string }

// Root 顶层 model
type Root struct {
	shared  *SharedState
	active  Screen
	screens map[Screen]tea.Model
	flash   string
}

// NewRoot 构造
func NewRoot() *Root {
	sh := &SharedState{
		Keys:      DefaultKeys(),
		StartTime: time.Now(),
	}
	r := &Root{shared: sh, active: ScreenWelcome, screens: map[Screen]tea.Model{}}
	r.screens[ScreenWelcome] = NewWelcome(sh)
	r.screens[ScreenConfig] = NewConfigScreen(sh)
	r.screens[ScreenBirthday] = NewBirthday(sh)
	r.screens[ScreenBaZi] = NewBaZiScreen(sh)
	r.screens[ScreenDynasty] = NewDynastyScreen(sh)
	r.screens[ScreenReveal] = NewReveal(sh)
	r.screens[ScreenGame] = NewGame(sh)
	r.screens[ScreenChronicle] = NewChronicle(sh)
	r.screens[ScreenDeath] = NewDeath(sh)
	r.screens[ScreenSaves] = NewSaves(sh)
	r.screens[ScreenSettings] = NewSettings(sh)
	return r
}

func (r *Root) Init() tea.Cmd {
	init := r.screens[r.active].Init()
	// 加载配置;损坏时提示用户并落回默认配置,而不是静默降级
	cfg, err := config.Load()
	if err != nil {
		r.shared.Config = config.Default()
		r.flash = "❌ 配置文件读取失败,已使用默认配置:" + err.Error()
		return tea.Batch(init, clearFlashCmd())
	}
	r.shared.Config = cfg
	if p, err := buildProvider(cfg); err == nil {
		r.shared.Provider = p
	} else {
		r.flash = "❌ " + err.Error() + "(已使用 fake provider)"
		return tea.Batch(init, clearFlashCmd())
	}
	return init
}

// buildProvider 根据 config 构造 Provider;失败 → fake
func buildProvider(cfg *config.Config) (llm.Provider, error) {
	if cfg == nil {
		return providers.NewFake(), nil
	}
	return config.BuildProvider(cfg)
}

func (r *Root) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		r.shared.Width = m.Width
		r.shared.Height = m.Height
	case tea.KeyMsg:
		if m.String() == "ctrl+c" {
			return r, tea.Quit
		}
	case SwitchScreenMsg:
		r.active = m.Target
		return r, r.screens[r.active].Init()
	case ErrorMsg:
		if m.Err != nil {
			r.flash = "❌ " + m.Err.Error()
		}
		return r, tea.Batch(clearFlashCmd())
	case InfoMsg:
		r.flash = "ℹ  " + m.Text
		return r, tea.Batch(clearFlashCmd())
	case clearFlashMsg:
		r.flash = ""
	}
	m, cmd := r.screens[r.active].Update(msg)
	r.screens[r.active] = m
	return r, cmd
}

func (r *Root) View() string {
	body := r.screens[r.active].View()
	if r.flash != "" {
		return Warn.Render(r.flash) + "\n" + body
	}
	return body
}

// SwitchTo helper
func SwitchTo(s Screen) tea.Cmd {
	return func() tea.Msg { return SwitchScreenMsg{Target: s} }
}

// EnsureLifeInit 若 Life 未初始化,则用玩家八字建一份
func (s *SharedState) EnsureLifeInit(p domain.Player) {
	if s.Life == nil {
		s.Life = domain.NewLife(p, time.Now().UnixNano())
	}
	if s.Engine == nil {
		provider := s.Provider
		if provider == nil {
			provider = providers.NewFake()
		}
		s.Engine = narrative.NewEngine(provider, s.Life.RNGSeed)
	}
}

// EnsureFake 若没有真 provider,使用 fake
func (s *SharedState) EnsureFake() {
	if s.Provider == nil {
		s.Provider = providers.NewFake()
	}
}

// ClonePlayerFromBazi 由 bazi + 属性 + 其他信息构造 Player
func BuildPlayer(b bazi.BaZi, a bazi.Attributes, name string, gender domain.Gender, d domain.Dynasty) domain.Player {
	class := domain.DetermineSocialClass(b, a)
	return domain.Player{
		BaZi: b, Attributes: a, Dynasty: d, SocialClass: class,
		Name: name, Gender: gender, Alive: true,
	}
}

type clearFlashMsg struct{}

func clearFlashCmd() tea.Cmd {
	return tea.Tick(3*time.Second, func(time.Time) tea.Msg { return clearFlashMsg{} })
}
