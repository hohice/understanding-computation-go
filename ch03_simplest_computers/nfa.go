package ch03

// ---------- NFA（非确定性 + 自由移动） ----------

type NFARulebook struct{ Rules []FARule }

// NextStates 返回从 states 中任一状态读出字符 c 后能到达的所有状态。
func (rb NFARulebook) NextStates(states StateSet, c rune) StateSet {
	out := StateSet{}
	for _, r := range rb.Rules {
		if states.Contains(r.State) && r.Char == c {
			out[r.NextState] = true
		}
	}
	return out
}

// FollowFreeMoves 计算 ε 闭包：沿自由移动能到达的所有状态。
func (rb NFARulebook) FollowFreeMoves(states StateSet) StateSet {
	more := rb.NextStates(states, Epsilon)
	if subsetOf(more, states) {
		return states
	}
	return rb.FollowFreeMoves(states.Union(more))
}

func subsetOf(a, b StateSet) bool {
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

type NFA struct {
	Current StateSet
	Accept  StateSet
	Book    NFARulebook
}

// CurrentWithFreeMoves 是"有效当前状态"：当前状态 ∪ ε 闭包。
func (n *NFA) effectiveCurrent() StateSet { return n.Book.FollowFreeMoves(n.Current) }

func (n *NFA) Accepting() bool {
	for s := range n.effectiveCurrent() {
		if n.Accept.Contains(s) {
			return true
		}
	}
	return false
}

func (n *NFA) ReadChar(c rune) {
	n.Current = n.Book.NextStates(n.effectiveCurrent(), c)
}

func (n *NFA) ReadString(s string) {
	for _, c := range s {
		n.ReadChar(c)
	}
}

type NFADesign struct {
	Start  int
	Accept StateSet
	Book   NFARulebook
}

func (d NFADesign) Accepts(s string) bool {
	nfa := &NFA{Current: StateSet{d.Start: true}, Accept: d.Accept, Book: d.Book}
	nfa.ReadString(s)
	return nfa.Accepting()
}

// ---------- NFA → DFA 子集构造（powerset construction） ----------

// ToDFA 把 NFA 转换为等价的 DFA：DFA 的每个状态是 NFA 状态的一个集合。
// 返回的 DFADesign 与原 NFA 接受完全相同的语言 —— 证明 NFA 不比 DFA 更强。
func (d NFADesign) ToDFA() DFADesign {
	nfa := func(set StateSet) *NFA { return &NFA{Current: set, Accept: d.Accept, Book: d.Book} }

	startSet := d.Book.FollowFreeMoves(StateSet{d.Start: true})
	sets := map[string]StateSet{startSet.key(): startSet}
	ids := map[string]int{startSet.key(): 0}
	accept := StateSet{}
	rules := []FARule{}
	queue := []StateSet{startSet}
	nextID := 1

	alphabet := map[rune]bool{}
	for _, r := range d.Book.Rules {
		if r.Char != Epsilon {
			alphabet[r.Char] = true
		}
	}

	for len(queue) > 0 {
		set := queue[0]
		queue = queue[1:]
		if nfa(set).Accepting() {
			accept[ids[set.key()]] = true
		}
		for c := range alphabet {
			target := d.Book.FollowFreeMoves(d.Book.NextStates(set, c))
			k := target.key()
			if _, seen := sets[k]; !seen {
				sets[k] = target
				ids[k] = nextID
				nextID++
				queue = append(queue, target)
			}
			rules = append(rules, FARule{ids[set.key()], c, ids[k]})
		}
	}

	return DFADesign{Start: 0, Accept: accept, Book: DFARulebook{rules}}
}
