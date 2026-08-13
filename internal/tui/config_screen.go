package tui

import (
	"context"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wilenWang/three-body/internal/config"
)

type ConfigScreen struct {
	shared    *SharedState
	cursor    int
	providers []string
	pickIdx   int
	fieldKey  string // "" | "apikey" | "model" | "baseurl" | "temperature"
	buf       string
	msg       string
}

func NewConfigScreen(s *SharedState) *ConfigScreen {
	return &ConfigScreen{
		shared:    s,
		providers: []string{"anthropic", "openai", "deepseek", "fake"},
	}
}

func (c *ConfigScreen) Init() tea.Cmd {
	if c.shared.Config == nil {
		c.shared.Config = config.Default()
	}
	// 找到当前 provider 的 index
	for i, p := range c.providers {
		if p == c.shared.Config.Provider {
			c.pickIdx = i
			break
		}
	}
	return nil
}

func (c *ConfigScreen) currentConf() *config.ProviderConf {
	switch c.providers[c.pickIdx] {
	case "anthropic":
		return &c.shared.Config.Anthropic
	case "openai":
		return &c.shared.Config.OpenAI
	case "deepseek":
		return &c.shared.Config.Deepseek
	}
	return nil
}

func (c *ConfigScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if t, ok := msg.(configTestMsg); ok {
		c.handleTest(t)
		return c, nil
	}
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return c, nil
	}
	// 输入模式
	if c.fieldKey != "" {
		switch k.Type {
		case tea.KeyEsc:
			c.fieldKey = ""
			c.buf = ""
		case tea.KeyEnter:
			pc := c.currentConf()
			if pc != nil {
				switch c.fieldKey {
				case "apikey":
					pc.APIKey = c.buf
				case "model":
					pc.Model = c.buf
				case "baseurl":
					pc.BaseURL = c.buf
				case "temperature":
					if c.buf == "" {
						pc.Temperature = nil
					} else if v, err := strconv.ParseFloat(c.buf, 64); err == nil {
						pc.Temperature = &v
					}
				}
			}
			c.fieldKey = ""
			c.buf = ""
		case tea.KeyBackspace:
			if len(c.buf) > 0 {
				rs := []rune(c.buf)
				c.buf = string(rs[:len(rs)-1])
			}
		case tea.KeyRunes:
			c.buf += string(k.Runes)
		case tea.KeySpace:
			c.buf += " "
		}
		return c, nil
	}
	switch k.String() {
	case "up", "k":
		if c.cursor > 0 {
			c.cursor--
		}
	case "down", "j":
		if c.cursor < 6 {
			c.cursor++
		}
	case "left", "h":
		if c.cursor == 0 && c.pickIdx > 0 {
			c.pickIdx--
			c.shared.Config.Provider = c.providers[c.pickIdx]
		}
	case "right", "l":
		if c.cursor == 0 && c.pickIdx < len(c.providers)-1 {
			c.pickIdx++
			c.shared.Config.Provider = c.providers[c.pickIdx]
		}
	case "enter":
		return c, c.action()
	case "esc":
		return c, SwitchTo(ScreenWelcome)
	case "s":
		return c, c.saveConfig()
	case "t":
		return c, c.testConn()
	}
	return c, nil
}

func (c *ConfigScreen) action() tea.Cmd {
	switch c.cursor {
	case 0:
		// provider 切换用左右
	case 1:
		c.fieldKey = "apikey"
		if pc := c.currentConf(); pc != nil {
			c.buf = pc.APIKey
		}
	case 2:
		c.fieldKey = "model"
		if pc := c.currentConf(); pc != nil {
			c.buf = pc.Model
		}
	case 3:
		c.fieldKey = "baseurl"
		if pc := c.currentConf(); pc != nil {
			c.buf = pc.BaseURL
		}
	case 4:
		c.fieldKey = "temperature"
		if pc := c.currentConf(); pc != nil && pc.Temperature != nil {
			c.buf = strconv.FormatFloat(*pc.Temperature, 'f', -1, 64)
		} else {
			c.buf = ""
		}
	case 5:
		return c.testConn()
	case 6:
		return c.saveConfig()
	}
	return nil
}

func (c *ConfigScreen) saveConfig() tea.Cmd {
	if err := config.Save(c.shared.Config); err != nil {
		c.msg = "保存失败: " + err.Error()
		return nil
	}
	// 重建 provider
	if p, err := config.BuildProvider(c.shared.Config); err == nil {
		c.shared.Provider = p
	}
	c.msg = "已保存"
	return nil
}

func (c *ConfigScreen) testConn() tea.Cmd {
	c.msg = "测试中..."
	return func() tea.Msg {
		if p, err := config.BuildProvider(c.shared.Config); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if err := p.Ping(ctx); err != nil {
				return configTestMsg{ok: false, err: err.Error()}
			}
			return configTestMsg{ok: true}
		} else {
			return configTestMsg{ok: false, err: err.Error()}
		}
	}
}

type configTestMsg struct {
	ok  bool
	err string
}

func (c *ConfigScreen) View() string {
	var sb strings.Builder
	sb.WriteString(Title.Render("配置 LLM Provider") + "\n\n")
	if c.shared.Config == nil {
		return "配置未初始化"
	}
	pc := c.currentConf()

	rows := []string{
		"Provider: < " + Sub.Render(c.providers[c.pickIdx]) + " >",
	}
	if pc != nil {
		key := pc.APIKey
		if key != "" && len(key) > 8 {
			key = key[:4] + "..." + key[len(key)-4:]
		} else if key == "" {
			key = "(未设置)"
		}
		temp := "(默认)"
		if pc.Temperature != nil {
			temp = strconv.FormatFloat(*pc.Temperature, 'f', -1, 64)
		}
		rows = append(rows,
			"API Key : "+key,
			"Model   : "+or(pc.Model, "(默认)"),
			"BaseURL : "+or(pc.BaseURL, "(默认)"),
			"Temperature : "+temp,
		)
	} else {
		rows = append(rows, "API Key : (fake 不需要)", "Model   : —", "BaseURL : —")
	}
	rows = append(rows, "[ 测试连接 ]", "[ 保存 ]")
	for i, row := range rows {
		if i == c.cursor {
			sb.WriteString(Select.Render(" ▶ " + row))
		} else {
			sb.WriteString("   " + row)
		}
		sb.WriteString("\n")
	}
	sb.WriteString("\n")
	if c.fieldKey != "" {
		display := c.buf
		if c.fieldKey == "apikey" {
			// API Key 明文不回显,避免终端滚动历史/录屏泄露
			display = strings.Repeat("•", len([]rune(c.buf)))
		}
		sb.WriteString(Sub.Render("输入 " + c.fieldKey + ": ") + display + "▍\n")
	}
	if c.msg != "" {
		sb.WriteString(Muted.Render(c.msg) + "\n")
	}
	sb.WriteString("\n" + Muted.Render("↑↓ 选择   ← → 切 provider   Enter 编辑/执行   s 保存   t 测试   Esc 返回"))
	return sb.String()
}

func or(a, b string) string {
	if a == "" {
		return b
	}
	return a
}

// 处理测试结果
func (c *ConfigScreen) handleTest(m configTestMsg) {
	if m.ok {
		c.msg = "✓ 连接成功"
	} else {
		c.msg = "✗ " + m.err
	}
}
