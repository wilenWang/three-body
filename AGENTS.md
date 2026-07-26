# AGENTS.md — 三体人生 · BaZi Dynasty Life Sim

本文件面向 AI 编码代理,描述项目的架构、构建方式与开发约定。项目内注释与文档一律使用中文。

## 项目概述

一款 **TUI 单机文字游戏(Go 编写)**。玩家输入公历生日,程序推算八字,由五行映射出 6 项属性(体质/智力/魅力/意志/气运/财帛)、命理标签与社会阶层(贱籍/农民/工匠/军户/商人/士/贵族/皇族),再选择大一统朝代(秦/汉/唐/宋/明/清)投胎。之后进入季度制回合循环,剧情事件与后果由 **LLM 实时生成**(支持 Anthropic Claude / OpenAI / DeepSeek;内置 `fake` provider 供离线体验,另有 20 条兜底事件)。一命一世,死亡即结束;支持存档/读档、大事记与 Markdown 传记导出(可选 LLM 润色成古文)。

- 模块路径:`github.com/wilenWang/three-body`
- Go 版本:**1.24+**(见 `go.mod`)
- 目标平台:macOS / Linux / Windows(TUI)

## 技术栈与依赖

- **TUI**:Bubble Tea(`charmbracelet/bubbletea`)+ Bubbles + Lipgloss
- **八字/历法**:`6tail/lunar-go`(封装在 `internal/bazi`)
- **配置**:`gopkg.in/yaml.v3`
- **LLM 调用**:标准库 `net/http` + JSON,无 SDK 依赖
- 无数据库;存档/导出均为本地 JSON / Markdown 文件

## 构建、测试与常用命令

```bash
make build       # 编译主程序 → bin/three-body
make run         # 编译并运行游戏
make bazi-cli    # 编译调试工具 → bin/bazi-cli(用法:./bin/bazi-cli "1990-05-20 14:30")
make test        # 全部测试:go test ./... -race -count=1
make test-cover  # 带覆盖率(coverage.txt)
make lint        # golangci-lint run(需本地安装)
make tidy        # go mod tidy
make clean       # 清理 bin/ dist/ coverage.txt
```

**CI**(`.github/workflows/ci.yml`):push/PR 到 `main` 时跑 `go test ./... -race -count=1` 与 golangci-lint(v1.62)。提交前请确保这两条本地通过。

**发布**:GoReleaser(`.goreleaser.yml`),`CGO_ENABLED=0`,交叉编译 linux/darwin/windows × amd64/arm64(跳过 windows/arm64),产物为 tar.gz/zip + `checksums.txt`。

## 代码结构(分层单体)

```
cmd/
  three-body/main.go   # 入口:仅 tea.NewProgram(tui.NewRoot(), WithAltScreen).Run()
  bazi-cli/main.go     # 命令行调试工具:打印某生日的八字与派生结果
internal/
  bazi/        # 八字推算:四柱、五行统计、日主强弱、格局、命理标签、属性映射(封装 lunar-go)
  domain/      # 领域模型:Player / Life / Chronicle / SocialClass / Dynasty / Turn / 属性应用
  dynasty/     # 六朝静态数据(Infos)与按八字加权随机(weight.go)
  llm/         # Provider 接口与 Event/Outcome 等传输类型
    providers/ #   anthropic / openai / deepseek / fake 实现,共用 httpjson.go(HTTP + JSON 提取)
  narrative/   # 剧情引擎:prompt 组装、调 LLM、失败兜底(fallbacks.go 内嵌 20 条事件)、写回 Chronicle
  save/        # 存档:Snapshot schema + 版本迁移、原子写、slot 分配;还集中管理所有本地路径(paths.go)
  export/      # 传记导出:Chronicle → Markdown,可选 LLM 润色
  config/      # ~/.three-body/config.yaml 读写与 Provider 构造
  tui/         # Bubble Tea UI:root.go 是顶层 model,一文件一屏幕;game.go 主屏为小说式滚动(段落累积见 novel.go)
docs/superpowers/      # 设计文档(specs/)与实现计划(plans/),功能改动大时应同步查阅/更新
```

