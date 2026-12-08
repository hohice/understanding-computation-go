# 第 6 章：从零开始编程

> 对应原书 *Chapter 6: Programming with Nothing*

## 核心知识点

1. **Lambda 演算只有三个语法构造**：变量、抽象（λx. body）、应用（f x）。
   没有数、没有布尔、没有循环、没有递归 —— 本章证明这些全都能"造"出来。
2. **邱奇编码**：用"行为"定义数据。
   - 布尔：`TRUE = λx.λy. x`，`FALSE = λx.λy. y` —— 布尔值就是"二选一"这个行为本身。
   - 数：`n = λf.λx. fⁿ(x)` —— 数 n 就是"把 f 重复 n 次"这个行为本身。
   - 序对：`PAIR = λx.λy.λf. f x y`，配合 `LEFT/RIGHT` 取出分量。
3. **算术**：`ADD`、`MULTIPLY` 直接操作"f 的重复次数"；
   减法最精妙 —— 没有"撤销"，就用 `SLIDE` 序对 `(n, n+1) → (n+1, n+2)` 滑 n 次取左值得到 n-1。
4. **递归与 Z 组合子**：lambda 演算里函数没有名字，无法自我引用。
   用 `Z = λf.(λx. f(λv. x x v))(λx. f(λv. x x v))` 实现不动点 → 递归。
   Go 和 Ruby 都是**严格求值**语言，所以用 Z 而不是 Y（Y 组合子在严格语言里会无限展开）。
5. **严格求值下的"惰性"技巧**：`IF` 的递归分支必须包一层 thunk（`func(v LC) LC {...}`，
   即 η 展开）延迟求值，否则递归会立刻爆栈。书中 Ruby 用 `-> x { ... }`，Go 同理。
6. **结论**：lambda 演算与图灵机等价（邱奇-图灵论题）。
   任何你能在 Go 里写的程序，理论上都能只用函数写出来。

## 代码导览（`lambda.go`）

| 书中概念 | Go 实现 |
| --- | --- |
| proc/lambda | `type LC func(LC) LC`（函数是一等公民） |
| `TRUE/FALSE/IF/NOT/AND/OR` | 同名变量 |
| `ZERO/ONE/...`，`to_integer` | `ZERO`，`INCREMENT`，`ToInteger` |
| `ADD/MULTIPLY` | 同名 |
| `PAIR/LEFT/RIGHT/SLIDE/DECREMENT/SUBTRACT` | 同名 |
| `IS_ZERO/IS_LESS_OR_EQUAL` | 同名 |
| `Z` 组合子、`MOD` | 同名 |
| FizzBuzz | `FizzBuzzCode`（测试内，返回判定编码） |
| 阶乘 | `FACT`（测试内） |

## 运行

```bash
go test -v ./ch06_nothing/
```
