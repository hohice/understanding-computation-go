// Package ch02 对应原书第 2 章「程序的含义」。
// 实现 SIMPLE 语言的两种操作语义：小步语义（small-step）与大步语义（big-step）。
package ch02

import "fmt"

// Env 是变量环境：变量名 → 已归约的值（Number 或 Boolean）。
type Env map[string]Expr

// Expr 是 SIMPLE 语言的表达式 AST。
type Expr interface {
	// Reducible 报告表达式是否还能继续归约。
	Reducible() bool
	// Reduce 在当前环境下归约一步，返回新表达式（不修改自身）。
	Reduce(Env) Expr
	fmt.Stringer
}

// ---------- 值（不可再归约） ----------

type Number struct{ Value int }

func (Number) Reducible() bool   { return false }
func (n Number) Reduce(Env) Expr { return n }
func (n Number) String() string  { return fmt.Sprintf("%d", n.Value) }

type Boolean struct{ Value bool }

func (Boolean) Reducible() bool   { return false }
func (b Boolean) Reduce(Env) Expr { return b }
func (b Boolean) String() string  { return fmt.Sprintf("%t", b.Value) }

// ---------- 可归约的表达式 ----------

type Add struct{ Left, Right Expr }

func (Add) Reducible() bool { return true }
func (a Add) Reduce(env Env) Expr {
	switch {
	case a.Left.Reducible():
		return Add{a.Left.Reduce(env), a.Right}
	case a.Right.Reducible():
		return Add{a.Left, a.Right.Reduce(env)}
	default:
		return Number{a.Left.(Number).Value + a.Right.(Number).Value}
	}
}
func (a Add) String() string { return fmt.Sprintf("%v + %v", a.Left, a.Right) }

type Multiply struct{ Left, Right Expr }

func (Multiply) Reducible() bool { return true }
func (m Multiply) Reduce(env Env) Expr {
	switch {
	case m.Left.Reducible():
		return Multiply{m.Left.Reduce(env), m.Right}
	case m.Right.Reducible():
		return Multiply{m.Left, m.Right.Reduce(env)}
	default:
		return Number{m.Left.(Number).Value * m.Right.(Number).Value}
	}
}
func (m Multiply) String() string { return fmt.Sprintf("%v * %v", m.Left, m.Right) }

type LessThan struct{ Left, Right Expr }

func (LessThan) Reducible() bool { return true }
func (lt LessThan) Reduce(env Env) Expr {
	switch {
	case lt.Left.Reducible():
		return LessThan{lt.Left.Reduce(env), lt.Right}
	case lt.Right.Reducible():
		return LessThan{lt.Left, lt.Right.Reduce(env)}
	default:
		return Boolean{lt.Left.(Number).Value < lt.Right.(Number).Value}
	}
}
func (lt LessThan) String() string { return fmt.Sprintf("%v < %v", lt.Left, lt.Right) }

type Variable struct{ Name string }

func (Variable) Reducible() bool { return true }
func (v Variable) Reduce(env Env) Expr {
	if val, ok := env[v.Name]; ok {
		return val
	}
	panic(fmt.Sprintf("未定义的变量: %s", v.Name))
}
func (v Variable) String() string { return v.Name }

// ---------- 小步语义机器 ----------

// RunSmallStep 反复归约直到不可归约，返回完整归约轨迹（含起点与终点）。
func RunSmallStep(e Expr, env Env) []Expr {
	trace := []Expr{e}
	for e.Reducible() {
		e = e.Reduce(env)
		trace = append(trace, e)
	}
	return trace
}

// ---------- 大步语义 ----------

// Evaluate 直接递归求值，一次得出最终结果。
func Evaluate(e Expr, env Env) Expr {
	switch e := e.(type) {
	case Number, Boolean:
		return e
	case Variable:
		return env[e.Name]
	case Add:
		return Number{Evaluate(e.Left, env).(Number).Value + Evaluate(e.Right, env).(Number).Value}
	case Multiply:
		return Number{Evaluate(e.Left, env).(Number).Value * Evaluate(e.Right, env).(Number).Value}
	case LessThan:
		return Boolean{Evaluate(e.Left, env).(Number).Value < Evaluate(e.Right, env).(Number).Value}
	default:
		panic(fmt.Sprintf("未知表达式: %T", e))
	}
}
