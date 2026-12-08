package ch03

import "testing"

// 原书示例：接受第 3 个字符是 b 的字符串（aaa→否, bab→是……）
// 这里用更简单的例子：接受以 b 结尾的 a/b 串。
func TestDFA(t *testing.T) {
	book := DFARulebook{[]FARule{
		{1, 'a', 1}, {1, 'b', 2},
		{2, 'a', 1}, {2, 'b', 2},
	}}
	design := DFADesign{Start: 1, Accept: StateSet{2: true}, Book: book}

	for _, tc := range []struct {
		s    string
		want bool
	}{
		{"a", false}, {"b", true}, {"ab", true}, {"aba", false}, {"baba", false}, {"babb", true},
	} {
		if got := design.Accepts(tc.s); got != tc.want {
			t.Errorf("DFA.Accepts(%q) = %v, 期望 %v", tc.s, got, tc.want)
		}
	}
}

// NFA 的非确定性：状态 1 读 a 可以同时留在 1 或进入 2。
// 接受"倒数第 2 个字符是 a"的串（原书经典例子）。
func TestNFA(t *testing.T) {
	book := NFARulebook{[]FARule{
		{1, 'a', 1}, {1, 'b', 1}, {1, 'a', 2},
		{2, 'a', 3}, {2, 'b', 3},
	}}
	design := NFADesign{Start: 1, Accept: StateSet{3: true}, Book: book}

	for _, tc := range []struct {
		s    string
		want bool
	}{
		{"aa", true}, {"ab", true}, {"ba", false}, {"bb", false},
		{"bab", true}, {"baab", true}, {"bbab", true}, {"bba", false},
	} {
		if got := design.Accepts(tc.s); got != tc.want {
			t.Errorf("NFA.Accepts(%q) = %v, 期望 %v", tc.s, got, tc.want)
		}
	}
}

// 自由移动：1 --ε--> 2，NFA 在读入任何字符前就"已经"处于状态 2。
func TestFreeMoves(t *testing.T) {
	book := NFARulebook{[]FARule{
		{1, Epsilon, 2}, {2, Epsilon, 4},
		{2, 'a', 3}, {4, 'b', 5},
		{3, Epsilon, 4},
	}}
	design := NFADesign{Start: 1, Accept: StateSet{5: true}, Book: book}

	if !design.Accepts("ab") {
		t.Error(`自由移动 NFA 应接受 "ab"（1→ε→2→a→3→ε→4→b→5）`)
	}
	if design.Accepts("ba") {
		t.Error(`自由移动 NFA 不应接受 "ba"`)
	}
}

// 子集构造：NFA 转换出的 DFA 必须接受完全相同的语言。
func TestNFAToDFA(t *testing.T) {
	book := NFARulebook{[]FARule{
		{1, 'a', 1}, {1, 'b', 1}, {1, 'a', 2},
		{2, 'a', 3}, {2, 'b', 3},
	}}
	nfaDesign := NFADesign{Start: 1, Accept: StateSet{3: true}, Book: book}
	dfaDesign := nfaDesign.ToDFA()

	inputs := []string{"", "a", "b", "aa", "ab", "ba", "bb", "aab", "bab", "bba", "abab", "bbab"}
	for _, s := range inputs {
		if got, want := dfaDesign.Accepts(s), nfaDesign.Accepts(s); got != want {
			t.Errorf("输入 %q: DFA = %v, NFA = %v, 子集构造结果不一致", s, got, want)
		}
	}
}

// 正则引擎：(ab|a)* —— 原书第 3 章末尾的模式
func TestRegex(t *testing.T) {
	pattern := Repeat{Choose{
		Concatenate{Literal{'a'}, Literal{'b'}},
		Literal{'a'},
	}}

	matches := []string{"", "a", "ab", "aab", "abab", "aba", "aababa", "aaab"}
	for _, s := range matches {
		if !pattern.Matches(s) {
			t.Errorf("模式 %v 应匹配 %q", pattern, s)
		}
	}
	rejects := []string{"b", "ba", "abb", "abba", "baba"}
	for _, s := range rejects {
		if pattern.Matches(s) {
			t.Errorf("模式 %v 不应匹配 %q", pattern, s)
		}
	}
}

// 复杂一点的正则：(a|b)*abb —— 以 abb 结尾
func TestRegexEndsWithAbb(t *testing.T) {
	pattern := Concatenate{
		Repeat{Choose{Literal{'a'}, Literal{'b'}}},
		Concatenate{Literal{'a'}, Concatenate{Literal{'b'}, Literal{'b'}}},
	}
	for _, tc := range []struct {
		s    string
		want bool
	}{
		{"abb", true}, {"aabb", true}, {"babb", true}, {"ababb", true},
		{"", false}, {"ab", false}, {"abba", false}, {"bab", false},
	} {
		if got := pattern.Matches(tc.s); got != tc.want {
			t.Errorf("Matches(%q) = %v, 期望 %v", tc.s, got, tc.want)
		}
	}
}
