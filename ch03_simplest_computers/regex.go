package ch03

import "fmt"

// ---------- 正则表达式 → NFA（Thompson 构造） ----------

// Pattern 是正则表达式的 AST。书中证明：任何正则表达式都能编译成 NFA。
type Pattern interface {
	// ToNFADesign 用 Thompson 构造把模式编译成等价的 NFA。
	ToNFADesign() NFADesign
	Matches(string) bool
	fmt.Stringer
	// build 是内部递归构造入口，g 负责分配不冲突的状态编号。
	build(g *stateGen) NFADesign
}

// stateGen 为每个 NFA 片段分配全新的状态编号。
type stateGen struct{ next int }

func (g *stateGen) newState() int {
	g.next++
	return g.next
}

type Empty struct{} // 匹配空字符串

func (Empty) String() string { return "ε" }
func (e Empty) build(g *stateGen) NFADesign {
	start, accept := g.newState(), g.newState()
	return NFADesign{start, StateSet{accept: true}, NFARulebook{[]FARule{{start, Epsilon, accept}}}}
}

type Literal struct{ Char rune } // 匹配单个字符

func (l Literal) String() string { return string(l.Char) }
func (l Literal) build(g *stateGen) NFADesign {
	start, accept := g.newState(), g.newState()
	return NFADesign{start, StateSet{accept: true}, NFARulebook{[]FARule{{start, l.Char, accept}}}}
}

type Concatenate struct{ First, Second Pattern } // 连接

func (c Concatenate) String() string { return c.First.String() + c.Second.String() }
func (c Concatenate) build(g *stateGen) NFADesign {
	first, second := c.First.build(g), c.Second.build(g)
	rules := append(append([]FARule{}, first.Book.Rules...), second.Book.Rules...)
	// 第一部分的每个接受态用自由移动接到第二部分的初态
	for s := range first.Accept {
		rules = append(rules, FARule{s, Epsilon, second.Start})
	}
	return NFADesign{first.Start, second.Accept, NFARulebook{rules}}
}

type Choose struct{ First, Second Pattern } // 二选一 |

func (c Choose) String() string { return "(" + c.First.String() + "|" + c.Second.String() + ")" }
func (c Choose) build(g *stateGen) NFADesign {
	first, second := c.First.build(g), c.Second.build(g)
	start := g.newState()
	rules := append(append([]FARule{}, first.Book.Rules...), second.Book.Rules...)
	rules = append(rules,
		FARule{start, Epsilon, first.Start},
		FARule{start, Epsilon, second.Start},
	)
	accept := first.Accept.Union(second.Accept)
	return NFADesign{start, accept, NFARulebook{rules}}
}

type Repeat struct{ P Pattern } // 克林闭包 *

func (r Repeat) String() string { return "(" + r.P.String() + ")*" }
func (r Repeat) build(g *stateGen) NFADesign {
	inner := r.P.build(g)
	start := g.newState()
	rules := append([]FARule{}, inner.Book.Rules...)
	// 接受态自由移动回内层初态 → 可以重复
	for s := range inner.Accept {
		rules = append(rules, FARule{s, Epsilon, inner.Start})
	}
	// 新初态直接自由移动到内层初态 → 也可以零次
	rules = append(rules, FARule{start, Epsilon, inner.Start})
	accept := inner.Accept.Union(StateSet{start: true})
	return NFADesign{start, accept, NFARulebook{rules}}
}

func (e Empty) ToNFADesign() NFADesign       { return e.build(&stateGen{}) }
func (l Literal) ToNFADesign() NFADesign     { return l.build(&stateGen{}) }
func (c Concatenate) ToNFADesign() NFADesign { return c.build(&stateGen{}) }
func (c Choose) ToNFADesign() NFADesign      { return c.build(&stateGen{}) }
func (r Repeat) ToNFADesign() NFADesign      { return r.build(&stateGen{}) }

func (e Empty) Matches(s string) bool       { return e.ToNFADesign().Accepts(s) }
func (l Literal) Matches(s string) bool     { return l.ToNFADesign().Accepts(s) }
func (c Concatenate) Matches(s string) bool { return c.ToNFADesign().Accepts(s) }
func (c Choose) Matches(s string) bool      { return c.ToNFADesign().Accepts(s) }
func (r Repeat) Matches(s string) bool      { return r.ToNFADesign().Accepts(s) }
