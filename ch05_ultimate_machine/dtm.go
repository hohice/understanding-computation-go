// Package ch05 对应原书第 5 章「终极机器」。
// 实现确定型图灵机（DTM）：一条无限纸带 + 一个读写头 + 有限状态规则表。
// 纸带既能读也能写、读写头可以双向移动 —— 这就是"通用计算"的全部所需。
package ch05

import "strings"

// Direction 是读写头移动方向。
type Direction int

const (
	Left  Direction = -1
	Right Direction = 1
)

// Tape 是图灵机的纸带：左半（逆序存储，队首即读写头左侧格）、当前格、右半、空白符。
type Tape struct {
	Left   []rune // 读写头左边，离读写头最近的在末尾
	Middle rune   // 读写头正下方的字符
	Right  []rune // 读写头右边，离读写头最近的在开头
	Blank  rune   // 空白字符
}

func NewTape(input string, blank rune) Tape {
	chars := []rune(input)
	t := Tape{Left: []rune{}, Right: []rune{}, Blank: blank}
	if len(chars) == 0 {
		t.Middle = blank
	} else {
		t.Middle = chars[0]
		t.Right = chars[1:]
	}
	return t
}

func (t Tape) Write(c rune) Tape {
	return Tape{append([]rune{}, t.Left...), c, append([]rune{}, t.Right...), t.Blank}
}

func (t Tape) MoveHeadLeft() Tape {
	left := append([]rune{}, t.Left...)
	right := append([]rune{t.Middle}, t.Right...)
	middle := t.Blank
	if len(left) > 0 {
		middle = left[len(left)-1]
		left = left[:len(left)-1]
	}
	return Tape{left, middle, right, t.Blank}
}

func (t Tape) MoveHeadRight() Tape {
	left := append(append([]rune{}, t.Left...), t.Middle)
	right := append([]rune{}, t.Right...)
	middle := t.Blank
	if len(right) > 0 {
		middle = right[0]
		right = right[1:]
	}
	return Tape{left, middle, right, t.Blank}
}

func (t Tape) String() string {
	var b strings.Builder
	for i := 0; i < len(t.Left); i++ {
		b.WriteRune(t.Left[i])
	}
	b.WriteString("[")
	b.WriteRune(t.Middle)
	b.WriteString("]")
	for i := 0; i < len(t.Right); i++ {
		b.WriteRune(t.Right[i])
	}
	return b.String()
}

// ---------- 规则与格局 ----------

type TMConfiguration struct {
	State int
	Tape  Tape
}

// TMRule：在状态 State、读写头下字符为 Char 时，
// 写入 WriteChar，向 Direction 移动一格，进入 NextState。
type TMRule struct {
	State     int
	Char      rune
	NextState int
	WriteChar rune
	Direction Direction
}

func (r TMRule) AppliesTo(cfg TMConfiguration) bool {
	return r.State == cfg.State && r.Char == cfg.Tape.Middle
}

func (r TMRule) Follow(cfg TMConfiguration) TMConfiguration {
	tape := cfg.Tape.Write(r.WriteChar)
	if r.Direction == Left {
		tape = tape.MoveHeadLeft()
	} else {
		tape = tape.MoveHeadRight()
	}
	return TMConfiguration{r.NextState, tape}
}

type DTMRulebook struct{ Rules []TMRule }

func (rb DTMRulebook) NextConfiguration(cfg TMConfiguration) (TMConfiguration, bool) {
	for _, r := range rb.Rules {
		if r.AppliesTo(cfg) {
			return r.Follow(cfg), true
		}
	}
	return cfg, false // 无规则可用 → 停机（stuck）
}

// ---------- DTM ----------

type DTM struct {
	Current TMConfiguration
	Accept  map[int]bool
	Book    DTMRulebook
	Stuck   bool
}

func (d *DTM) Accepting() bool { return d.Accept[d.Current.State] }

func (d *DTM) Step() {
	next, ok := d.Book.NextConfiguration(d.Current)
	if !ok {
		d.Stuck = true
		return
	}
	d.Current = next
}

// Run 运行直到进入接受态或卡住；maxSteps 防止永不停机时测试挂死。
func (d *DTM) Run(maxSteps int) {
	for i := 0; i < maxSteps && !d.Accepting() && !d.Stuck; i++ {
		d.Step()
	}
}
