# 三体人生 · 八字朝代模拟 TUI 游戏 · 设计文档

- 日期:2026-07-20
- 版本:v1(MVP)
- 语言:Go 1.22+
- 目标平台:macOS / Linux / Windows(TUI)

## 1. 概述

一款单机 TUI 游戏。玩家输入公历生日,由此推算八字并生成初始属性与命理标签,再复活到某个大一统朝代过一生,以季度为回合推进,由 LLM 实时生成剧情事件与后果。角色一命一世,死亡即结束,支持存档续玩、多存档位与传记导出。

- **核心循环**:生日 → 八字 → 属性 & 阶层 → 朝代 → 复活 → 季度事件循环 → 死亡 → 传记
- **玩法定位**:D 型混合(人生模拟骨架 + 交互小说血肉)
- **LLM 定位**:完全实时生成剧情,无预写事件库(仅有 20 条兜底事件用于离线降级)

## 2. 玩法与范围

### 2.1 v1 必做

- 公历生日输入(年/月/日/时)+ 性别 + 可选姓名
- 八字计算(基于 `6tail/lunar-go`)
- 五行统计、日主强弱、格局、命理标签
- 6 个数值属性:体质 / 智力 / 魅力 / 意志 / 气运 / 财帛
- 社会阶层判定(八字决定,不由玩家选)
- 朝代选择:首选「随机」(按八字加权),其后手选大一统王朝(秦 / 汉 / 唐 / 宋 / 明 / 清)
- 主游戏循环:每季度一回合,LLM 生成事件 + 2-4 个选项,玩家选择后 LLM 生成后果
- 存档 / 读档 / 自动存档 / 多存档位
- 死亡结束 + 传记导出(Markdown,离线拼接;可选 LLM 润色)
- 用户自配 LLM Provider 与 API Key(首次启动引导)

### 2.2 v1 增强(与必做同等优先)

- 命理术语 tooltip(可开关)
- 多存档位管理(列表 / 载入 / 删除 / 另存)
- 传记导出为 Markdown 文件

### 2.3 v1 明确不做

- 大运 / 流年(v2)
- 真太阳时校正(v2,已预留输入接口)
- 成就系统 / 关系图 / NPC 历史人物对话(v2+)
- 多语言(v1 只有 zh-CN,配置字段已预留)
- 家族传承 / 转世链(死亡即结束)
- 音效 / BGM
- 联机 / 云存档

## 3. 项目结构(方案 A · 分层单体)

```
cmd/three-body/          # main,组装依赖并启动 Bubble Tea
internal/
  bazi/                  # 八字计算 + 五行统计 + 命理标签(封装 lunar-go)
  domain/                # 领域模型:Player / Life / Chronicle / Attributes
  dynasty/               # 朝代数据与朝代加权规则(嵌入 YAML)
  llm/                   # Provider 接口
    providers/           #   anthropic / openai / deepseek
  narrative/             # 剧情引擎:prompt 组装、调 LLM、解析、写回 Chronicle
    prompts/             #   text/template 模板
    fallbacks.yaml       #   20 条兜底事件
  save/                  # 存档序列化 / 原子写 / version 迁移
  config/                # 配置读写(~/.three-body/config.yaml)
  export/                # 传记 Markdown 生成 + LLM 润色
  tui/                   # Bubble Tea
    screens/             #   welcome / config / birthday / bazi / dynasty
                         #   reveal / game / chronicle / death / saves / settings
    components/          #   typewriter / statusbar / attrbar / choicelist / ...
    keys.go              #   键盘映射
```

## 4. 领域模型

### 4.1 BaZi

```go
type BaZi struct {
    Year, Month, Day, Hour Pillar    // 天干 + 地支
    FiveElements           [5]int    // 金木水火土数量(合计 8)
    DayMasterElement       Element
    DayMasterStrength      Strength  // 极强 / 偏强 / 中和 / 偏弱 / 极弱
    Pattern                Pattern   // 格局
    Personality            []string  // 3-6 个中文命理标签
}
```

