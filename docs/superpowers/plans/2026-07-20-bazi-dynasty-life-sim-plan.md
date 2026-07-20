# 三体人生 · 实现计划(v1 MVP)

- 关联 Spec:`docs/superpowers/specs/2026-07-20-bazi-dynasty-life-sim-design.md`
- 日期:2026-07-20
- 交付形态:可运行的 Go TUI 二进制,覆盖 spec §2.1 与 §2.2

## 里程碑总览

| 里程碑 | 交付物 | 可演示状态 |
|---|---|---|
| **M0 · 骨架** | 仓库脚手架、CI、依赖锁定 | `three-body` 启动打印 hello TUI |
| **M1 · 八字内核** | `bazi` 包完整 + 单测 | 命令行工具 `bazi-cli <生日>` 输出八字/属性/标签 |
| **M2 · 领域模型 & 存档** | `domain` + `save` 包 | 手工构造 Life,存盘再读回一致 |
| **M3 · LLM Provider** | `llm` + `narrative` 骨架 | fake provider 走通事件请求/后果解析闭环 |
| **M4 · TUI 骨架** | Welcome / Birthday / BaZi / Dynasty / Reveal 屏 | 玩家可完成开局到「命运揭示」 |
| **M5 · 主游戏循环** | Game / Chronicle 屏 + 回合推进 | 用 fake provider 玩完一生 |
| **M6 · 真 LLM 接入** | anthropic / openai / deepseek 三家 provider | 用真 key 玩通 |
| **M7 · 存档管理 & 死亡 & 导出** | Saves / Death 屏 + 传记 Markdown | 完整开-玩-死-导出闭环 |
| **M8 · 打磨与发布** | 兜底、tooltip、设置、goreleaser | v1.0.0 tag |

每个里程碑单独一个 PR,合并后进入下一个。M1 与 M2 可并行,M3 依赖 M2,M4 依赖 M2,M5 依赖 M3+M4。

---

## M0 · 骨架

**目标**:能编译能跑,CI 是绿的。

### 任务
1. `go mod init github.com/wilenwang/three-body`(用户改成自己的 GitHub 路径)
2. 建立目录骨架(照 spec §3),每个包塞一个 `doc.go` 占位
3. 加 `Makefile`:`make build / test / lint / run`
4. 加 `.golangci.yml`(启用 govet / staticcheck / errcheck / gofmt / goimports)
5. 加 `.github/workflows/ci.yml`:PR 触发 test + lint
6. `cmd/three-body/main.go` 用 Bubble Tea 启动一个只显示 "Hello 三体人生" 的空 model
7. 加 `.gitignore`(bin/、.envrc、.three-body/)

### 验收
- `make build && make test && make lint` 全绿
- 二进制启动进入 TUI,按 `q` 退出
- CI 通过

---

## M1 · 八字内核(`internal/bazi`)

**目标**:公历生日 → 完整 BaZi + Attributes + Personality 标签,不依赖 UI。

### 任务
1. 拉入依赖 `github.com/6tail/lunar-go`
2. `bazi/pillar.go`:定义 `Pillar / Stem / Branch / Element` 常量与转换函数
3. `bazi/compute.go`:入口 `Compute(t time.Time, gender) BaZi`,内部用 lunar-go 得四柱
4. `bazi/wuxing.go`:五行统计(含地支藏干,查表实现)
5. `bazi/strength.go`:日主强弱判定(v1 简化规则:数月令 + 得地得势打分)
6. `bazi/pattern.go`:格局判定(正官/伤官/食神/七杀/正财/偏财/从格/化格/杂格)
7. `bazi/mapping.go`:五行 → 6 属性映射(spec §5.1),含 `//go:embed data/weights.yaml`
8. `bazi/personality.go`:命理标签生成(格局 + 五行组合规则)
9. `bazi/derive.go`:高层入口 `Derive(t) (BaZi, Attributes)`

### 数据文件(`internal/bazi/data/`)
- `weights.yaml` — 属性权重表
- `hidden_stems.yaml` — 地支藏干表
- `personality.yaml` — 标签规则表

