package world

import "sa/server/internal/store"

// 人物属性点上限：体/腕/耐/敏已分配 + 未分配 Points 的总和。
const maxCharStatPoints = 605

// charStatPoints 是人物属性点总和（已分配四维 + 未分配点数）。
func charStatPoints(c *store.Character) int {
	if c == nil {
		return 0
	}
	return c.Vital + c.Str + c.Tgh + c.Dex + c.Points
}

// addCharStatPoints 增加可分配属性点，最多让总属性点达到 605；返回实际增加的点数。
func addCharStatPoints(c *store.Character, n int) int {
	if c == nil || n <= 0 {
		return 0
	}
	room := maxCharStatPoints - charStatPoints(c)
	if room <= 0 {
		return 0
	}
	if n > room {
		n = room
	}
	c.Points += n
	return n
}

// topUpFiveTrans140 把现有 5 转 140 级人物补到属性点 605（已满或超过时不扣）。返回补的点数。
func (w *World) topUpFiveTrans140(c *store.Character) int {
	if c == nil || c.Trans != 5 || c.Level < MaxLevel {
		return 0
	}
	missing := maxCharStatPoints - charStatPoints(c)
	if missing <= 0 {
		return 0
	}
	c.Points += missing
	return missing
}
