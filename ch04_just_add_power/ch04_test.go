package ch04

import "testing"

// 原书示例：识别平衡括号串的 DPDA。
// 状态 1：起始/接受态；状态 2：工作态（读 '(' 压栈，读 ')' 弹栈）；
// 栈只剩栈底 $ 时自由移动回状态 1。
func TestDPDA_BalancedParentheses(t *testing.T) {
	book := DPDARulebook{[]PDARule{
		{1, '(', 2, '$', []rune{'b', '$'}}, // 第一个 (：在栈底 $ 之上压 b，进入工作态
		{2, '(', 2, 'b', []rune{'b', 'b'}},
		{2, ')', 2, 'b', []rune{}},
		{2, Epsilon, 1, '$', []rune{'$'}}, // 栈弹到底 → 自由移动回接受态
	}}
	design := DPDADesign{Start: 1, BottomChar: '$', Accept: map[int]bool{1: true}, Book: book}

	for _, tc := range []struct {
		s    string
		want bool
	}{
		{"()", true}, {"(())", true}, {"(()(()()))", true}, {"()()()", true},
		{"(()", false}, {"())", false}, {")(", false}, {"", true},
	} {
		if got := design.Accepts(tc.s); got != tc.want {
			t.Errorf("DPDA.Accepts(%q) = %v, 期望 %v", tc.s, got, tc.want)
		}
	}
}

// 原书示例：识别回文的 NPDA。关键在非确定性"猜中点"：
// 每读一个字符，既可以选择把它压栈（还在前半段），也可以选择开始弹出比较（已过半）。
func TestNPDA_Palindrome(t *testing.T) {
	rules := []PDARule{}
	// 状态 1：把读到的字符压栈（保持不动），同时非确定地转移到状态 2（猜中点）
	for _, c := range []rune{'a', 'b'} {
		rules = append(rules,
			PDARule{1, c, 1, '$', []rune{c, '$'}},
			PDARule{1, c, 1, 'a', []rune{c, 'a'}},
			PDARule{1, c, 1, 'b', []rune{c, 'b'}},
			// 偶数长度回文：读到字符直接转移到状态 2（该字符属于后半段的开始）
			PDARule{1, c, 2, '$', []rune{c, '$'}},
			PDARule{1, c, 2, 'a', []rune{c, 'a'}},
			PDARule{1, c, 2, 'b', []rune{c, 'b'}},
			// 奇数长度回文：跳过中点字符
			PDARule{1, c, 2, '$', []rune{'$'}},
			PDARule{1, c, 2, 'a', []rune{'a'}},
			PDARule{1, c, 2, 'b', []rune{'b'}},
		)
	}
	// 状态 2：每读一个字符必须与栈顶匹配并弹出
	rules = append(rules,
		PDARule{2, 'a', 2, 'a', []rune{}},
		PDARule{2, 'b', 2, 'b', []rune{}},
		// 栈弹到底 → 自由移动到接受态
		PDARule{2, Epsilon, 3, '$', []rune{'$'}},
	)
	design := NPDADesign{Start: 1, BottomChar: '$', Accept: map[int]bool{3: true}, Book: NPDARulebook{rules}}

	for _, tc := range []struct {
		s    string
		want bool
	}{
		{"aa", true}, {"abba", true}, {"aba", true}, {"aabbaa", true},
		{"ab", false}, {"aab", false}, {"abab", false}, {"aabab", false},
		{"", false}, // 空串：构造的机器从工作态出发，需要至少一次中点猜测才到接受态
	} {
		if got := design.Accepts(tc.s); got != tc.want {
			t.Errorf("NPDA.Accepts(%q) = %v, 期望 %v", tc.s, got, tc.want)
		}
	}
}

func TestStackImmutable(t *testing.T) {
	s := NewStack('a', 'b')
	s2 := s.Push('c')
	if s.Top() != 'b' || s2.Top() != 'c' {
		t.Errorf("不可变栈语义错误: s.Top()=%c, s2.Top()=%c", s.Top(), s2.Top())
	}
	if !s.Pop().Equal(NewStack('a')) {
		t.Error("Pop 结果错误")
	}
}
