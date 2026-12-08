package ch07

import (
	"reflect"
	"testing"
)

// 原书示例：规则 a→cc, b→dddd，每步删 2 个字符。
// a 翻倍成 2 个 c，每个 b 翻倍成 4 个 d —— 字符串重写在做"乘法"。
func TestTagSystemDoubling(t *testing.T) {
	book := TagRulebook{2, []TagRule{
		{'a', "cc"},
		{'b', "dddd"},
	}}
	sys := &TagSystem{Current: "aabbbb", Book: book}
	trace := sys.Run(10)

	want := []string{"aabbbb", "bbbbcc", "bbccdddd", "ccdddddddd"}
	if !reflect.DeepEqual(trace, want) {
		t.Errorf("轨迹 = %v, 期望 %v", trace, want)
	}
	if !sys.Halts() {
		t.Error("首字符为 c 且无 c 规则，系统应停机")
	}
}

// 停机行为：规则用尽或字符串过短时停机
func TestTagSystemHalts(t *testing.T) {
	book := TagRulebook{2, []TagRule{{'a', "b"}}}
	sys := &TagSystem{Current: "ab", Book: book}
	// "ab" → +b 删2 → "b"：长度 1 < 2 → 停机
	trace := sys.Run(10)
	if !reflect.DeepEqual(trace, []string{"ab", "b"}) {
		t.Errorf("轨迹 = %v, 期望 [ab b]", trace)
	}
	if !sys.Halts() {
		t.Error("系统应已停机")
	}
}
