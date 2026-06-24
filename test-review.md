# test0 ~ test4 案例集 review

> 分析时间：2026-06-24

---

## 现有覆盖情况

| 目录 | 核心概念 | 状态 |
|------|---------|------|
| test0 | Describe + Context(when) + BeforeEach + It（四类块骨架） | ✅ 清晰 |
| test1 | DescribeTable + Entry + Label（数据驱动 + 标签机制） | ✅ 清晰，含故意错误供演示失败输出 |
| test2 | 嵌套 BeforeEach（外层初始化，内层加数据）+ ContainElement 匹配器 | ✅ 清晰 |
| test3 | Eventually 异步等待 | ✅ 已修 |
| test4 | DescribeTable（业务逻辑：满减/打折） | ✅ 清晰 |

---

## 发现的问题

### 1. test3 suite 文件名错误（已修复）

`test3/test2_suite_test.go` 是复制粘贴遗漏，函数名和 Suite 名也是 `TestTest2` / "Test2 Suite"。

**修复**：重命名为 `test3_suite_test.go`，函数名改为 `TestCartAsync`，Suite 名改为 "Cart Async Suite"。

---

## 建议改进（待决定）

### 2. 缺少 AfterEach 的演示

README §2.1 列出了 `BeforeEach / AfterEach` 作为钩子块，
但 5 个 demo **没有一个用到 `AfterEach`**。

对于需要清理资源的场景（关闭数据库连接、删除测试数据等），
这是个重要的模式，建议补充。

**建议**：test4 目前是 DescribeTable 演示，与 test1 功能重叠。
可以将 test4 改为 **AfterEach + 资源清理** 的例子，
例如创建一个需要清理资源的场景（如临时文件、数据库记录）。

### 3. 叙事线有重叠，缺少渐进感

现在的顺序 test0 → 1 → 2 → 3 → 4 是平铺的：

- test1 和 test4 都在讲 DescribeTable
- test1 和 test2 都在讲 Context 嵌套

建议的递进关系：

| 顺序 | 目录 | 概念 | 为什么放在这里 |
|------|------|------|--------------|
| 1 | test0 | 四类块（骨架） | 先看到完整的测试长什么样 |
| 2 | test1 | DescribeTable 数据驱动 | 去掉控制流，填表格 |
| 3 | test2 | Context 嵌套 + 嵌套钩子 | 条件嵌套、钩子分层 |
| 4 | test3 | 异步（Eventually） | 处理真实世界的异步场景 |
| 5 | test4 | AfterEach + 资源清理 | 有创建就有销毁 |

### 4. package 风格不统一

| 目录 | package 声明 | 风格 |
|------|-------------|------|
| test0 | `package test0_test` | 外部测试包 |
| test1 | `package test1` | 内部测试包 |
| test2 | `package test2` | 内部测试包 |
| test3 | `package test3_test` | 外部测试包 |
| test4 | `package test4` | 内部测试包 |

新手看到混用会疑惑。建议统一为 `package X_test`（外部测试包，强制通过公共 API 测试，更符合最佳实践），或统一为 `package X`（内部测试包，可以访问私有成员，更简单）。
