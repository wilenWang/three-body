package bazi

import (
	"time"

	"github.com/6tail/lunar-go/calendar"
)

// FourPillars 输入公历时间(带时区),返回四柱
func FourPillars(t time.Time) (year, month, day, hour Pillar) {
	solar := calendar.NewSolar(t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second())
	lunar := solar.GetLunar()
	ec := lunar.GetEightChar()

	year = Pillar{Stem: StemFromName(ec.GetYearGan()), Branch: BranchFromName(ec.GetYearZhi())}
	month = Pillar{Stem: StemFromName(ec.GetMonthGan()), Branch: BranchFromName(ec.GetMonthZhi())}
	day = Pillar{Stem: StemFromName(ec.GetDayGan()), Branch: BranchFromName(ec.GetDayZhi())}
	hour = Pillar{Stem: StemFromName(ec.GetTimeGan()), Branch: BranchFromName(ec.GetTimeZhi())}
	return
}
