# 第 3 章：最简单的计算机

> 对应原书 *Chapter 3: The Simplest Computers*

## 核心知识点

1. **确定性有限自动机（DFA）**：只有有限个状态、无内存的机器。对每个（状态, 字符）
   组合恰好有一条规则。能识别**正则语言**（如"以 b 结尾"），但不能计数（如 aⁿbⁿ）。
2. **非确定性有限自动机（NFA）**：一个（状态, 字符）可对应多个后继状态，机器仿佛
   "同时处于多个状态"。模拟时当前状态是**集合** → `NFA.Current StateSet`。
3. **自由移动（free move / ε 转移）**：不消耗输入字符就能转移。模拟关键是先算
   **ε 闭包**（`FollowFreeMoves`），再读字符。
4. **NFA 不比 DFA 强**：子集构造（powerset construction）把 NFA 的每个"状态集合"
   变成 DFA 的一个状态 → `ToDFA`。测试逐输入验证两者等价。
5. **正则表达式 = 有限自动机**：Thompson 构造把 `Empty/Literal/Concatenate/Choose/Repeat`
   五种模式逐一编译成 NFA 片段，再用 ε 转移粘合 → `regex.go`。
   这就是"正则表达式只能描述正则语言"的构造性证明。
6. **Go 实现要点**：
   - Ruby 用 `Set`，Go 用 `map[int]bool`（`StateSet`）。
   - 原书用字符 `nil` 表示自由移动，Go 用常量 `Epsilon = rune(0)`。
   - Thompson 构造的状态编号用 `stateGen` 统一分配，避免片段间冲突。

## 代码与书中类名对照

| 原书 Ruby | 本目录 Go |
| --- | --- |
| `FARule` | `FARule`（`fa_rule.go`） |
| `DFA` / `DFARulebook` / `DFADesign` | 同名（`dfa.go`） |
| `NFA` / `NFARulebook` / `NFADesign` | 同名（`nfa.go`） |
| `NFASimulation` | `NFADesign.ToDFA`（`nfa.go`） |
| `Empty/Literal/Concatenate/Choose/Repeat` | 同名 struct，实现 `Pattern` 接口（`regex.go`） |

## 运行

```bash
go test -v ./ch03_simplest_computers/
```
