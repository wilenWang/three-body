package domain

import "github.com/wilenWang/three-body/internal/bazi"

// Gender 性别
type Gender int

const (
	GenderMale Gender = iota
	GenderFemale
)

func (g Gender) String() string {
	if g == GenderFemale {
		return "女"
	}
	return "男"
}

// SocialClass 社会阶层
type SocialClass int

const (
	ClassSlave     SocialClass = iota // 贱籍/奴仆
	ClassPeasant                      // 农民
	ClassArtisan                      // 工匠
	ClassSoldier                      // 军户
	ClassMerchant                     // 商人
	ClassScholar                      // 士(读书人)
	ClassNoble                        // 贵族/官宦
	ClassImperial                     // 皇族
)

var classNames = [...]string{"贱籍", "农民", "工匠", "军户", "商人", "士人", "贵族", "皇族"}

func (c SocialClass) String() string {
	if int(c) < 0 || int(c) >= len(classNames) {
		return "?"
	}
	return classNames[c]
}

// Dynasty 大一统朝代
type Dynasty int

const (
	DynastyQin Dynasty = iota
	DynastyHan
	DynastyTang
	DynastySong
	DynastyMing
	DynastyQing
)

var dynastyNames = [...]string{"秦", "汉", "唐", "宋", "明", "清"}

func (d Dynasty) String() string {
	if int(d) < 0 || int(d) >= len(dynastyNames) {
		return "?"
	}
	return dynastyNames[d]
}

// AllDynasties 供 UI 遍历
func AllDynasties() []Dynasty {
	return []Dynasty{DynastyQin, DynastyHan, DynastyTang, DynastySong, DynastyMing, DynastyQing}
}

// Season 季度
type Season int

const (
	SeasonSpring Season = iota
	SeasonSummer
	SeasonAutumn
	SeasonWinter
)

var seasonNames = [...]string{"春", "夏", "秋", "冬"}

func (s Season) String() string {
	if int(s) < 0 || int(s) >= len(seasonNames) {
		return "?"
	}
	return seasonNames[s]
}

// Turn 一回合 = 年 + 季
type Turn struct {
	Year   int    // 朝代内年份(从 1 开始的相对年,便于叙事)
	Season Season // 春/夏/秋/冬
	Age    int    // 虚岁
}

// Player 玩家角色
type Player struct {
	BaZi        bazi.BaZi
	Attributes  bazi.Attributes
	Dynasty     Dynasty
	SocialClass SocialClass
	Name        string
	Gender      Gender
	Alive       bool
}

// EventCategory 事件分类
type EventCategory string

const (
	CatBirth   EventCategory = "birth"
	CatChild   EventCategory = "childhood"
	CatEdu     EventCategory = "education"
	CatCareer  EventCategory = "career"
	CatMarry   EventCategory = "marriage"
	CatFamily  EventCategory = "family"
	CatHealth  EventCategory = "health"
	CatFortune EventCategory = "fortune"
	CatDeath   EventCategory = "death"
	CatOther   EventCategory = "other"
)

// ChronicleEntry 大事记条目
type ChronicleEntry struct {
	Age         int
	Season      Season
	Category    EventCategory
	Summary     string
	FullText    string
	EventText   string // 事件原文(小说式历史重建用;旧档可能为空,此时用 FullText 降级)
	Choice      string
	Consequence string
	Tags        []string
	Fixed       bool // 是否永远进 prompt 上下文(出生/成婚/丧亲等)
}

// Chronicle 大事记
type Chronicle struct {
	Entries []ChronicleEntry
}

// Append 追加条目
func (c *Chronicle) Append(e ChronicleEntry) {
	c.Entries = append(c.Entries, e)
}

// Life 一条完整人生的状态
type Life struct {
	Player    Player
	Chronicle Chronicle
	Turn      Turn
	Flags     map[string]any
	RNGSeed   int64
}

// NewLife 用玩家和 seed 构造初始 Life
func NewLife(p Player, seed int64) *Life {
	return &Life{
		Player:  p,
		Turn:    Turn{Year: 1, Season: SeasonSpring, Age: 1},
		Flags:   map[string]any{},
		RNGSeed: seed,
	}
}