### 4.2 Attributes

```go
type Attributes struct {
    Constitution int // 体质
    Intellect    int // 智力
    Charisma     int // 魅力
    Willpower    int // 意志
    Fortune      int // 气运
    Wealth       int // 财帛
    // 取值范围 [10, 95]
}
```

### 4.3 Player / Life / Chronicle

```go
type Player struct {
    BaZi        BaZi
    Attributes  Attributes
    Dynasty     Dynasty
    SocialClass SocialClass
    Name        string
    Gender      Gender
    Age         int
    Alive       bool
}

type Chronicle struct {
    Entries []ChronicleEntry
}

type ChronicleEntry struct {
    Age         int
    Season      Season           // 春夏秋冬
    Category    EventCategory    // 出生/求学/婚配/仕途/病灾/横财/死亡/...
    Summary     string           // ≤ 40 字,供 prompt 塞入
    FullText    string           // LLM 完整叙述
    Choice      string
    Consequence string
    Tags        []string
}

type Life struct {
    Player    Player
    Chronicle Chronicle
    Turn      Turn              // 年 + 季
    Flags     map[string]any    // 婚姻/官阶/子嗣/仇敌...
    RNGSeed   int64
}
```

### 4.4 设计要点

- 只有 `Chronicle` 被塞进 LLM prompt 作为「历史」,Player 状态另走「当前状态摘要」
- `Flags` 是给 LLM 快速识别身份的键值对,避免每次读全 Chronicle
- `RNGSeed` 保证存档读回后随机事件类型/概率可复现(LLM 输出本身不可复现)

## 5. 八字 → 属性 & 阶层的映射

映射公式集中在 `bazi/mapping.go`,基础表数据用 `//go:embed` 加载 YAML,便于调平衡。

### 5.1 五行 → 6 个数值属性

```
属性 = 40(基础) + Σ(权重 × 五行数量) × 系数
     + 日主强弱修正
     + 格局修正
最后 clamp 到 [10, 95]
```

| 属性 | 主要 | 次要 |
|---|---|---|
| 体质 | 火 +5,土 +4 | 金 +2 |
| 智力 | 水 +5,木 +3 | — |
| 魅力 | 火 +4,木 +3 | 水 +1 |
| 意志 | 金 +4,土 +3 | — |
| 气运 | 基础值 50 + 格局分 × 0.3(见 5.3),再叠加日主强弱修正 | — |
| 财帛 | 基础值 40 + 财星(日主所克五行)数量 × 8 | — |

**日主强弱修正**:极强/极弱 → 气运 -10;中和 → 气运 +10。

**格局修正**:
- 正官格:意志 +5、魅力 +3
- 伤官格:智力 +8、魅力 +5、意志 -5
- 食神格:魅力 +5、体质 +5
- 七杀格:意志 +8、体质 +3
- 从格 / 化格:气运 +15(高波动)

### 5.2 命理标签(personality tags)

由格局与五行组合导出 3-6 个中文短语,存入 `BaZi.Personality`,注入 LLM system prompt。示例:
- 「性情刚烈,不畏权贵」(七杀强旺)
- 「才思敏捷,言辞犀利」(伤官格)
- 「重情重义,朋友众多」(比劫多)
- 「多情善感,姻缘早成」(桃花星)

### 5.3 社会阶层

```
score = 财帛 × 0.4 + 气运 × 0.3 + 格局分 × 0.3
```

**格局分定义**(供 score 公式使用):

| 格局 | 格局分 |
|---|---|
| 正官格 | 80 |
| 七杀格 | 75 |
| 伤官格 | 70 |
| 食神格 | 65 |
| 正财格 / 偏财格 | 70 |
| 从格 / 化格 | 90 |
| 无格 / 杂格 | 40 |

