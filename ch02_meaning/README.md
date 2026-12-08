# 第 2 章：程序的含义

> 对应原书 *Chapter 2: The Meaning of Programs*

## 核心知识点

1. **形式语义**：用数学手段精确描述「这段程序是什么意思」，避免自然语言的歧义。
2. **小步操作语义（small-step）**：把程序看成一个抽象机，每条规则做一次**最小归约**，
   反复迭代直到不可归约。可以观察执行的每一步轨迹 → `expression.go` 的 `Reduce` +
   `RunSmallStep`。
3. **大步操作语义（big-step）**：直接递归描述「如何从表达式一步得到最终值」，
   更简单但看不到中间过程 → `Evaluate` / `EvaluateStmt`。
4. **SIMPLE 语言**：书中构造的玩具语言，表达式有 `Number/Boolean/Add/Multiply/LessThan/Variable`，
   语句有 `DoNothing/Assign/If/Sequence/While`。
5. **`While` 的小步语义技巧**：`while` 没有自己的循环规则，而是归约成一条 `if`，
   其 then 分支末尾接回同一个 `while` —— 循环由归约规则自身展开出来（见 `statement.go`）。
6. **两种语义必须一致**：测试 `TestSmallStepAndBigStepAgree` 验证对同一表达式，
   小步迭代和大步递归得到相同结果。
7. **Go 实现要点**：
   - Ruby 的鸭子类型 → Go 的 `Expr`/`Stmt` **接口**（`Reducible/Reduce/String`）。
   - Ruby 原地改环境 → Go 版 `Assign.Reduce` **复制环境**，保持不可变。
   - 归约返回新 AST 节点而非原地修改，天然线程安全、可追溯。

## 代码与书中类名对照

| 原书 Ruby | 本目录 Go |
| --- | --- |
| `Number`, `Boolean`, `Add`, `Multiply`, `LessThan`, `Variable` | 同名 struct，实现 `Expr` 接口 |
| `DoNothing`, `Assign`, `If`, `Sequence`, `While` | 同名 struct，实现 `Stmt` 接口 |
| `Machine#run` | `RunSmallStep` / `RunSmallStepStmt` |
| `BigStep` 各子类的 `evaluate` | `Evaluate` / `EvaluateStmt` |

## 运行

```bash
go test -v ./ch02_meaning/
```
