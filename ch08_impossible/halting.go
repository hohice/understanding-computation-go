// Package ch08 对应原书第 8 章「不可能的程序」。
// 停机问题：不存在一个通用程序，能对任意 (程序, 输入) 判定"会停机吗"。
// 本包用对角线论证构造一个可运行的悖论演示：
// 无论假想的停机判定器给出什么答案，我们都能构造出让它自相矛盾的程序。
package ch08

import "time"

// Program 是一个以字符串为输入、不返回值的程序。
type Program func(input string)

// Oracle 是假想的停机判定器：halts(programName, input) 报告
// 名为 programName 的程序读到 input 时是否会停机。
type Oracle func(programName, input string) bool

// registry 让程序可以通过名字引用其他程序（包括自己）——这是自指的关键。
type registry struct {
	programs map[string]Program
	oracle   Oracle
}

// Diagonal 构造对角线程序：
//
//	diagonal(input) = 如果 oracle 说 "input 程序读到自身会停机"，就死循环；否则立即停机。
//
// 现在问 oracle："diagonal 读到自己会停机吗？"
//   - 若 oracle 答"会"：diagonal(diagonal) 实际死循环 → oracle 答错。
//   - 若 oracle 答"不会"：diagonal(diagonal) 实际立即停机 → oracle 答错。
//
// 任何 oracle 都必然答错 → 通用停机判定器不存在。
func (r *registry) Diagonal(input string) {
	if r.oracle(input, input) {
		for { // 故意永不停机
			time.Sleep(time.Millisecond)
		}
	}
}

// GroundTruth 用"在超时内跑完"来近似观测一个程序的真实停机行为。
// 它不是判定器（超时不代表永不停机），但足以验证对角线悖论：
// oracle 的断言与对角线程序的实际行为必然相反。
func (r *registry) GroundTruth(name, input string, timeout time.Duration) (halted bool) {
	done := make(chan struct{})
	go func() {
		r.programs[name](input)
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}

// Demonstrate 证明：无论 oracle 怎么回答 "diagonal(diagonal) 会停机吗"，
// 对角线程序的实际行为都与之相反。
func Demonstrate(oracleAnswers bool) (oracleSaid, actuallyHalted bool) {
	r := &registry{programs: map[string]Program{}}
	r.oracle = func(_, _ string) bool { return oracleAnswers }
	r.programs["diagonal"] = r.Diagonal

	oracleSaid = oracleAnswers
	actuallyHalted = r.GroundTruth("diagonal", "diagonal", 200*time.Millisecond)
	return oracleSaid, actuallyHalted
}
