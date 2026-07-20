package tui

import "github.com/mattn/go-runewidth"

// runeWidth 返回终端字符宽度
func runeWidth(s string) int { return runewidth.StringWidth(s) }