| 阶层 | 分数区间 | 说明 |
|---|---|---|
| 皇族 | ≥ 90 且有「帝王格」标签 | 极稀有 |
| 贵族 / 官宦世家 | 75-89 | |
| 士(读书人) | 55-74 | 智力高优先 |
| 商人 | 55-74 | 财帛高优先 |
| 工匠 / 军户 | 35-54 | |
| 农民 | 15-34 | 默认 |
| 贱籍 / 奴仆 | < 15 | 极稀有 |

**「帝王格」触发条件**(v1 简化实现):同时满足
- 从格 / 化格 之一
- 日主强弱为「极强」或「极弱」(纯粹之象)
- 财、官、印三者中至少两者旺盛

命中即在 `BaZi.Personality` 追加「帝王格」标签,并作为皇族阶层的必要条件。v1 不区分「真龙天子」与「僭主」等细分,v2 再展开。

预期分布:农民 ≈ 40%,士/商 ≈ 30%,工/军 ≈ 20%,贵族及以上 ≈ 10%。

**阶层算法对玩家不可见**(保留玄学感)。

### 5.4 朝代加权(用于「随机」选项)

| 朝代 | 加权规则 |
|---|---|
| 秦 | 金旺 + 七杀格 |
| 汉 | 五行均衡 |
| 唐 | 火木旺 |
| 宋 | 水木旺 + 伤官/食神 |
| 明 | 土金旺 |
| 清 | 金水旺 |

## 6. LLM 剧情引擎

### 6.1 回合节奏(B-iii 混合粒度)

- 一年 = 4 个季度回合
- 玩家进入某年 → 后台批量预生成该年 4 个季度的**事件梗概**(1-2 句 + 3 个选项占位)
- 进入某季度 → 短 prompt 展开梗概为完整叙述
- 关键节点(冠礼 / 婚配 / 大运更替 / 重病 / 临终 / Flag 触发)→ 单次调用,精雕
- 预计:一年 4-6 次 LLM 调用;80 年一命约 400-500 次

### 6.2 Prompt 三层结构

```
[System Prompt]      稳定不变。文风约束、JSON 严格约束。
[Character Card]     每命固定。八字四柱、五行、日主、格局、标签、朝代、阶层、朝代纪年。
[Current Context]    每次动态。当前状态摘要 + 相关往事(3-5 条 summary) + 本回合任务。
```

Prompt 模板文件:`internal/narrative/prompts/*.tmpl`(Go `text/template`)。

### 6.3 结构化输出

**事件输出 JSON**:

```json
{
  "event_id": "spring_1023",
  "category": "career",
  "text": "≤120 字叙述",
  "choices": [
    { "id": "A", "label": "劝谏皇帝", "hint": "意志考验" }
  ],
  "tags": ["朝堂", "谏言"]
}
```

**后果输出 JSON**:

```json
{
  "narrative": "≤120 字",
  "attribute_delta": { "charisma": -5, "willpower": 3 },
  "flags_set": { "official_rank": "从六品" },
  "chronicle_entry": {
    "category": "career",
    "summary": "劝谏得罪权臣,贬为地方官",
    "tags": ["朝堂", "贬谪"]
  },
  "special": null
}
```

- JSON Schema 校验;校验失败重试 1 次(prompt 附「上次输出有误」),仍失败 → 兜底事件
- `special` 可为 `"death" | "marriage" | "great_fortune" | null`

### 6.4 相关往事检索(C-ii)

```
排序:同 tag 命中 > 同 category > 最近 5 年内
上限:每次最多 5 条 summary,总长 ≤ 200 字
固定项:出生 / 成婚 / 生育 / 丧亲 / 大祸 → 永远进上下文
```

纯 Go 内存实现,不引入向量库。

### 6.5 Provider 抽象

```go
type Provider interface {
    Name() string
    GenerateEvent(ctx, req EventReq) (Event, error)
    GenerateOutcome(ctx, req OutcomeReq) (Outcome, error)
    StreamEvent(ctx, req EventReq) (<-chan string, error) // 用于打字机
}
```

内置实现:
- `providers/anthropic.go` — 默认推荐,配 Claude 系列模型
- `providers/openai.go`
- `providers/deepseek.go`