### 测试(死线覆盖率 ≥ 80%)
- `compute_test.go`:20 组已知生日 → 四柱断言(含节气临界日、闰月、夜子时、1900 前)
- `wuxing_test.go`:五行统计 case
- `strength_test.go`:极强/偏强/中和/偏弱/极弱 各 3 case
- `pattern_test.go`:每种格局 2 case + 无格 case
- `mapping_test.go`:同一生日多次调用输出恒定(纯函数)
- `derive_test.go`:golden file 断言完整输出

### 附赠工具(可选,方便调试)
- `cmd/bazi-cli/main.go`:CLI 工具输入生日打印全部结果

### 验收
- `go test ./internal/bazi/...` 全绿,coverage ≥ 80%
- CLI 输出人类可读的八字排盘

---

## M2 · 领域模型 & 存档(`internal/domain`, `internal/save`)

**目标**:Life 完整结构存/读一致;Chronicle 检索可用。

### 任务
1. `domain/player.go`:`Player / Gender / SocialClass / Dynasty` 类型
2. `domain/life.go`:`Life / Turn / Season / EventCategory / Flags` 类型
3. `domain/chronicle.go`:`Chronicle / ChronicleEntry` + `Retrieve(query)` 方法
   - 检索规则见 spec §6.4:同 tag > 同 category > 最近 5 年;上限 5 条 200 字;固定项永远进
4. `domain/social_class.go`:社会阶层判定(spec §5.3)
5. `domain/rng.go`:封装 `math/rand.Rand`,以 seed 构造,支持序列化
6. `save/schema.go`:存档 JSON 结构(spec §7.2)
7. `save/store.go`:`Save / Load / List / Delete / Rename`,自动/手动存档
8. `save/atomic.go`:`.tmp` + rename 原子写
9. `save/migrate.go`:version 迁移入口(v1 只有 v1,预留框架)
10. `save/paths.go`:统一 `~/.three-body/...` 路径构造(可注入用于测试)

### 测试(死线覆盖率 ≥ 80%)
- `chronicle_test.go`:检索优先级、条数上限、固定项、tag/category 匹配
- `social_class_test.go`:分数区间与皇族触发
- `save/store_test.go`:roundtrip、并发写、崩溃恢复(kill 在 rename 前)
- `save/migrate_test.go`:未来兼容(读入 version 2 报错友好)

### 验收
- `go test ./internal/domain/... ./internal/save/...` 全绿
- 手工:构造 Life → Save → Load → DeepEqual 通过

---

## M3 · LLM Provider & Narrative 骨架

**目标**:Provider 接口 + fake 实现 + prompt 组装 + JSON 校验闭环,不接真 LLM。

### 任务
1. `llm/provider.go`:`Provider` 接口(spec §6.5),`EventReq / OutcomeReq / Event / Outcome` 类型
2. `llm/schema/`:嵌入 JSON Schema 文件,`Validate(json, schemaName)` 入口
3. `llm/providers/fake.go`:确定性 fake provider(读预制 JSON 文件返回)
4. `narrative/prompt.go`:三层 prompt 组装(System / CharacterCard / CurrentContext)
5. `narrative/prompts/*.tmpl`:Go text/template 模板(event / outcome / reveal / eulogy)
6. `narrative/engine.go`:`Engine.RequestEvent(life) → Event`,`Engine.RequestOutcome(life, choice) → Outcome`
7. `narrative/apply.go`:将 Outcome 应用到 Life(改属性、写 flags、追加 chronicle)
8. `narrative/fallbacks.go` + `fallbacks.yaml`:20 条兜底事件,LLM 挂时按 category 挑
9. `narrative/retry.go`:JSON 校验失败重试 1 次(带纠错前缀)

### 测试
- `prompt_test.go`:golden file 断言,变生日/朝代/年龄输出稳定
- `engine_test.go`:用 fake provider 走通 event → outcome → apply 全流程
- `apply_test.go`:属性 delta、flags、chronicle 三处副作用都正确
- `fallbacks_test.go`:按 category 挑,不重复

### 验收
- 用 fake provider 跑一个测试脚本:生成 10 个事件,每个都 apply,Chronicle 增长 10 条,属性有变化

---

## M4 · TUI 骨架(开局屏幕串到 Reveal)

**目标**:玩家能走完 Welcome → Birthday → BaZi → Dynasty → Reveal,进不到 Game。

