// Package ch07 对应原书第 7 章「通用性无处不在」。
// 标签系统（tag system）：一种看起来简单到可笑的模型 ——
// 每步删掉字符串开头几个字符，再根据剩下的首字符在末尾追加新字符。
// 书中证明：它能模拟任何图灵机，因此是图灵完备的。
package ch07

// TagRule：首字符为 FirstChar 时，在字符串末尾追加 AppendChars。
type TagRule struct {
	FirstChar   rune
	AppendChars string
}

func (r TagRule) AppliesTo(s string) bool {
	return len(s) > 0 && []rune(s)[0] == r.FirstChar
}

type TagRulebook struct {
	DeletionNumber int // 每步从开头删除的字符数
	Rules          []TagRule
}

func (rb TagRulebook) AppliesTo(s string) bool {
	for _, r := range rb.Rules {
		if r.AppliesTo(s) {
			return true
		}
	}
	return false
}

// NextString：按规则追加，然后从开头删掉 DeletionNumber 个字符。
func (rb TagRulebook) NextString(s string) string {
	for _, r := range rb.Rules {
		if r.AppliesTo(s) {
			s = s + r.AppendChars
			break
		}
	}
	runes := []rune(s)
	if len(runes) < rb.DeletionNumber {
		return ""
	}
	return string(runes[rb.DeletionNumber:])
}

type TagSystem struct {
	Current string
	Book    TagRulebook
}

// Halts：字符串长度小于删除数（无法再删）或没有适用规则时停机。
func (t *TagSystem) Halts() bool {
	return len([]rune(t.Current)) < t.Book.DeletionNumber || !t.Book.AppliesTo(t.Current)
}

func (t *TagSystem) Step() { t.Current = t.Book.NextString(t.Current) }

// Run 运行直到停机或超过 maxSteps，返回演化轨迹。
func (t *TagSystem) Run(maxSteps int) []string {
	trace := []string{t.Current}
	for i := 0; i < maxSteps && !t.Halts(); i++ {
		t.Step()
		trace = append(trace, t.Current)
	}
	return trace
}
