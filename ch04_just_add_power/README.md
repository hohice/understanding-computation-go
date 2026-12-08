# 第 4 章：增加计算能力

> 对应原书 *Chapter 4: Just Add Power*

## 核心知识点

1. **有限自动机的根本局限**：没有外部存储，只能记住有限多种情况 —— 无法计数，
   所以识别不了平衡括号（需要记住未闭合的 `(` 数量）。
2. **下推自动机（PDA）= 有限自动机 + 栈**。栈是"后进先出"的无界存储，
   这刚好够识别**上下文无关语言**（括号匹配、回文、程序语言的语法结构）。
3. **DPDA**：每个（状态, 输入字符, 栈顶）组合至多一条规则。`dpda_npda.go` 的
   `DPDARulebook` + `DPDA`/`DPDADesign`，示例：平衡括号识别器。
4. **NPDA**：允许一个格局分叉成多个后继格局。回文识别的关键思路是
   **非确定地"猜"中点** —— 每读一个字符都同时走"压栈"和"开始弹栈比较"两条路。
   模拟时当前格局是一个**集合**（`NPDA.Currents`）。
5. **NPDA 比 DPDA 强**（与 NFA/DFA 不同！）：回文语言没有任何 DPDA 能识别。
   这就是"确定性下推自动机 ≠ 非确定下推自动机"的著名结论。
6. **自由移动**：规则不消耗输入字符也能执行；DPDA 贪婪执行，NPDA 做 ε 闭包。
7. **Go 实现要点**：
   - `Stack` 是**不可变值类型**（`Push`/`Pop` 返回新栈）—— Ruby 版要手动 `dup`，
     Go 的值语义让 NPDA 分支互不干扰，更不易出错。
   - 栈底哨兵字符 `$` 与书中一致，用于检测"栈空"。

## 代码与书中类名对照

| 原书 Ruby | 本目录 Go |
| --- | --- |
| `Stack` | `Stack`（`pda.go`，不可变版本） |
| `PDAConfiguration` / `PDARule` | 同名（`pda.go`） |
| `DPDARulebook` / `DPDA` / `DPDADesign` | 同名（`dpda_npda.go`） |
| `NPDARulebook` / `NPDA` / `NPDADesign` | 同名（`dpda_npda.go`） |

## 运行

```bash
go test -v ./ch04_just_add_power/
```
