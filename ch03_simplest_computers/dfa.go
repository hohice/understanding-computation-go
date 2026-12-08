package ch03

// ---------- DFA ----------

type DFARulebook struct{ Rules []FARule }

func (rb DFARulebook) NextState(state int, c rune) int {
	for _, r := range rb.Rules {
		if r.AppliesTo(state, c) {
			return r.NextState
		}
	}
	panic("DFA 规则不完整：没有匹配的规则（原书用 stuck 状态表示）")
}

type DFA struct {
	Current int
	Accept  StateSet
	Book    DFARulebook
}

func (d *DFA) Accepting() bool { return d.Accept.Contains(d.Current) }

func (d *DFA) ReadChar(c rune) { d.Current = d.Book.NextState(d.Current, c) }

func (d *DFA) ReadString(s string) {
	for _, c := range s {
		d.ReadChar(c)
	}
}

// DFADesign 封装"从固定初态出发反复接受字符串"的用法。
type DFADesign struct {
	Start  int
	Accept StateSet
	Book   DFARulebook
}

func (d DFADesign) Accepts(s string) bool {
	dfa := &DFA{Current: d.Start, Accept: d.Accept, Book: d.Book}
	dfa.ReadString(s)
	return dfa.Accepting()
}
