# 三体人生 · BaZi Dynasty Life Sim

一款 TUI 单机游戏。输入公历生日,推算八字,决定六项属性、性格标签与社会阶层,再选择一个大一统朝代(秦 / 汉 / 唐 / 宋 / 明 / 清)投胎。剧情由 LLM 实时生成,一命一世,一命一游。

## 特性

- **八字推算**:调用 `6tail/lunar-go`,支持节气、闰月、夜子时等临界日
- **命理映射**:五行 → 6 项属性;格局(正官/伤官/七杀/…)、日主强弱、命理标签
- **社会阶层**:由八字自动判定(农民 / 士 / 商 / 工 / 军 / 贵族 / 皇族)
- **朝代**:六大一统朝代,可手选或按八字加权随机
- **LLM 剧情**:回合制 · 每季度一事件;支持 Anthropic Claude / OpenAI / DeepSeek
- **兜底事件**:20 条内置事件,LLM 挂机也能继续
- **存档 · 大事记 · 传记导出**:Markdown 传记,可选 LLM 润色成古文

## 快速开始

```bash
# 编译
make build          # 输出 bin/three-body

# 启动
./bin/three-body

# 或者:直接看八字
make bazi-cli
./bin/bazi-cli "1990-05-20 14:30"
```

首次启动会引导你配置 LLM Provider(API Key)。若跳过,则使用内置 fake provider(足够体验完整流程,但事件是模板化的)。

## 配置 LLM

配置文件位置:`~/.three-body/config.yaml`

```yaml
version: 1
provider: anthropic       # anthropic | openai | deepseek | fake
anthropic:
  api_key: sk-ant-xxx
  model: claude-sonnet-5
  base_url: ""            # 空 = 使用官方地址
```

## 键位

| 按键 | 动作 |
|---|---|
| ↑↓ / j k | 上下选择 |
| ← → / h l | 左右切换 |
| Enter | 确认 |
| Esc | 返回 |
| Tab | 切换 tooltip |
| Space | 加速打字机 |
| A / B / C / D | 快速选择选项 |
| Ctrl+H | 大事记 |
| Ctrl+S | 手动存档 |
| Ctrl+Q | 退出到主菜单(自动保存) |

## 目录约定

```
~/.three-body/
├── config.yaml    # LLM 配置
├── saves/         # 存档(自动分配 save_001.json)
├── exports/       # 导出的 Markdown 传记
└── logs/          # 调试日志(默认关闭)
```

## 开发

- Go 1.24+
- `make test` 跑单元测试
- `make lint` 跑 golangci-lint
- 主要包:
  - `internal/bazi` — 八字推算
  - `internal/domain` — 领域模型(Player / Life / Chronicle)
  - `internal/dynasty` — 六朝数据 + 加权
  - `internal/llm` + `internal/llm/providers` — LLM 抽象与实现
  - `internal/narrative` — Prompt 组装 + 兜底事件
  - `internal/save` — 存档
  - `internal/export` — 传记导出
  - `internal/tui` — Bubble Tea UI

## 设计文档

- Spec:`docs/superpowers/specs/2026-07-20-bazi-dynasty-life-sim-design.md`
- 计划:`docs/superpowers/plans/2026-07-20-bazi-dynasty-life-sim-plan.md`

## License

MIT
