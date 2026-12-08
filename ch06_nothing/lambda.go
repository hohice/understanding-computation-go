// Package ch06 对应原书第 6 章「从零开始编程」。
// Lambda 演算只有三样东西：变量、函数定义、函数调用。
// 本章证明：仅这三样就足以编码出布尔值、整数、序对乃至递归 —— 邱奇-图灵论题的另一半。
//
// Go 实现：一个邱奇项就是一个 Go 函数值 type LC func(LC) LC。
package ch06

// LC 是一个 lambda 演算项：接受一个项，返回一个项。
type LC func(LC) LC

// ---------- 布尔 ----------

var (
	TRUE  LC = func(x LC) LC { return func(y LC) LC { return x } }
	FALSE LC = func(x LC) LC { return func(y LC) LC { return y } }
)

// IF = λb.λx.λy. b x y
func IF(b, x, y LC) LC { return b(x)(y) }

var (
	NOT LC = func(b LC) LC { return b(FALSE)(TRUE) }
	AND LC = func(a LC) LC { return func(b LC) LC { return a(b)(FALSE) } }
	OR  LC = func(a LC) LC { return func(b LC) LC { return a(TRUE)(b) } }
)

// ToBoolean 把邱奇布尔翻译成 Go 布尔：
// b(非nil)(nil) —— TRUE 返回第一个参数，FALSE 返回第二个。
func ToBoolean(b LC) bool {
	marker := LC(func(x LC) LC { return x })
	return b(marker)(nil) != nil
}

// ---------- 邱奇数 ----------
// n = λf.λx. fⁿ(x)：数 n 是"把 f 作用 n 次"这件事本身。

var ZERO LC = func(f LC) LC { return func(x LC) LC { return x } }

// INCREMENT = λn.λf.λx. f (n f x)
var INCREMENT LC = func(n LC) LC {
	return func(f LC) LC {
		return func(x LC) LC {
			return f(n(f)(x))
		}
	}
}

func ToInteger(n LC) int {
	count := 0
	inc := LC(func(x LC) LC { count++; return x })
	n(inc)(nil)
	return count
}

var (
	ADD LC = func(m LC) LC {
		return func(n LC) LC {
			return func(f LC) LC {
				return func(x LC) LC { return m(f)(n(f)(x)) }
			}
		}
	}
	MULTIPLY LC = func(m LC) LC {
		return func(n LC) LC {
			return func(f LC) LC { return m(n(f)) }
		}
	}
)

// ---------- 序对与减法 ----------

var (
	PAIR  LC = func(x LC) LC { return func(y LC) LC { return func(f LC) LC { return f(x)(y) } } }
	LEFT  LC = func(p LC) LC { return p(func(x LC) LC { return func(y LC) LC { return x } }) }
	RIGHT LC = func(p LC) LC { return p(func(x LC) LC { return func(y LC) LC { return y } }) }
)

// SLIDE = λp. PAIR(RIGHT p)(INCREMENT (RIGHT p))
// 从 (n, n+1) 滑到 (n+1, n+2) —— 做 n 次后取 LEFT 即得 n-1，这就是减法的关键。
var SLIDE LC = func(p LC) LC {
	return PAIR(RIGHT(p))(INCREMENT(RIGHT(p)))
}

var DECREMENT LC = func(n LC) LC {
	return LEFT(n(SLIDE)(PAIR(ZERO)(ZERO)))
}

var SUBTRACT LC = func(m LC) LC {
	return func(n LC) LC { return n(DECREMENT)(m) }
}

var IS_ZERO LC = func(n LC) LC {
	return n(func(x LC) LC { return FALSE })(TRUE)
}

// IS_LESS_OR_EQUAL = λm.λn. IS_ZERO(SUBTRACT m n)
var IS_LESS_OR_EQUAL LC = func(m LC) LC {
	return func(n LC) LC { return IS_ZERO(SUBTRACT(m)(n)) }
}

// ---------- 递归：Z 组合子 ----------
// Y 组合子要求惰性求值，Go/Ruby 都是严格求值语言，
// 所以用 Z 组合子：Z = λf. (λx. f(λv. x x v)) (λx. f(λv. x x v))
var Z LC = func(f LC) LC {
	wrap := func(x LC) LC {
		return f(func(v LC) LC { return x(x)(v) })
	}
	return wrap(wrap)
}

// MOD = Z(λf. λm. λn. IF(n <= m)(λv. f(m-n)(n)(v))(m))
// 递归分支必须包成 thunk（η 展开）延迟求值 —— Go 和 Ruby 一样是严格求值语言。
var MOD LC = Z(func(f LC) LC {
	return func(m LC) LC {
		return func(n LC) LC {
			return IF(
				IS_LESS_OR_EQUAL(n)(m),
				func(v LC) LC { return f(SUBTRACT(m)(n))(n)(v) },
				m,
			)
		}
	}
})

// Church 把 Go int 编码成邱奇数（与书中 to_integer 的逆操作，方便测试）。
func Church(n int) LC {
	return func(f LC) LC {
		return func(x LC) LC {
			for i := 0; i < n; i++ {
				x = f(x)
			}
			return x
		}
	}
}
