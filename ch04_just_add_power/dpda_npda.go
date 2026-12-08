package ch04

import "strconv"

// ---------- DPDA（确定型下推自动机） ----------

type DPDARulebook struct{ Rules []PDARule }

// NextConfiguration 找到适用于 (cfg, c) 的唯一规则并执行；无规则则卡住。
func (rb DPDARulebook) NextConfiguration(cfg PDAConfiguration, c rune) (PDAConfiguration, bool) {
	for _, r := range rb.Rules {
		if r.AppliesTo(cfg, c) {
			return r.Follow(cfg), true
		}
	}
	return cfg, false
}

// AppliesTo 报告是否存在可用规则。
func (rb DPDARulebook) AppliesTo(cfg PDAConfiguration, c rune) bool {
	_, ok := rb.NextConfiguration(cfg, c)
	return ok
}

// FollowFreeMoves 贪婪地反复执行自由移动，直到没有自由规则可用。
// （DPDA 的确定性保证：任一格局至多一条自由移动规则适用。）
func (rb DPDARulebook) FollowFreeMoves(cfg PDAConfiguration) PDAConfiguration {
	for {
		next, ok := rb.NextConfiguration(cfg, Epsilon)
		if !ok {
			return cfg
		}
		cfg = next
	}
}

type DPDA struct {
	Current PDAConfiguration
	Accept  map[int]bool
	Book    DPDARulebook
	Stuck   bool
}

func (d *DPDA) Accepting() bool {
	return !d.Stuck && d.Accept[d.Book.FollowFreeMoves(d.Current).State]
}

func (d *DPDA) ReadChar(c rune) {
	next, ok := d.Book.NextConfiguration(d.Book.FollowFreeMoves(d.Current), c)
	if !ok {
		d.Stuck = true
		return
	}
	d.Current = next
}

func (d *DPDA) ReadString(s string) {
	for _, c := range s {
		if d.Stuck {
			return
		}
		d.ReadChar(c)
	}
}

type DPDADesign struct {
	Start      int
	BottomChar rune
	Accept     map[int]bool
	Book       DPDARulebook
}

func (d DPDADesign) Accepts(s string) bool {
	dpda := &DPDA{
		Current: PDAConfiguration{d.Start, NewStack(d.BottomChar)},
		Accept:  d.Accept,
		Book:    d.Book,
	}
	dpda.ReadString(s)
	return dpda.Accepting()
}

// ---------- NPDA（非确定型下推自动机） ----------

type NPDARulebook struct{ Rules []PDARule }

// NextConfigurations 返回所有适用规则产生的格局集合。
func (rb NPDARulebook) NextConfigurations(cfg PDAConfiguration, c rune) []PDAConfiguration {
	out := []PDAConfiguration{}
	for _, r := range rb.Rules {
		if r.AppliesTo(cfg, c) {
			out = append(out, r.Follow(cfg))
		}
	}
	return out
}

type NPDA struct {
	Currents []PDAConfiguration
	Accept   map[int]bool
	Book     NPDARulebook
}

func (n *NPDA) Accepting() bool {
	for _, cfg := range n.Currents {
		if n.Accept[cfg.State] {
			return true
		}
	}
	return false
}

func configKey(c PDAConfiguration) string {
	key := strconv.Itoa(c.State) + "|"
	for i := 0; i < len(c.Stack.contents); i++ {
		key += string(c.Stack.contents[i]) + "."
	}
	return key
}

func uniq(cfgs []PDAConfiguration) []PDAConfiguration {
	seen := map[string]bool{}
	out := []PDAConfiguration{}
	for _, c := range cfgs {
		k := configKey(c)
		if !seen[k] {
			seen[k] = true
			out = append(out, c)
		}
	}
	return out
}

// FollowFreeMoves 对每个当前格局做 ε 闭包（按格局去重，保证终止）。
func (n *NPDA) FollowFreeMoves() {
	seen := map[string]bool{}
	for _, c := range n.Currents {
		seen[configKey(c)] = true
	}
	queue := append([]PDAConfiguration{}, n.Currents...)
	for len(queue) > 0 {
		cfg := queue[0]
		queue = queue[1:]
		for _, next := range n.Book.NextConfigurations(cfg, Epsilon) {
			k := configKey(next)
			if !seen[k] {
				seen[k] = true
				n.Currents = append(n.Currents, next)
				queue = append(queue, next)
			}
		}
	}
}

func (n *NPDA) ReadChar(c rune) {
	next := []PDAConfiguration{}
	for _, cfg := range n.Currents {
		next = append(next, n.Book.NextConfigurations(cfg, c)...)
	}
	n.Currents = uniq(next)
	n.FollowFreeMoves()
}

func (n *NPDA) ReadString(s string) {
	n.FollowFreeMoves()
	for _, c := range s {
		n.ReadChar(c)
	}
}

type NPDADesign struct {
	Start      int
	BottomChar rune
	Accept     map[int]bool
	Book       NPDARulebook
}

func (d NPDADesign) Accepts(s string) bool {
	npda := &NPDA{
		Currents: []PDAConfiguration{{d.Start, NewStack(d.BottomChar)}},
		Accept:   d.Accept,
		Book:     d.Book,
	}
	npda.ReadString(s)
	return npda.Accepting()
}
