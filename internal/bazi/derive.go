package bazi

import "time"

// BaZi 完整命盘
type BaZi struct {
	Year, Month, Day, Hour Pillar
	FiveElements           [5]int
	DayMasterElement       Element
	DayMasterStrength      Strength
	Pattern                Pattern
	Personality            []string
}

// Derive 由公历时间推出完整命盘 + 属性
func Derive(t time.Time) (BaZi, Attributes) {
	y, m, d, h := FourPillars(t)
	wu := CountFiveElements(y, m, d, h)
	strength := EvaluateStrength(y, m, d, h)
	pattern := DerivePattern(y, m, d, h)
	personality := DerivePersonality(wu, strength, pattern, d.Stem)
	attrs := ComputeAttributes(wu, strength, pattern, d.Stem)
	return BaZi{
		Year:              y,
		Month:             m,
		Day:               d,
		Hour:              h,
		FiveElements:      wu,
		DayMasterElement:  d.Stem.Element(),
		DayMasterStrength: strength,
		Pattern:           pattern,
		Personality:       personality,
	}, attrs
}

// String 一行展示,便于调试
func (b BaZi) String() string {
	return b.Year.String() + " · " + b.Month.String() + " · " + b.Day.String() + " · " + b.Hour.String()
}