### 任务
1. `tui/root.go`:根 model + `activeScreen` 枚举 + 屏幕切换
2. `tui/keys.go`:全局键位映射(spec §8.6)
3. `tui/components/typewriter.go`:打字机组件,可接 channel 或字符串
4. `tui/components/statusbar.go`:抽象状态栏
5. `tui/components/pillar_table.go`:四柱表格
6. `tui/components/wuxing_radar.go`:五行雷达(v1 用 Unicode block `█▊▋▍▎`)
7. `tui/components/attrbar.go`:6 个属性进度条
8. `tui/components/choicelist.go`:选项列表 + A/B/C/D
9. `tui/components/tooltip.go`:命理术语解释
10. `tui/screens/welcome.go`:Logo + 主菜单
11. `tui/screens/birthday.go`:年月日时 + 性别 + 姓名
12. `tui/screens/bazi.go`:展示 §5 全部信息,Tab 切 tooltip
13. `tui/screens/dynasty.go`:🎲随机 + 六朝代 + 简介
14. `tui/screens/reveal.go`:打字机播 LLM 开场(用 fake provider)
15. `dynasty/dynasty.go`:朝代数据表(简介、纪年、加权规则),`//go:embed dynasties.yaml`
16. `dynasty/weight.go`:按 BaZi 计算权重与抽样

### 测试
- `dynasty/weight_test.go`:同一 BaZi 权重分布可复现
- `tui/screens/birthday_test.go`(可选):用 `teatest` 键盘输入验证

### 验收
- 手工:玩家输入生日 → 看到八字 → 选朝代 → 看到 100 字开场(fake)
- 中文宽度显示无错位

---

## M5 · 主游戏循环(Game / Chronicle 屏)

**目标**:用 fake provider 玩完一生,能到 Death 屏(但 Death 屏 M7 再做,先能死即可)。

### 任务
1. `tui/screens/game.go`:主游戏屏(spec §8.3)
   - 状态栏 + 剧情区(流式) + 选项区 + 提示栏
   - Ctrl+H / Ctrl+S / Ctrl+Q 处理
2. `narrative/turn.go`:回合推进器
   - 判断关键节点 vs 日常
   - 触发预生成 / 展开 / 关键事件流程
   - 死亡判定(年龄、属性、Flag、LLM 返回 `special: death`)
3. `narrative/schedule.go`:年度批量预生成缓存(内存 map,LRU)
4. `tui/screens/chronicle.go`:大事记时间线,支持年份滚动
5. `tui/animations.go`:属性变化闪烁高亮 1.5s
6. `tui/screens/game_msgs.go`:所有 `tea.Msg` 与 `tea.Cmd` 定义
7. 自动存档 hook:每回合末发 `SaveRequestedMsg`

### 测试
- `narrative/turn_test.go`:模拟 40 个季度,死亡触发正确
- `narrative/schedule_test.go`:预生成缓存命中 / 失效逻辑

### 验收
- 用 fake provider 从生日走到死亡,不崩溃
- Chronicle 累积 100+ 条
- 关闭再打开 → 载入档 → 继续玩不出错

---

## M6 · 真 LLM 接入

**目标**:三家 provider 都能真跑,首次启动引导可用。

### 任务
1. `llm/providers/anthropic.go`:用 `anthropic-sdk-go`,支持流式
2. `llm/providers/openai.go`:HTTP 客户端手写,支持流式
3. `llm/providers/deepseek.go`:HTTP 客户端手写(OpenAI 兼容 API),支持流式
4. `config/config.go`:读写 `~/.three-body/config.yaml`
5. `config/probe.go`:测试连接(极短 prompt 请求 "回复 OK")
6. `tui/screens/config.go`:首次启动引导 + 主菜单可再次进入
7. `llm/retry.go`:网络超时重试(指数退避)
8. `llm/errors.go`:错误分级(网络 / 401 / 429 / 5xx / JSON),映射到 spec §10

### 测试
- `providers/*_test.go`:HTTP 层用 `httptest.Server` 打桩
- `providers/live_test.go`:`THREE_BODY_LIVE_TEST=1` 时打真 API(手动跑,CI 跳过)
- `config/config_test.go`:读写 + 缺失字段默认值

