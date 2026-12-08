# 第 8 章：不可能的程序

> 对应原书 *Chapter 8: Impossible Programs*

## 核心知识点

1. **停机问题（Halting Problem）**：不存在一个通用算法 `halts(program, input)`，
   能对任意程序和输入正确判定"它会不会停机"。这是可计算性理论的核心否定结果。
2. **对角线证明**（`halting.go` 的 `Diagonal`）：假设存在停机判定器 `oracle`，
   构造程序 `diagonal(x)`：**"oracle 说 x(x) 停机，我就死循环；说不停机，我就停机"**。
   然后问 `oracle(diagonal, diagonal)` —— 无论回答什么，实际行为都与之相反。
   所以假设不成立。测试 `TestDiagonalContradiction_*` 用真实运行的代码演示：
   oracle 答 true → 程序实际死循环；答 false → 程序实际停机。**两种答案都被证伪**。
3. **自指是爆炸点**：对角线构造依赖"程序可以把自身当输入"（代码即数据）。
   不要用"跑一下看看"当判定器 —— 对自指程序这会导致无限嵌套模拟。
4. **莱斯定理（Rice's theorem）**：程序的任何**非平凡语义性质**都不可判定
   （"会打印 hello 吗"、"会访问数组越界吗"……都包含停机问题的影子）。
5. **工程推论**：
   - 没有完美的静态分析器 —— 工具必须在"误报"与"漏报"之间取舍；
   - 这就是为什么类型系统、模型检查都在与不可判定性做交易：
     用"表达能力受限"换"可判定"（第 9 章）。
6. **Go 实现要点**：程序注册表（`map[string]Program`）让程序能按名字引用自己，
   模拟书中 Ruby 的"字符串即代码"自指；`GroundTruth` 用 goroutine + 超时近似观测
   实际停机行为（观测 ≠ 判定）。

## 代码与书中内容对照

| 原书 Ruby | 本目录 Go |
| --- | --- |
| `def halts?(program, input)` 假想判定器 | `type Oracle` |
| `do_the_opposite` 对角线程序 | `registry.Diagonal` |
| —（书中用思想实验） | `Demonstrate`：可运行的悖论演示 |

## 运行

```bash
go test -v ./ch08_impossible/
```