### 6.6 错误处理与降级

| 场景 | 策略 |
|---|---|
| 网络超时 | 重试 1 次(指数退避)→ 兜底事件 |
| JSON schema 失败 | 重试 1 次(带纠错提示)→ 兜底事件 |
| API 余额不足 / 401 | 弹提示 · 暂停游戏 · 可切换 provider |
| 流式中断 | 显示已生成部分 + 提示重试 |

兜底事件库:`internal/narrative/fallbacks.yaml`,20 条覆盖 6 种 category,LLM 挂了游戏继续,状态栏显示 `⚠ LLM 离线`。

## 7. 存档、导出、配置

### 7.1 目录结构

```
~/.three-body/
├── config.yaml
├── saves/
│   ├── save_001.json
│   └── save_002.json
├── logs/
│   └── three-body.log
└── exports/
    └── 甲子年-李某-传.md
```

### 7.2 存档格式

```json
{
  "version": 1,
  "created_at": "2026-07-20T14:30:00+08:00",
  "updated_at": "2026-07-20T15:12:00+08:00",
  "player": { "...": "Player 全字段" },
  "life": {
    "turn": { "year": 1023, "season": "spring", "age": 24 },
    "chronicle": { "entries": [] },
    "flags": { "married": true, "official_rank": "从六品" },
    "rng_seed": 8613741234567890
  },
  "meta": {
    "birthday_input": "1990-05-20 14:30",
    "dynasty_chosen": "宋",
    "dynasty_random": false,
    "llm_calls": 47,
    "playtime_seconds": 3521
  }
}
```

- 自动存档:每回合末覆盖当前档
- 手动存档:另存为新档(分支尝试)
- 原子写:`save_NNN.json.tmp` → rename
- 载入失败:保留为 `save_NNN.corrupt.json`,给用户提示

### 7.3 传记导出

- 触发:死亡时自动生成;或玩家手动 export
- **默认离线拼接**,不调 LLM,保证死亡即可查看
- **可选 LLM 润色**按钮:一次调用,将整份 Chronicle 摘要重写为流畅古文
- 卷目自动分:少年(<16) / 及冠(16-30) / 壮年(30-50) / 晚年(50+)
- 文件名:`<朝代纪年>-<姓名>-传.md`,重名加序号
- 附录:命理详解(日主 / 用神 / 标签 / 属性终值)

### 7.4 配置

```yaml
version: 1
provider: anthropic
anthropic:
  api_key: sk-ant-xxx
  model: claude-sonnet-5
  base_url: ""
openai:
  api_key: ""
  model: gpt-4o-mini
  base_url: ""
deepseek:
  api_key: ""
  model: deepseek-chat
preferences:
  language: zh-CN
  typewriter_speed: 40      # 字/秒,0 关闭
  auto_save: true
  show_bazi_tooltip: true
  season_per_turn: 1
```

- API key **明文存**(与存档不加密同一原则,单机游戏)
- 首次启动引导:选 provider → 输入 key → 测试连接 → 保存

## 8. TUI 屏幕与交互流

### 8.1 屏幕清单

| # | 屏幕 | 主要内容 |
|---|---|---|
| 1 | Welcome | Logo + 主菜单 |
| 2 | Config | Provider 表单 + 连接测试 |
| 3 | Birthday | 年/月/日/时 spinner + 性别 + 姓名(可空) |
| 4 | BaZi | 四柱表格 + 五行雷达 + 属性条 + 标签 + tooltip |
| 5 | Dynasty | 🎲 随机 + 六朝代菜单 + 简介 |
| 6 | Reveal | 打字机播放 100 字开场(LLM 生成) |
| 7 | Game | 主游戏屏(下详) |
| 8 | Chronicle | 时间线滚动 + 搜索 |
| 9 | Death | 墓志铭 + 一生统计 + 导出 / 润色 |
| 10 | Saves | 存档列表 · 载入 / 删除 / 新建 |
| 11 | Settings | 打字机速度 / tooltip 开关 / provider 切换 |

