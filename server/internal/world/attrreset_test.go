package world

import "testing"

// 自然属性重置（AttrReset）：校验照建角规则（总和 10、最多两种、相克不同选），通过才写属性。
func TestAttrReset(t *testing.T) {
	w, db, _ := setup(t)
	c := newChar(t, db, "attr-resetter", 1000, 47, 82)
	id := int(c.ID)
	cl := &fakeClient{}
	w.Enter(c, cl)
	cl.take()
	read := func() [4]int {
		var v [4]int
		w.Do(func() {
			ch := &w.players[id].char
			v = [4]int{ch.Earth, ch.Water, ch.Fire, ch.Wind}
		})
		return v
	}
	// 初始值 地10（默认建角）
	w.Do(func() {
		ch := &w.players[id].char
		ch.Earth, ch.Water, ch.Fire, ch.Wind = 10, 0, 0, 0
	})
	// 非法：总数不是 10
	w.AttrReset(id, 5, 0, 0, 0)
	if got := read(); got != [4]int{10, 0, 0, 0} {
		t.Errorf("非法总数不应改属性：%v", got)
	}
	// 非法：相克 地+火
	w.AttrReset(id, 5, 0, 5, 0)
	if got := read(); got != [4]int{10, 0, 0, 0} {
		t.Errorf("相克属性不应改：%v", got)
	}
	// 非法：三种属性
	w.AttrReset(id, 4, 3, 0, 3)
	if got := read(); got != [4]int{10, 0, 0, 0} {
		t.Errorf("三种属性不应改：%v", got)
	}
	// 合法：地5 水5（不相克）
	w.AttrReset(id, 5, 5, 0, 0)
	if got := read(); got != [4]int{5, 5, 0, 0} {
		t.Errorf("合法重置应生效：%v", got)
	}
}
