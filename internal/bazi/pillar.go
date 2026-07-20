package bazi

// Element 五行
type Element int

const (
	ElementMetal Element = iota // 金
	ElementWood                 // 木
	ElementWater                // 水
	ElementFire                 // 火
	ElementEarth                // 土
)

var elementNames = [5]string{"金", "木", "水", "火", "土"}

func (e Element) String() string {
	if e < 0 || int(e) >= len(elementNames) {
		return "?"
	}
	return elementNames[e]
}

// Stem 天干
type Stem int

const (
	StemJia Stem = iota // 甲
	StemYi              // 乙
	StemBing            // 丙
	StemDing            // 丁
	StemWu              // 戊
	StemJi              // 己
	StemGeng            // 庚
	StemXin             // 辛
	StemRen             // 壬
	StemGui             // 癸
)

var stemNames = [10]string{"甲", "乙", "丙", "丁", "戊", "己", "庚", "辛", "壬", "癸"}

func (s Stem) String() string {
	if s < 0 || int(s) >= len(stemNames) {
		return "?"
	}
	return stemNames[s]
}

// Element 天干五行
func (s Stem) Element() Element {
	// 甲乙木, 丙丁火, 戊己土, 庚辛金, 壬癸水
	switch s {
	case StemJia, StemYi:
		return ElementWood
	case StemBing, StemDing:
		return ElementFire
	case StemWu, StemJi:
		return ElementEarth
	case StemGeng, StemXin:
		return ElementMetal
	case StemRen, StemGui:
		return ElementWater
	}
	return ElementEarth
}

// IsYang 阳干
func (s Stem) IsYang() bool { return int(s)%2 == 0 }

// StemFromName 中文名转 Stem
func StemFromName(n string) Stem {
	for i, name := range stemNames {
		if name == n {
			return Stem(i)
		}
	}
	return -1
}

// Branch 地支
type Branch int

const (
	BranchZi Branch = iota // 子
	BranchChou             // 丑
	BranchYin              // 寅
	BranchMao              // 卯
	BranchChen             // 辰
	BranchSi               // 巳
	BranchWu               // 午
	BranchWei              // 未
	BranchShen             // 申
	BranchYou              // 酉
	BranchXu               // 戌
	BranchHai              // 亥
)

var branchNames = [12]string{"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥"}

func (b Branch) String() string {
	if b < 0 || int(b) >= len(branchNames) {
		return "?"
	}
	return branchNames[b]
}

// Element 地支主气五行
func (b Branch) Element() Element {
	switch b {
	case BranchYin, BranchMao:
		return ElementWood
	case BranchSi, BranchWu:
		return ElementFire
	case BranchShen, BranchYou:
		return ElementMetal
	case BranchHai, BranchZi:
		return ElementWater
	case BranchChen, BranchXu, BranchChou, BranchWei:
		return ElementEarth
	}
	return ElementEarth
}

// BranchFromName 中文名转 Branch
func BranchFromName(n string) Branch {
	for i, name := range branchNames {
		if name == n {
			return Branch(i)
		}
	}
	return -1
}

// HiddenStems 地支藏干(主气/中气/余气)
// 参考通行命理表
func (b Branch) HiddenStems() []Stem {
	switch b {
	case BranchZi:
		return []Stem{StemGui}
	case BranchChou:
		return []Stem{StemJi, StemGui, StemXin}
	case BranchYin:
		return []Stem{StemJia, StemBing, StemWu}
	case BranchMao:
		return []Stem{StemYi}
	case BranchChen:
		return []Stem{StemWu, StemYi, StemGui}
	case BranchSi:
		return []Stem{StemBing, StemGeng, StemWu}
	case BranchWu:
		return []Stem{StemDing, StemJi}
	case BranchWei:
		return []Stem{StemJi, StemDing, StemYi}
	case BranchShen:
		return []Stem{StemGeng, StemRen, StemWu}
	case BranchYou:
		return []Stem{StemXin}
	case BranchXu:
		return []Stem{StemWu, StemXin, StemDing}
	case BranchHai:
		return []Stem{StemRen, StemJia}
	}
	return nil
}

// Pillar 一柱 = 天干 + 地支
type Pillar struct {
	Stem   Stem
	Branch Branch
}

func (p Pillar) String() string { return p.Stem.String() + p.Branch.String() }