### 8.2 屏幕流转

```
Welcome
├─ 开始 → Birthday → BaZi → Dynasty → Reveal → Game
├─ 存档 → Saves → Game
├─ 设置 → Settings → Welcome
└─ 退出

Game
├─ Ctrl+H → Chronicle → Game
├─ Ctrl+S → 手动存档
├─ Ctrl+Q → 退出到主菜单(自动存档)
├─ 死亡 → Death → Welcome
└─ 回合推进(自动) → Game
```

### 8.3 主游戏屏布局

```
┌─────────────────────────────────────────────────────────────────┐
│ 李承霖 · 男 · 二十四岁 · 宋真宗天禧四年 春                       │  状态栏
│ 体42 智88 魅71 意90 运55 财38   官:从六品   婚:已  子:1     │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  春风拂过汴京城头……(打字机流式)                              │  剧情区
│                                                                 │
├─────────────────────────────────────────────────────────────────┤
│  A. 直言进谏,指出弊端       (意志考验)                        │  选项区
│  B. 附和丞相,明哲保身       (魅力+,失清名)                    │
│  C. 保持沉默,静观其变       (气运掷骰)                         │
│  D. 请求告病,退朝再议       (可回避,失机会)                   │
├─────────────────────────────────────────────────────────────────┤
│ ↑↓选择  Enter确认  Ctrl+H大事记  Ctrl+S存档  Ctrl+Q退出         │  提示栏
└─────────────────────────────────────────────────────────────────┘
```

- 剧情区流式打字机;任意键加速跳过
- 选项区**在剧情打完前禁用**
- 状态栏属性变化用**闪烁高亮 1.5 秒**
- 命理术语可 `Tab` 切换 tooltip(受设置控制)

### 8.4 组件复用

`tui/components/` 下:
- `typewriter.go` — 消费 LLM stream channel
- `statusbar.go`
- `attrbar.go` — 属性进度条 + 变化动画
- `choicelist.go` — A/B/C/D 快捷键 + 上下键
- `pillar_table.go` — 八字四柱表格
- `wuxing_radar.go` — 五行雷达(ASCII / Unicode block)
- `tooltip.go`

### 8.5 消息 & 命令

领域事件通过 `tea.Msg` 单向通知 UI,UI 通过 `tea.Cmd` 反向请求领域操作。**LLM 调用必须在 tea.Cmd 内**,主 update 保持纯函数。

```go
type EventGeneratedMsg struct{ Event Event }
type EventStreamChunkMsg struct{ Text string }
type OutcomeMsg struct{ Outcome Outcome }
type TurnAdvancedMsg struct{ NewTurn Turn }
type PlayerDiedMsg struct{ Cause string }
type LLMErrorMsg struct{ Err error; Fallback Event }
type TypewriterDoneMsg struct{}
type ChoiceMadeMsg struct{ ChoiceID string }
type SaveRequestedMsg struct{}
```

### 8.6 键盘全局约定

| 按键 | 动作 |
|---|---|
| ↑↓ / j k | 上下移动 |
| Enter | 确认 |
| Esc | 返回 / 取消 |
| Tab | 切换 tooltip / 焦点 |
| Ctrl+H | 大事记 |
| Ctrl+S | 手动存档 |
| Ctrl+Q | 退到主菜单(自动存档) |
| A/B/C/D | 直选选项 |
| Space | 加速打字机 |

键位映射抽为 `tui/keys.go`,便于 v2 做键位自定义。

## 9. 测试策略

