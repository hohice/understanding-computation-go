# Understanding Computation（Go 版）

Tom Stuart《Understanding Computation》（中文版《计算的本质》）原书使用 Ruby 演示
计算理论的核心概念。本项目将书中的演示代码改写为**现代 Go（1.21+）**，并按章节
组织「核心知识点 + 可运行代码 + 测试」。

## 章节导览

| 章节 | 目录 | 核心主题 |
| --- | --- | --- |
| 第 1 章 | —（见本文） | Ruby 背景知识 → Go 差异速览 |
| 第 2 章 | `ch02_meaning/` | 程序的含义：小步语义 / 大步语义（SIMPLE 语言解释器） |
| 第 3 章 | `ch03_simplest_computers/` | 有限自动机：DFA、NFA（含自由移动）、NFA→DFA 子集构造、正则表达式引擎 |
| 第 4 章 | `ch04_just_add_power/` | 下推自动机：DPDA、NPDA（栈 = 外加存储） |
| 第 5 章 | `ch05_ultimate_machine/` | 确定型图灵机：纸带、规则、通用图灵机思想 |
| 第 6 章 | `ch06_nothing/` | Lambda 演算：邱奇编码（布尔、数、序对、递归）在 Go 函数上的实现 |
| 第 7 章 | `ch07_universality/` | 通用性无处不在：标签系统（Tag System）模拟 |
| 第 8 章 | `ch08_impossible/` | 不可能的程序：停机问题的对角线证明演示 |
| 第 9 章 | `ch09_toyland/` | 玩具国编程：部分递归函数与可计算性边界（知识点导读） |

## 第 1 章速览：Ruby → Go 思维差异

原书第 1 章是 Ruby 速成，Go 版用不到，但有几个对应的思维转换值得记住：

- **鸭子类型 → 显式接口**：Ruby 里「能响应方法就行」，Go 里定义 `interface`（如本书
  的 `Expr`、`Stmt`、`Pattern`），编译期检查。
- **一切皆可变 → 值语义优先**：原书的 `Stack`、`Tape` 是原地修改；Go 版大量使用
  不可变值（`Push` 返回新栈），这让自动机的「分叉模拟」（NFA/NPDA）更干净。
- **代码块/block → 一等函数**：第 6 章的 lambda 演算在 Ruby 里用 proc，在 Go 里用
  `type LC func(LC) LC`，同样是一等公民。
- **元编程 → 显式结构**：Ruby 可以运行时改类；Go 用组合与接口表达同样的语义规则，
  更啰嗦但也更直白。

## 运行方式

```bash
# 运行全部章节的测试（每章测试即演示）
go test ./...

# 查看某一章的详细演示输出
go test -v ./ch03_simplest_computers/
```

## 原书对照

原书 Ruby 代码仓库：<https://github.com/tomstuart/computationbook>。
本项目的文件命名与结构尽量与书中的类名对应（如 `FARule`、`DFARulebook`、
`PDARule`、`TMRule`），方便对照阅读。
