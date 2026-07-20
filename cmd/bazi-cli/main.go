package main

import (
	"fmt"
	"os"
	"time"

	"github.com/wilenWang/three-body/internal/bazi"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: bazi-cli 'YYYY-MM-DD HH:MM'")
		os.Exit(1)
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", os.Args[1], time.Local)
	if err != nil {
		fmt.Println("bad time:", err)
		os.Exit(1)
	}
	b, a := bazi.Derive(t)
	fmt.Println("四柱:", b.String())
	fmt.Printf("五行: 金%d 木%d 水%d 火%d 土%d\n",
		b.FiveElements[bazi.ElementMetal],
		b.FiveElements[bazi.ElementWood],
		b.FiveElements[bazi.ElementWater],
		b.FiveElements[bazi.ElementFire],
		b.FiveElements[bazi.ElementEarth])
	fmt.Println("日主:", b.DayMasterElement, b.DayMasterStrength)
	fmt.Println("格局:", b.Pattern)
	fmt.Println("标签:", b.Personality)
	fmt.Printf("属性: 体%d 智%d 魅%d 意%d 运%d 财%d\n",
		a.Constitution, a.Intellect, a.Charisma, a.Willpower, a.Fortune, a.Wealth)
}