| 层 | 类型 | 关键用例 |
|---|---|---|
| `bazi/` | 单元 | 20 个已知生日验证四柱;节气临界日、闰月、夜子时;五行统计、日主强弱、格局判定;`Derive` 输出稳定 |
| `domain/` | 单元 | Chronicle 检索(tag/category/recency);Flags CRUD |
| `narrative/` | 单元 + mock | Prompt 组装 golden file;schema 校验失败重试;兜底事件加载 |
| `llm/providers/` | 集成(可选) | `THREE_BODY_LIVE_TEST=1` 时打真 API,CI 默认跳过 |
| `save/` | 单元 | roundtrip、version 迁移、原子写崩溃(临时目录) |
| `tui/` | 快照(可选) | 用 `teatest` 覆盖 Welcome / Birthday / Game 主流程 |
| 端到端 | 手工 | 首次启动 → 配 key → 建人 → 玩 5 回合 → 存档退出 → 载入 → 死亡 → 导出 |

**硬性要求**:`bazi` 与 `save` 两个包测试覆盖率 > 80%。

**约定**:
- 单元测试禁网络与真实文件系统(`t.TempDir()`)
- LLM 相关默认用 fake provider(返回预制合法 JSON)

## 10. 错误处理原则

| 级别 | 场景 | 策略 |
|---|---|---|
| Fatal | 存档目录不可写、config 损坏无法重建 | 打印错误 + 退出 + 修复提示 |
| Recoverable | LLM 网络失败、key 无效、JSON 校验失败 | UI 弹提示,允许重试 / 切 provider / 用兜底继续 |
| Silent | Chronicle 检索空、tooltip 数据缺失 | 静默降级 |

**LLM 失败永远不阻塞游戏。**

## 11. 日志与可观测性

- 日志默认关闭;`--debug` 或 `log_level: debug` 才写 `~/.three-body/logs/three-body.log`
- 日志内容:LLM 请求 prompt hash + 耗时 + token 数(不记录 prompt 全文,保护玩家隐私)
- 设置屏展示本次会话:LLM 调用次数、总耗时

## 12. 性能预算

| 维度 | 目标 |
|---|---|
| 启动时间 | < 200ms(不含 LLM 连接测试) |
| 单次 LLM 事件 | 中位 < 3s,p95 < 8s |
| 存档大小 | < 500KB(80 年 ≈ 300 条 × 1KB) |
| 内存 | < 100MB(不含 LLM SDK 缓冲) |
| 二进制 | < 30MB(Go 静态编译) |

## 13. 构建与发布

- CI:GitHub Actions;每 PR 跑 `go test` + `golangci-lint`
- Release:tag 触发 `goreleaser`,产出 macOS(arm64/amd64)/ Linux(amd64/arm64)/ Windows(amd64) 二进制
- 不做 Docker 镜像

## 14. 依赖清单(核心)

| 包 | 用途 |
|---|---|
| `github.com/6tail/lunar-go` | 农历 / 节气 / 八字 |
| `github.com/charmbracelet/bubbletea` | TUI 主循环 |
| `github.com/charmbracelet/lipgloss` | 样式 |
| `github.com/charmbracelet/bubbles` | 常用组件 |
| `github.com/mattn/go-runewidth` | 中文宽度 |
| `gopkg.in/yaml.v3` | 配置 / 数据表 |
| `github.com/xeipuuv/gojsonschema` | LLM 输出 schema 校验 |

Provider SDK 视选型接入:
- `github.com/anthropics/anthropic-sdk-go`(默认)
- OpenAI / DeepSeek 用 HTTP 客户端手写(避免 SDK 冲突)

## 15. v2 展望(不在本次实现范围内)

- 大运 / 流年:每 10 年一步大运,每年流年,事件类型随大运切换
- 真太阳时校正:输入生辰城市 / 经度
- 成就系统 / 关系图 / NPC 历史人物对话
- 家族传承 / 转世链
- 多语言(en-US)
- 联机 / 云存档

---

## 附:关键设计决定回顾

1. 方案 A 分层单体,包边界即模块边界
2. `bazi` 与 `save` 是死线,其他能写就写
3. LLM 失败永远不阻塞游戏(兜底事件)
4. 传记默认离线拼接,润色是可选调用
5. API key 明文存 YAML;单机游戏不做加密
6. 领域层与 UI 层通过 tea.Msg / tea.Cmd 单向通信
7. v1 只做 zh-CN,配置字段预留多语言