### 运行时数据流

1. `tui/root.go` 的 `Root` 持有 `SharedState`(Config、Provider、Engine、Life 等),屏幕间通过 `SwitchScreenMsg` 切换。
2. 生日 → `bazi.Derive` → 属性 + `domain.DetermineSocialClass` → 选朝代 → `domain.NewLife` 初始化人生。
3. 每回合:`narrative.Engine.RequestEvent` → 玩家选择 → `RequestOutcome` → `Engine.Apply` 更新属性、Flags 并追加 `Chronicle` 条目(含事件原文 `EventText`;`special: death` 置 `Alive=false`)。主屏 game.go 把每回合文字累积为小说式滚动历史,读档/切回时经 `rebuildHistory` 从 Chronicle 重建。
4. 存档走 `save.Save/Load`(JSON,原子写,版本号 `CurrentVersion`,旧版自动迁移,损坏档改名 `.corrupt.json` 保留)。

### 本地数据目录

统一由 `internal/save/paths.go` 管理,根目录默认为 `~/.three-body/`,可用环境变量 **`THREE_BODY_HOME` 覆盖(测试必用,勿污染真实目录)**:

- `config.yaml` — LLM provider 配置(api_key/model/base_url)与偏好设置
- `saves/save_NNN.json` — 存档位
- `exports/` — 导出的 Markdown 传记
- `logs/` — 调试日志(默认关闭)

## 代码风格约定

- **语言**:所有注释、文档、面向用户的文案均为**简体中文**;标识符用英文;LLM prompt 为古典白话中文。
- 导出的类型与函数带中文注释(如 `// Save 原子写入存档;传入 slot 空则自动分配`),新增导出符号请保持这一惯例。
- 标准 Go 风格:`gofmt` + `goimports`(本地前缀 `github.com/wilenWang/three-body`)。
- 错误处理显式返回 `error`;LLM 路径遵循**降级而非失败**原则:任何 LLM 调用出错都应回落到兜底文案/事件(参考 `narrative/engine.go`)。
- 领域状态(属性、朝代、季节等)用 `int` 枚举 + `String()` 方法,字符串数组查表。
- 注意 `internal/llm/providers/httpjson.go` 中的 `SystemPromptText` 与 `narrative` 包的 SystemPrompt 是**有意复制**的两份(避免循环依赖),改动时两份需同步。

## 测试约定

- 标准 `testing` 包,表驱动测试为主,无第三方断言库。
- 每个核心包都有 `*_test.go`,包括 `internal/tui/integration_test.go`(用 fake provider 模拟完整游戏循环)。新功能请配套单测。
- `bazi` 的四柱测试以 `lunar-go` 输出为黄金值(golden values),修改计算逻辑前先确认上游行为。
- 涉及文件系统的测试必须设置 `THREE_BODY_HOME` 指向临时目录。
- LLM HTTP 层测试用 `httptest`,禁止在测试中发起真实网络请求。

## 安全注意事项

- `config.yaml` 含 LLM API Key,**绝不提交、打印或写入日志**;它是用户家目录下的本地文件,不在仓库内。
- 日志默认关闭;启用时注意不要把 API Key 或完整 LLM 响应写进日志。
- LLM 响应一律按不可信输入处理:经 `jsonExtract` 提取 JSON、校验字段非空后才使用,失败即降级兜底。
- 写盘(配置/存档/导出)统一走临时文件 + rename 的原子写,不要直接覆盖写。

## 设计文档

- 设计 Spec:`docs/superpowers/specs/2026-07-20-bazi-dynasty-life-sim-design.md`(包含完整玩法范围、数据结构、v1 不做清单)
- 实现计划:`docs/superpowers/plans/2026-07-20-bazi-dynasty-life-sim-plan.md`
- 改动涉及玩法或数据结构时,先读 Spec;Spec 明确列为「v1 不做」的功能(大运/流年、真太阳时、成就系统、多语言等)不要擅自添加。
