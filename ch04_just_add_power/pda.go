// Package ch04 对应原书第 4 章「增加计算能力」。
// 在有限自动机之外加一个栈：下推自动机（PDA）。
// 栈赋予了机器"无界但受限"的记忆 → 能识别括号匹配、回文等上下文无关语言。
package ch04

// Epsilon 表示不消耗输入字符的自由移动。
const Epsilon rune = 0

// Stack 是不可变栈：Push/Pop 返回新栈而非原地修改。
// 这样 NPDA 模拟分叉时各分支互不干扰（Ruby 版需要 dup，Go 值语义天然安全）。
type Stack struct{ contents []rune } // 栈顶在切片末尾

func NewStack(contents ...rune) Stack { return Stack{append([]rune{}, contents...)} }

func (s Stack) Push(c rune) Stack {
	return Stack{append(append([]rune{}, s.contents...), c)}
}

func (s Stack) Pop() Stack { return Stack{append([]rune{}, s.contents[:len(s.contents)-1]...)} }

func (s Stack) Top() rune {
	if len(s.contents) == 0 {
		panic("空栈没有栈顶元素")
	}
	return s.contents[len(s.contents)-1]
}

func (s Stack) String() string {
	out := "Stack("
	for i := len(s.contents) - 1; i >= 0; i-- {
		out += string(s.contents[i])
	}
	return out + ")"
}

func (s Stack) Equal(other Stack) bool {
	if len(s.contents) != len(other.contents) {
		return false
	}
	for i := range s.contents {
		if s.contents[i] != other.contents[i] {
			return false
		}
	}
	return true
}

// ---------- PDA 规则与格局 ----------

// PDAConfiguration 是 PDA 的一个格局：当前状态 + 当前栈。
type PDAConfiguration struct {
	State int
	Stack Stack
}

// PDARule：处于 State、输入字符为 Char（Epsilon 表示自由移动）、栈顶为 PopChar 时，
// 弹出 PopChar，依次压入 PushChars（注意压入顺序：最后一个是新栈顶），转移到 NextState。
type PDARule struct {
	State     int
	Char      rune
	NextState int
	PopChar   rune
	PushChars []rune
}

func (r PDARule) AppliesTo(cfg PDAConfiguration, c rune) bool {
	return r.State == cfg.State && r.Char == c && r.PopChar == cfg.Stack.Top()
}

func (r PDARule) Follow(cfg PDAConfiguration) PDAConfiguration {
	stack := cfg.Stack.Pop()
	// 与原书一致：PushChars 逆序压入，使 PushChars[0] 成为新栈顶
	for i := len(r.PushChars) - 1; i >= 0; i-- {
		stack = stack.Push(r.PushChars[i])
	}
	return PDAConfiguration{r.NextState, stack}
}
