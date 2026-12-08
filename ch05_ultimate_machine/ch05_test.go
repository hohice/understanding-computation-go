package ch05

import (
	"strings"
	"testing"
)

// 纸带内容（去掉空白符），方便断言
func tapeContent(t Tape) string {
	var b strings.Builder
	for i := 0; i < len(t.Left); i++ {
		if t.Left[i] != t.Blank {
			b.WriteRune(t.Left[i])
		}
	}
	if t.Middle != t.Blank {
		b.WriteRune(t.Middle)
	}
	for i := 0; i < len(t.Right); i++ {
		if t.Right[i] != t.Blank {
			b.WriteRune(t.Right[i])
		}
	}
	return b.String()
}

// 原书示例：二进制数加 1 的图灵机。
// 状态 1：向右扫描到空白；状态 2：向左进位（1→0，0→1 后结束）；
// 若一路进位到纸带尽头，在最左端补一个 1。状态 3：接受。
func TestBinaryIncrement(t *testing.T) {
	book := DTMRulebook{[]TMRule{
		{1, '0', 1, '0', Right},
		{1, '1', 1, '1', Right},
		{1, '_', 2, '_', Left},
		{2, '0', 3, '1', Left},
		{2, '1', 2, '0', Left},
		{2, '_', 3, '1', Left},
	}}

	for _, tc := range []struct{ in, want string }{
		{"0", "1"}, {"1", "10"}, {"1011", "1100"}, {"111", "1000"}, {"100000", "100001"},
	} {
		dtm := &DTM{
			Current: TMConfiguration{1, NewTape(tc.in, '_')},
			Accept:  map[int]bool{3: true},
			Book:    book,
		}
		dtm.Run(10000)
		if !dtm.Accepting() {
			t.Errorf("输入 %q: 未到达接受态（当前状态 %d）", tc.in, dtm.Current.State)
		}
		if got := tapeContent(dtm.Current.Tape); got != tc.want {
			t.Errorf("increment(%q) = %q, 期望 %q", tc.in, got, tc.want)
		}
	}
}

// 原书示例：识别 aⁿbⁿcⁿ —— 有限自动机与下推自动机都做不到的事。
// 算法：每一轮把最左未标记的 a、b、c 各涂掉一个（写成 X），全部涂完则接受。
func TestRecognizeAnBnCn(t *testing.T) {
	book := DTMRulebook{[]TMRule{
		// 状态 1：找最左未标记的 a，涂掉，进入"找 b"
		{1, 'a', 2, 'X', Right},
		{1, 'X', 1, 'X', Right},
		{1, '_', 5, '_', Right}, // 一路全是 X → 全部配对完成
		// 状态 2：找最左未标记的 b，涂掉，进入"找 c"
		{2, 'a', 2, 'a', Right},
		{2, 'X', 2, 'X', Right},
		{2, 'b', 3, 'X', Right},
		// 状态 3：找最左未标记的 c，涂掉，回头
		{3, 'b', 3, 'b', Right},
		{3, 'X', 3, 'X', Right},
		{3, 'c', 4, 'X', Left},
		// 状态 4：一路向左回到纸带起点，开始下一轮
		{4, 'a', 4, 'a', Left},
		{4, 'b', 4, 'b', Left},
		{4, 'c', 4, 'c', Left},
		{4, 'X', 4, 'X', Left},
		{4, '_', 1, '_', Right},
	}}

	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"abc", true}, {"aabbcc", true}, {"aaabbbccc", true}, {"", true},
		{"aab", false}, {"aabb", false}, {"abbc", false}, {"aabc", false},
		{"aaabbbcc", false}, {"acb", false}, {"cba", false},
	} {
		dtm := &DTM{
			Current: TMConfiguration{1, NewTape(tc.in, '_')},
			Accept:  map[int]bool{5: true},
			Book:    book,
		}
		dtm.Run(100000)
		if got := dtm.Accepting(); got != tc.want {
			t.Errorf("aⁿbⁿcⁿ.Accepts(%q) = %v, 期望 %v", tc.in, got, tc.want)
		}
	}
}
