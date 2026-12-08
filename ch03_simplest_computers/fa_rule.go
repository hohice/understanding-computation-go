// Package ch03 对应原书第 3 章「最简单的计算机」。
// 实现 DFA、NFA（含自由移动）、NFA→DFA 子集构造，以及正则表达式到 NFA 的 Thompson 构造。
package ch03

import (
	"sort"
	"strconv"
	"strings"
)

// Epsilon 表示自由移动（不消耗输入字符的规则）。
const Epsilon rune = 0

// StateSet 是状态集合（NFA 的"当前状态"天然是一个集合）。
type StateSet map[int]bool

func (s StateSet) Contains(state int) bool { return s[state] }

func (s StateSet) Union(other StateSet) StateSet {
	out := StateSet{}
	for k := range s {
		out[k] = true
	}
	for k := range other {
		out[k] = true
	}
	return out
}

// key 生成集合的规范化字符串，用于子集构造时作为 map 键。
func (s StateSet) key() string {
	keys := []int{}
	for k := range s {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = strconv.Itoa(k)
	}
	return strings.Join(parts, ",")
}

// FARule 是一条有限自动机规则：在状态 State 读到字符 Char 时转移到 NextState。
type FARule struct {
	State     int
	Char      rune
	NextState int
}

func (r FARule) AppliesTo(state int, c rune) bool {
	return r.State == state && r.Char == c
}
