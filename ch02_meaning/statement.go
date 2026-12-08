package ch02

import "fmt"

// Stmt 是 SIMPLE 语言的语句 AST。语句归约会同时产出新语句和新环境。
type Stmt interface {
	Reducible() bool
	Reduce(Env) (Stmt, Env)
	fmt.Stringer
}

type DoNothing struct{}

func (DoNothing) Reducible() bool              { return false }
func (d DoNothing) Reduce(env Env) (Stmt, Env) { return d, env }
func (DoNothing) String() string               { return "do-nothing" }

type Assign struct {
	Name string
	Expr Expr
}

func (Assign) Reducible() bool { return true }
func (a Assign) Reduce(env Env) (Stmt, Env) {
	if a.Expr.Reducible() {
		return Assign{a.Name, a.Expr.Reduce(env)}, env
	}
	newEnv := Env{}
	for k, v := range env {
		newEnv[k] = v
	}
	newEnv[a.Name] = a.Expr
	return DoNothing{}, newEnv
}
func (a Assign) String() string { return fmt.Sprintf("%s = %v", a.Name, a.Expr) }

type If struct {
	Condition   Expr
	Consequence Stmt
	Alternative Stmt
}

func (If) Reducible() bool { return true }
func (i If) Reduce(env Env) (Stmt, Env) {
	if i.Condition.Reducible() {
		return If{i.Condition.Reduce(env), i.Consequence, i.Alternative}, env
	}
	if i.Condition.(Boolean).Value {
		return i.Consequence, env
	}
	return i.Alternative, env
}
func (i If) String() string {
	return fmt.Sprintf("if (%v) { %v } else { %v }", i.Condition, i.Consequence, i.Alternative)
}

type Sequence struct{ First, Second Stmt }

func (Sequence) Reducible() bool { return true }
func (s Sequence) Reduce(env Env) (Stmt, Env) {
	if _, done := s.First.(DoNothing); done {
		return s.Second, env
	}
	reduced, newEnv := s.First.Reduce(env)
	return Sequence{reduced, s.Second}, newEnv
}
func (s Sequence) String() string { return fmt.Sprintf("%v; %v", s.First, s.Second) }

// While 的小步语义诀窍：把 while 展开成一条 if 语句，
// 其 then 分支在序列尾部再接回同一个 while —— 归约规则本身实现了循环。
type While struct {
	Condition Expr
	Body      Stmt
}

func (While) Reducible() bool { return true }
func (w While) Reduce(env Env) (Stmt, Env) {
	return If{w.Condition, Sequence{w.Body, w}, DoNothing{}}, env
}
func (w While) String() string { return fmt.Sprintf("while (%v) { %v }", w.Condition, w.Body) }

// RunSmallStepStmt 运行语句的小步语义，返回 (语句, 环境) 的完整轨迹。
func RunSmallStepStmt(s Stmt, env Env) []struct {
	Stmt Stmt
	Env  Env
} {
	type step struct {
		Stmt Stmt
		Env  Env
	}
	trace := []step{{s, env}}
	for s.Reducible() {
		s, env = s.Reduce(env)
		trace = append(trace, step{s, env})
	}
	out := make([]struct {
		Stmt Stmt
		Env  Env
	}, len(trace))
	for i, st := range trace {
		out[i] = struct {
			Stmt Stmt
			Env  Env
		}{st.Stmt, st.Env}
	}
	return out
}

// EvaluateStmt 大步语义：直接对整个语句求值，返回最终环境。
func EvaluateStmt(s Stmt, env Env) Env {
	switch s := s.(type) {
	case DoNothing:
		return env
	case Assign:
		newEnv := Env{}
		for k, v := range env {
			newEnv[k] = v
		}
		newEnv[s.Name] = Evaluate(s.Expr, env)
		return newEnv
	case If:
		if Evaluate(s.Condition, env).(Boolean).Value {
			return EvaluateStmt(s.Consequence, env)
		}
		return EvaluateStmt(s.Alternative, env)
	case Sequence:
		return EvaluateStmt(s.Second, EvaluateStmt(s.First, env))
	case While:
		for Evaluate(s.Condition, env).(Boolean).Value {
			env = EvaluateStmt(s.Body, env)
		}
		return env
	default:
		panic(fmt.Sprintf("未知语句: %T", s))
	}
}