### 验收
- 用真 Anthropic key 玩通至少 1 年游戏
- 断网后触发兜底事件,状态栏出现 `⚠ LLM 离线`
- key 错误提示友好

---

## M7 · 存档管理、死亡、传记导出

**目标**:开局-玩-死-导出的完整闭环。

### 任务
1. `tui/screens/saves.go`:存档列表 + 载入 / 删除 / 另存
2. `tui/screens/death.go`:墓志铭(ASCII 边框) + 属性终值 + 导出/润色按钮
3. `export/biography.go`:离线拼接 Markdown(spec §7.3)
4. `export/polish.go`:LLM 润色一次调用(把 Chronicle 摘要重写为古文)
5. `export/eulogy.go`:LLM 一句话墓志铭(死亡时调一次,可失败降级为固定文案)
6. `export/paths.go`:文件命名规则(`<朝代纪年>-<姓名>-传.md`,重名加序号)
7. `tui/screens/settings.go`:打字机速度、tooltip 开关、provider 切换

### 测试
- `export/biography_test.go`:golden file 断言 Markdown 输出
- `export/paths_test.go`:重名递增规则

### 验收
- 手工:一生结束 → 死亡屏 → 导出 → 打开 Markdown 看到完整传记
- 点击「润色」→ 一次 LLM 调用 → 得到古文版本
- 存档列表能看到多个档,可切换玩

---

## M8 · 打磨与发布

**目标**:v1.0.0 可发布。

### 任务
1. 兜底事件库:填满 20 条,覆盖 6 种 category
2. 命理术语 tooltip 内容:每个格局、每个天干地支、五行都写解释
3. 状态栏、菜单、错误提示的文案打磨
4. 键位提示条根据当前屏幕动态变化
5. 端到端手工测试清单(spec §9)全过
6. `README.md` 重写:功能介绍、安装、快速开始、常见问题
7. `LICENSE`(MIT / Apache-2.0)
8. `.goreleaser.yml`:五平台产出
9. `docs/` 加用户手册:配置 key、常见错误、社群
10. tag `v1.0.0`,发 Release

### 验收
- README 截图完整
- Release 页 5 个二进制,下载能直接跑
- 从零开始用户 15 分钟内能玩上第一命

---

## 依赖顺序图

```
M0 骨架
  ├─→ M1 八字内核 ──┐
  └─→ M2 领域&存档 ──┼─→ M3 Narrative(fake)
                    │        │
                    └─→ M4 TUI 骨架 ──→ M5 主游戏循环
                                              │
                                              ├─→ M6 真 LLM ──┐
                                              └────────────────┼─→ M7 存档&死亡&导出 ──→ M8 打磨发布
```

---

## 风险与预案

| 风险 | 概率 | 影响 | 预案 |
|---|---|---|---|
| lunar-go 输出不符合命理圈子共识 | 中 | 八字算错 → 玩家不信任 | M1 用多个已知案例交叉验证,必要时对结果做二次调整 |
| LLM 输出不严格遵守 JSON schema | 高 | 事件解析失败 | 已设计:重试 1 次 → 兜底事件;prompt 里加强 schema 示例 |
| 一命 400 次 LLM 调用成本过高 | 中 | 玩家嫌贵不玩 | M6 加成本统计;M8 提供 deepseek 等便宜 provider;考虑 v2 加节奏压缩选项 |
| Bubble Tea 中文宽度 bug | 中 | 排版错位 | 全流程用 go-runewidth;测试机覆盖 macOS Terminal / iTerm2 / Windows Terminal |
| goreleaser Windows 交叉编译 | 低 | 无 Windows 版 | 已知 Bubble Tea 支持;必要时手动交叉编译 |

---

## 首个 PR:M0 骨架

准备就绪后我建议先做一个「M0 · 骨架」PR,把仓库跑起来。这个 PR 大约:
- 8-10 个新文件(骨架 + Makefile + CI + main.go)
- 一条 go.mod / go.sum
- 一次 `make test` 通过
- 打开 TUI 显示 "Hello 三体人生" 按 q 退出

不涉及业务逻辑,是快速对齐工程规范的基线。

---

## 下一步

1. **你 review 这份计划**——里程碑拆分 OK 吗?顺序 OK 吗?有想合并/拆分/删的?
2. review 通过后,我从 **M0 骨架** 开始动手写代码
