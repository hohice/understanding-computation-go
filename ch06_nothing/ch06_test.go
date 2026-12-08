package ch06

import "testing"

func TestBooleans(t *testing.T) {
	if !ToBoolean(TRUE) || ToBoolean(FALSE) {
		t.Error("TRUE/FALSE 翻译错误")
	}
	if !ToBoolean(AND(TRUE)(TRUE)) || ToBoolean(AND(TRUE)(FALSE)) {
		t.Error("AND 错误")
	}
	if !ToBoolean(OR(FALSE)(TRUE)) || ToBoolean(OR(FALSE)(FALSE)) {
		t.Error("OR 错误")
	}
	if ToBoolean(NOT(TRUE)) || !ToBoolean(NOT(FALSE)) {
		t.Error("NOT 错误")
	}
}

func TestChurchNumerals(t *testing.T) {
	one := INCREMENT(ZERO)
	two := INCREMENT(one)
	three := INCREMENT(two)

	if ToInteger(ZERO) != 0 || ToInteger(one) != 1 || ToInteger(two) != 2 {
		t.Error("INCREMENT 错误")
	}
	if got := ToInteger(ADD(two)(three)); got != 5 {
		t.Errorf("2 + 3 = %d, 期望 5", got)
	}
	if got := ToInteger(MULTIPLY(two)(three)); got != 6 {
		t.Errorf("2 * 3 = %d, 期望 6", got)
	}
}

func TestPairsAndSubtraction(t *testing.T) {
	p := PAIR(Church(3))(Church(5))
	if ToInteger(LEFT(p)) != 3 || ToInteger(RIGHT(p)) != 5 {
		t.Error("PAIR/LEFT/RIGHT 错误")
	}
	if got := ToInteger(DECREMENT(Church(5))); got != 4 {
		t.Errorf("DECREMENT(5) = %d, 期望 4", got)
	}
	if got := ToInteger(SUBTRACT(Church(5))(Church(3))); got != 2 {
		t.Errorf("5 - 3 = %d, 期望 2", got)
	}
	// 邱奇减法饱和到 0（没有负数）
	if got := ToInteger(SUBTRACT(Church(3))(Church(5))); got != 0 {
		t.Errorf("3 - 5 = %d, 期望 0（饱和）", got)
	}
	if !ToBoolean(IS_LESS_OR_EQUAL(Church(3))(Church(5))) ||
		ToBoolean(IS_LESS_OR_EQUAL(Church(5))(Church(3))) {
		t.Error("IS_LESS_OR_EQUAL 错误")
	}
}

// MOD 是用 Z 组合子递归定义的 —— 没有用 Go 的任何循环/递归。
func TestMod(t *testing.T) {
	for _, tc := range []struct{ m, n, want int }{
		{5, 3, 2}, {9, 3, 0}, {14, 5, 4}, {15, 15, 0}, {2, 7, 2},
	} {
		if got := ToInteger(MOD(Church(tc.m))(Church(tc.n))); got != tc.want {
			t.Errorf("%d mod %d = %d, 期望 %d", tc.m, tc.n, got, tc.want)
		}
	}
}

// 阶乘：Z(λf. λn. IF(n == 0)(1)(n * f(n-1)))
var FACT LC = Z(func(f LC) LC {
	return func(n LC) LC {
		return IF(
			IS_ZERO(n),
			Church(1),
			func(v LC) LC { return MULTIPLY(n)(f(DECREMENT(n)))(v) },
		)
	}
})

func TestFactorial(t *testing.T) {
	for _, tc := range []struct{ n, want int }{
		{0, 1}, {1, 1}, {3, 6}, {5, 120},
	} {
		if got := ToInteger(FACT(Church(tc.n))); got != tc.want {
			t.Errorf("%d! = %d, 期望 %d", tc.n, got, tc.want)
		}
	}
}

// FizzBuzz 的判定逻辑（原书还构造了字符串编码，这里返回编码 0-3 演示同样的判定）：
// 0=FizzBuzz(15 整除) 1=Fizz(3 整除) 2=Buzz(5 整除) 3=其他
func FizzBuzzCode(n LC) LC {
	return IF(IS_ZERO(MOD(n)(Church(15))),
		Church(0),
		IF(IS_ZERO(MOD(n)(Church(3))),
			Church(1),
			IF(IS_ZERO(MOD(n)(Church(5))),
				Church(2),
				Church(3))))
}

func TestFizzBuzz(t *testing.T) {
	names := []string{"FizzBuzz", "Fizz", "Buzz"}
	for _, tc := range []struct {
		n    int
		want string
	}{
		{1, "1"}, {3, "Fizz"}, {5, "Buzz"}, {15, "FizzBuzz"},
		{9, "Fizz"}, {10, "Buzz"}, {7, "7"},
	} {
		code := ToInteger(FizzBuzzCode(Church(tc.n)))
		got := itoa(tc.n)
		if code < 3 {
			got = names[code]
		}
		if got != tc.want {
			t.Errorf("FizzBuzz(%d) = %q, 期望 %q", tc.n, got, tc.want)
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	d := ""
	for n > 0 {
		d = string(rune('0'+n%10)) + d
		n /= 10
	}
	return d
}
