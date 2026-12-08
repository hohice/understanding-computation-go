package ch02

import "testing"

// 原书示例：x + 2 在环境 {x: 3} 下的小步归约轨迹
func TestSmallStepExpression(t *testing.T) {
	env := Env{"x": Number{3}}
	expr := Add{Variable{"x"}, Number{2}}

	trace := RunSmallStep(expr, env)
	want := []string{"x + 2", "3 + 2", "5"}
	if len(trace) != len(want) {
		t.Fatalf("轨迹长度 = %d, 期望 %d", len(trace), len(want))
	}
	for i, e := range trace {
		if e.String() != want[i] {
			t.Errorf("第 %d 步 = %q, 期望 %q", i, e.String(), want[i])
		}
	}
}

// 小步与大步语义对同一表达式必须给出一致结果
func TestSmallStepAndBigStepAgree(t *testing.T) {
	env := Env{"x": Number{3}, "y": Number{4}}
	expr := LessThan{Add{Variable{"x"}, Multiply{Number{2}, Variable{"y"}}}, Number{12}}

	trace := RunSmallStep(expr, env)
	smallResult := trace[len(trace)-1]
	bigResult := Evaluate(expr, env)

	if smallResult != bigResult {
		t.Errorf("小步 = %v, 大步 = %v, 不一致", smallResult, bigResult)
	}
}

// 原书经典示例：while (x < 5) { x = x * 3 }
func TestWhileLoop(t *testing.T) {
	program := Sequence{
		Assign{"x", Number{1}},
		While{
			LessThan{Variable{"x"}, Number{5}},
			Assign{"x", Multiply{Variable{"x"}, Number{3}}},
		},
	}

	// 大步语义
	finalEnv := EvaluateStmt(program, Env{})
	if got := finalEnv["x"].(Number).Value; got != 9 {
		t.Errorf("大步语义: x = %d, 期望 9", got)
	}

	// 小步语义：两种语义殊途同归
	trace := RunSmallStepStmt(program, Env{})
	last := trace[len(trace)-1]
	if _, done := last.Stmt.(DoNothing); !done {
		t.Errorf("小步语义: 最终语句 = %v, 期望 do-nothing", last.Stmt)
	}
	if got := last.Env["x"].(Number).Value; got != 9 {
		t.Errorf("小步语义: x = %d, 期望 9", got)
	}
}

func TestIfStatement(t *testing.T) {
	program := If{
		LessThan{Number{1}, Number{2}},
		Assign{"y", Number{10}},
		Assign{"y", Number{20}},
	}
	env := EvaluateStmt(program, Env{})
	if got := env["y"].(Number).Value; got != 10 {
		t.Errorf("y = %d, 期望 10", got)
	}
}
