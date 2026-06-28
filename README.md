# 《用 Ginkgo+Gomega 实现 AI 驱动的自动化测试》

**时长**：60 分钟 | **目标**：听完就能上手，阅读完本文档就能开始写你的第一条用例

---

## 📋 演讲大纲速览

```
第一部分：Why — 为什么要测试 & 为何引入这个框架？（8 分钟）
├── 1.1 为什么需要做自动化测试？
├── 1.2 为什么选 Ginkgo 而不是其他？
└── 1.3 人搭框架，AI 生成用例

第二部分：What — Ginkgo 核心骨架 + 三件套（15 分钟）
├── 2.1 核心骨架：四种块与嵌套执行顺序 ⭐
├── 2.2 数据驱动：DescribeTable + Entry ⭐
├── 2.3 断言：Gomega — 会说话的错误信息
└── 2.4 标签机制：Label — 按需运行，不陪跑

第三部分：How — 动手运行配套案例（15 分钟） 🔥
└── test1~test5 五个配套案例

第四部分：Production — 落地方案（12 分钟）
├── 后端同学最常问的 5 个问题
├── 4.1 推荐分层架构
├── 4.2 自定义匹配器
├── 4.3 CI 集成
├── 4.4 AI Prompt 模板
├── 4.5 项目实战
└── 4.6 终极愿景：后端测试共用契约，全自动闭环

第五部分：进阶 — 用 Claude Code 加速
├── 5.1 Skill Command：一键生成测试
├── 5.2 Sub-agent：并行回归验证
└── 5.3 日常提交流程闭环

第六部分：附录
```

---

> 📘 **演讲者备注**：常见问题预答、时长分配等内容已移至 [SPEAKER_NOTES.md](./SPEAKER_NOTES.md)，仅供演讲者参考。

## 第一部分：Why — 为什么要测试 & 为何引入这个框架 ?（8 分钟）

### 1.1 为什么需要做自动化测试？

| 痛点 | 场景                                                     | 一句话 |
|------|--------------------------------------------------------|--------|
| **蝴蝶效应** | 改了一个字段名主流程通过就上线，第二天报表导出挂了——两个看似无关的功能藏着一条运行时依赖。         | 没有测试兜底，每一次重构都是在赌运气。 |
| **前置基建** | 测权限需要：建用户→配角色→绑权限→造数据→才到验证那一步。15 分钟准备，30 秒验证。          | 手工测试 90% 的时间花在了"准备条件"上，而不是"验证逻辑"。 |
| **漏测死局** | "全量回归要 2 小时，我只跑了改动的部分。"上线后改动没问题，副作用把没人跑的模块炸了。          | 漏测不是因为不认真，是因为手工全量回归不可持续。 |
| **冒烟测试** | 对着用例清单一条条核对，登录→建用户→配角色→审批→确认状态。1 小时过 20 条。             | 同样的步骤人做 10 次，第 8 次和第 1 次的专注度完全不同。 |
| **回归测试** | "今晚发版，大家留一下跑回归。"然后全员打开系统 一条条过。用 3 小时 低效的人工测试来保障系统的可靠性。 | 与其让人当手动测试机器，不如写成代码让机器替你跑。 |

**破局**

| 痛点         | Ginkgo + Gomega 怎么破                         |
|------------|---------------------------------------------|
| 重构引起蝴蝶效应   | 全量自动化回归，改一行跑全量，5 分钟扼杀连锁反应                   |
| 前置基建繁重     | 造数据的逻辑写成 可以重复调用的代码，BeforeEach 每次自动执行，人手只做一次 |
| 提测盲区漏测死局   | AI + DescribeTable 穷举边界，生成人脑容易漏的用例          |
| 冒烟测试耗时 1h+ | 用例文档直接翻译成 `Entry(...)`，1 小时变 30 秒，每次发版自动跑   |
| 发版前加班回归  | CI 定时跑全量，将人工测试 换成自动化测试报告，压缩发版时间 准时下班        |

![痛点总览](./images/pain-points.jpg)

### 1.2 为什么选 Ginkgo 而不是其他？

**选型逻辑**：我们的核心需求是 **"AI 能帮忙写"**。这不是技术问题，是生产力问题。

对比 4 种方案：

| 方案 | AI 生成成功率 | 学习成本 | 适合场景 |
|------|:---:|:---:|------|
| **标准 `go test` + 表驱动** | ⭐⭐ | 低 | 单测，简单场景 |
| **apitest + jsonpath**（我们少量在用） | ⭐⭐⭐ | 中 | 简单 API 测试 |
| **Ginkgo + Gomega** ✅ | ⭐⭐⭐⭐⭐ | 中 | **AI 驱动的 API 集成测试** |
| **godog (Gherkin)** | ⭐⭐⭐⭐ | 高 | PM 可读的 BDD 场景 |

**Ginkgo 胜出的三个关键理由**：

```
1. DescribeTable + Entry — "一行就是一条用例"
   其他框架写测试是"写流程"，Ginkgo 写测试是"填表格"。
   对 AI 来说，"填表格"比"写流程"靠谱得多。
   
   对比：
   ✗ 写流程：创建请求 → 设置 header → 发请求 → 断言 code → 断言字段 → End
   ✓ 填表格：Entry("场景名", 输入参数, 期望结果)

2. Describe / Context 嵌套 — 测试结构就是业务结构
   用嵌套就能表达"在什么条件下、做什么事、期望什么结果"。
   测试代码的缩进层次就是业务逻辑树，写测试就像在画业务流程图。

3. Label 标签机制 — 按场景精准运行
   改权限代码？只跑 Label("permission") 的用例。
   不用陪跑无关测试，跑测试不再是一件需要心理建设的事。
```

![Ginkgo 三个关键优势](./images/three-reasons.jpg)

### 1.3 人搭框架，AI 生成用例

**AI 不是来取代测试的，是来消除重复劳动的。** 几个直接提效的场景：

| 场景 | 以前 | 现在 |
|------|------|------|
| **造测试数据** | 每次手动建用户→配角色→绑权限→造数据，15 分钟 | AI 根据 struct 定义生成 fixture 代码，`BeforeEach` 自动执行 |
| **冒烟测试** | 对着用例清单一条条手动点，1 小时 | 用例文档直接翻译成 `Entry(...)`，30 秒跑完，每次发版自动跑 |
| **边界枚举** | 人脑穷举 "type×isFallback=15 种组合"，漏一半 | AI 根据接口定义生成全量组合，一行一个 `Entry(...)` |
| **回归验证** | 改动代码后手动点主流程，漏了就是线上事故 | `ginkgo --label-filter="p0"` 30 秒全量回归 |
| **团队知识沉淀** | 测试步骤在 A 的脑子里，B 来接手重来一遍 | 测试用例写成 Go 代码，团队共享，谁都能跑 |

> **核心分工**：人用中文定义业务场景 → AI 生成 `Entry(...)` 用例 → 编译器做类型兜底。人出思路，AI 出体力，编译器把关。**跑测试像格式化代码一样轻——敲一条命令，只跑你改过的部分，30 秒出结果，不打断思路。**

![人搭框架 AI 生成用例](./images/human-ai-flow.jpg)

---

## 第二部分：What — Ginkgo 核心骨架 + 三件套（15 分钟）

### 2.1 一个案例看懂核心骨架

> 先看一个完整测试，再拆解四类块。看完这个例子，Ginkgo 怎么组织测试你就懂了。

```go
var _ = Describe("Bank Account", func() {

    var account *Account                              // ① 变量：Describe 内声明，每条 It 独立

    BeforeEach(func() {                               // ② 钩子块：每个 It 前自动准备数据
        account = NewAccount()
    })

    Context("存款", func() {                          // ③ Context（when）：表达业务条件
        It("存款后余额增加", func() {
            account.Deposit(50)
            Expect(account.Balance).To(Equal(150.0))
        })
    })

    Context("取款", func() {
        It("取款成功余额减少", func() {
            err := account.Withdraw(30)
            Expect(err).NotTo(HaveOccurred())
            Expect(account.Balance).To(Equal(70.0))
        })

        It("余额不足时取款失败，余额不变", func() {
            err := account.Withdraw(200)
            Expect(err).To(HaveOccurred())
            Expect(account.Balance).To(Equal(100.0))
        })
    })
})
```

**四类块各司其职**：

| 块 | 作用 | 一句话 |
|------|------|--------|
| `Describe` | 定义"测哪个功能模块" | 描述被测主体，组织代码结构 |
| `Context` / `When` | 定义"在什么条件下" | 嵌套表达业务场景/状态，条件越具体层次越深 |
| `It` | 定义"测什么场景" | 一条用例，只放断言，不负责准备数据 |
| `BeforeEach` / `AfterEach` | 定义"准备/清理什么" | 每个 `It` 前后自动执行，确保互不干扰 |

> **执行顺序**：`BeforeEach` 外层 → 内层 → `It` → `AfterEach` 内层 → 外层。外层搭环境，内层补细节。<br>
> **变量声明位置**：声明在 `Describe` 内、`BeforeEach` 中赋值，确保每个 `It` 拿到的数据互不干扰。

![四类块执行顺序](./images/block-execution.jpg)

📎 **配套案例**：[test1 — 四类块骨架](./test1/) · [test5 — AfterEach 资源清理](./test5/)

### 2.2 数据驱动：DescribeTable + Entry

> **用"填表格"替代"写流程"，场景一目了然**

Ginkgo 的 `DescribeTable` 把测试变成了**声明式数据**——函数体只写一次，后面的 `Entry` 只管填数据：

```go
var _ = Describe("Calculator", func() {

    Context("Add", func() {
        DescribeTable("计算两数之和",
            func(a, b, expected int) {
                Expect(Add(a, b)).To(Equal(expected))
            },
            Entry("正数相加", 2, 3, 5),
            Entry("含负数", -1, 1, 0),
            Entry("零加零", 0, 0, 0),
        )
    })
})
```

**三件事值得注意**：

| 特性 | 意味着什么 |
|------|-----------|
| **每一行 `Entry` 就是一条业务场景** | 不需要写 for 循环、不需要 if 分支。新增用例=加一行，改参数=改一行。 |
| **参数顺序即协议** | `Entry` 的参数顺序必须匹配测试函数的形参——编译器直接检查，顺序错了就编译不过。 |
| **零控制流** | 没有分支、没有循环。每条 Entry 纯数据，AI 只需要填参数，不需要理解控制逻辑。 |

> **核心价值**：写测试不是"写代码"，而是"定义场景"。新增场景就是加一行 `Entry(...)`，不改控制流，不改断言逻辑。

![DescribeTable 概念](./images/describe-table.jpg)

📎 **配套案例**：[test2 — DescribeTable 数据驱动 + Label 标签](./test2/)（含故意错误，可演示失败输出）

### 2.3 断言：Gomega — 会说话的错误信息

> 断言是测试的"判官"——Gomega 的判官开口说人话。

**基本断言**：

```go
Expect(resp.Code).To(Equal(0))
// 失败时说：Expected <26> to equal <0>
// 直接告诉你"期望是 0，实际是 26"，不用翻代码猜
```

**复合断言**：

```go
// 组合条件
Expect(resp.Code).To(SatisfyAny(
    Equal(0),       // 成功
    Equal(26),      // 参数错误
))

// 嵌套结构检查
Expect(resp.Data.Items).To(ContainElement(
    HaveField("Name", "E2E测试渠道-内部"),
))
```

**常用匹配器速查**：

| 匹配器 | 用途 | 示例 |
|--------|------|------|
| `Equal(v)` | 精确相等 | `Expect(code).To(Equal(0))` |
| `Not(Equal(v))` | 不等于 | `Expect(code).NotTo(Equal(0))` |
| `BeNil()` | nil 检查 | `Expect(err).To(BeNil())` |
| `HaveLen(n)` | 长度 | `Expect(list).To(HaveLen(3))` |
| `BeEmpty()` | 为空 | `Expect(list).To(BeEmpty())` |
| `ContainElement(m)` | 包含某元素 | `Expect(items).To(ContainElement(...))` |
| `HaveField(f, m)` | 字段匹配 | `Expect(item).To(HaveField("Name", "xxx"))` |
| `BeNumerically(op, v)` | 数值比较 | `Expect(total).To(BeNumerically(">", 0))` |

📎 **配套案例**：[test3 — Context 嵌套 + 嵌套钩子](./test3/)（演示内层 BeforeEach + ContainElement 匹配器）

### 2.4 标签机制：Label — 按需运行，不陪跑

> Label 是 Ginkgo 的"测试分类器"——给每条用例贴标签，按标签精准运行。

```go
var _ = Describe("渠道管理", Label("suggestion", "p0"), func() {
    It("获取渠道详情", Label("smoke"), func() { ... })
    It("获取不存在的渠道", Label("error-path"), func() { ... })
})
```

**常用场景**：

```bash
# 只跑冒烟用例（提测前快速验证）
ginkgo --label-filter="smoke" ./specs/...

# 只跑 P0 用例（CI 门禁）
ginkgo --label-filter="p0" --fail-fast ./specs/...

# 跑某个模块的 error-path（调试用）
ginkgo --label-filter="suggestion && error-path" ./specs/...

# 排除 flaky 测试
ginkgo --label-filter="!flaky" ./specs/...

# CI 中使用 go test（兼容）
go test ./specs/... -ginkgo.label-filter="p0"
```

**Label 使用建议**：

| 标签 | 用途 | 运行频率 |
|------|------|:--------:|
| `p0` / `p1` / `p2` | 用例优先级 | CI 门禁跑 p0，全量跑全部 |
| `smoke` | 冒烟用例 | 每次提测前 |
| `regression` | 回归用例 | 发版前全量 |
| `flaky` | 不稳定用例 | 单独重试，不阻塞 CI |
| `module-xxx` | 按模块分类 | 改某模块代码时只跑该模块 |

📎 **配套案例**：[test2 — Label 标签标记](./test2/) · [test4 — Eventually 异步等待](./test4/)

---

## 第三部分：How — 动手运行配套案例（15 分钟） 🔥

> 上面的概念看完有点抽象？直接跑起来感受最实在。

打开终端，进入项目目录，一条命令跑一个案例：

> 🚀 **还没搭好环境？** 参照 [QUICK_START.md](./QUICK_START.md) 完成 Ginkgo 脚手架搭建和 Hello World，5 分钟搞定环境。

| 案例 | 演示重点 | 运行命令 |
|------|---------|---------|
| [test1](./test1/) | Describe / Context / BeforeEach / It 四类块 | `ginkgo -v ./test1/` |
| [test2](./test2/) | DescribeTable 填表格 + 失败输出（含故意写错的代码） | `ginkgo -v ./test2/` |
| [test3](./test3/) | 嵌套 Context + 嵌套 BeforeEach 的分层行为 | `ginkgo -v ./test3/` |
| [test4](./test4/) | Eventually 异步等待 | `ginkgo -v ./test4/` |
| [test5](./test5/) | AfterEach 清理资源（临时文件） | `ginkgo -v ./test5/` |

建议从 `test1` 开始，按编号顺序逐个跑。每个案例先过一遍生产代码（`*_test.go` 的同级 .go 文件），再看测试代码。

**关键收获**：跑完这 5 个案例，你已经掌握了 Ginkgo 80% 的日常用法——剩下的就是根据业务场景灵活组合。

---


## 第四部分：Production — 落地方案（12 分钟）

### 后端同学最常问的 5 个问题

> demo 跑完了，回到你的项目——是不是在想：数据库怎么办？现有测试要重写吗？以下是后端同学最关心的几个实际问题，先打消顾虑，再看落地架构。

| 担忧 | 答案                                                                                                   |
|------|------------------------------------------------------------------------------------------------------|
| **数据库状态怎么管理？每次跑完数据不脏吗？** | 我们是 **seed + cleanup** 方案：每个用例定义自己的 seed 数据，跑完 cleanup 自动清理，互不污染。                     |
| **测试数据怎么造？手写 SQL 太麻烦。** | 每个测试套件在 `seed.sql` 中定义该模块共用的测试数据，单个用例的特定数据在 `BeforeEach` 中按需插入、`AfterEach` 自动清理。配合 fixture 工厂函数（`CreateTestUser(WithRole("admin"))`），避免重复写 SQL。 |
| **Ginkgo 比 go test 慢多少？** | Suite 启动多 ~40ms 开销，对集成测试可忽略。内置 `ginkgo -p` 进程级并行，多包场景反而比串行 go test 快。                                |
| **我们是 gRPC/tRPC 不是 HTTP，能用吗？** | Ginkgo 是测试框架，不绑协议。你写的 client 是什么协议它就测什么——gRPC client 发起调用，Gomega 断言响应，完全通用。                          |
| **Ginkgo 和现有 go test 能共存吗？** | 能，同一个包里混用，`go test ./...` 一条命令全跑。已有的 go test 不需要改，Ginkgo 只用在 API 集成测试等更适合的场景。纯函数单测继续用标准 go test，各取所长。 |

> **一句话**：Ginkgo 不要求你推翻现有测试体系。它是在 go test 之上的一层 DSL，用在它擅长的地方就行。

### 4.1 推荐分层架构

```
test/
├── pkg/                            # 框架层（全局共享）
│   ├── client/
│   │   ├── client.go               # API 客户端封装
│   │   ├── request.go              # Post/Get/Put/Delete
│   │   └── response.go             # 统一响应解析
│   ├── fixture/
│   │   ├── suggestion.go           # 测试夹具工厂方法
│   │   └── user.go
│   └── matcher/
│       └── biz.go                  # 业务自定义匹配器
│
├── specs/                          # 测试用例（按模块）
│   └── suggestion/
│       ├── suggestion_suite_test.go  # Ginkgo Suite 入口
│       ├── channel_test.go           # 渠道管理
│       ├── node_test.go              # 审批节点
│       └── ceo_inbox_test.go         # CEO收件箱
│
└── data/                           # 测试数据 SQL
    └── suggestion.sql
```

![测试分层架构](./images/test-architecture.jpg)

### 4.2 自定义匹配器 — 减少重复断言

核心思路：**统一响应体**（code + msg + data）封装成 `client.Response` 后，自定义匹配器可以直接在这层结构上做断言，测试代码不用每次都拆响应。

```go
// pkg/matcher/biz.go
package matcher

import (
    . "github.com/onsi/gomega"        // 使用 Gomega 的 WithTransform / Equal
    "github.com/onsi/gomega/types"
)

// HaveCode — 验证业务错误码
// 使用：Expect(resp).To(HaveCode(0))
//       Expect(resp).To(HaveCode(26))  // 参数错误
func HaveCode(expected int) types.GomegaMatcher {
    return WithTransform(func(resp *client.Response) int {
        return resp.Code
    }, Equal(expected))
}

// HaveMsg — 验证错误提示信息
// 使用：Expect(resp).To(HaveMsg("参数不能为空"))
func HaveMsg(expected string) types.GomegaMatcher {
    return WithTransform(func(resp *client.Response) string {
        return resp.Msg
    }, Equal(expected))
}
```

> 匹配器都基于 `client.Response` 做断言，底层 HTTP 细节被屏蔽了。写测试时你只需要关心业务字段，不用管状态码、header、JSON 解析。

### 4.3 CI 集成

```bash
# Makefile
.PHONY: test test-p0 test-module test-flake

# 全量运行
test:
	ginkgo -r --randomize-all --trace --show-node-events ./specs/...

# 只跑 P0（日常开发提交前）
test-p0:
	ginkgo --label-filter="p0" --fail-fast ./specs/...

# 按模块跑
test-module:
	ginkgo --label-filter="$(MODULE)" ./specs/...

# 自动重试 flaky 测试
test-flake:
	ginkgo --flake-attempts=3 ./specs/...

# 生成 JUnit 报告（CI 平台用）
test-report:
	ginkgo -r --junit-report=report.xml --json-report=report.json ./specs/...
```

### 4.4 让 AI 写出更好测试的 Prompt 模板

**模板 1：新功能生成测试用例**

```
你是一个 Go 测试工程师。基于以下 proto 接口定义，用 Ginkgo +
DescribeTable 为 <功能名> 生成测试套件。

要求：
1. 正向用例 ≥ 3 个，异常用例 ≥ 1 个
2. 边界条件覆盖（空值、最大值、重复值）
3. 每个 Entry 的名称用中文描述场景
4. 参考下面的代码风格：

<粘贴一个已有 DescribeTable 示例>

接口定义：
<粘贴 proto 或 handler 代码>
```

**模板 2：补充遗漏的测试用例**

```
分析以下 handler 的实现代码，找出未被下面已有测试覆盖的分支和边界条件。

已有测试：
<粘贴已有 DescribeTable 代码>

实现代码：
<粘贴 handler 代码>

输出格式：
- 每个未覆盖的分支，用一个新的 Entry(...) 补充
- 标注覆盖的是什么场景
```

**模板 3：为改动生成回归测试**

```
基于以下 git diff，找出受影响的 API 端点。
为每个受影响的功能点，生成一个 Ginkgo Context("xxx") 回归测试块，
用 Label("regression") 标记。

Diff：
<粘贴 git diff 输出>
```

> 以上模板也收录在 [`ai/prompts/`](./ai/prompts/) 目录下，可直接复制使用。

### 4.5 项目实战（TODO：待补充）

> 🚧 此章节预留给真实项目试点后的实践数据，分享前完成补充。

**试点计划**：选择一个中等复杂度的业务模块，用 Ginkgo 完成从 0 到 1 的 API 集成测试覆盖，记录以下数据：

| 维度 | 待填写 |
|------|--------|
| 试点模块 | xxx 模块（如用户管理 / 权限校验 / 审批流程） |
| 编写用例数 | xx 条 |
| 发现历史遗漏问题 | xx 个（边界漏测 / 参数校验缺失 / 并发问题） |
| AI 辅助生成占比 | xx% 的用例由 AI 生成初稿 |
| AI 生成一次通过率 | xx%（无需修改直接编译通过的比例） |
| CI 单模块运行时间 | xx 秒 |
| 上线前拦截次数 | 已拦截 xx 次"不改动代码但用例红了"的情况 |

**试点过程中的关键踩坑**（分享时更有价值）：

1. 待补充：如测试数据隔离方案的选择过程
2. 待补充：如 fixture 工厂的设计演进
3. 待补充：如 CI 配置的踩坑和最终方案

> 💡 **分享建议**：这一节不用等"全做完"再补充。跑通第一个模块、拿到第一组数据就可以填进来——踩坑的过程比完美的结果更有说服力。

---

### 4.6 终极愿景：解放双手，让测试成为自动化闭环

![终极愿景](./images/ultimate-vision.jpg)

**四个目标，逐个落地：**

| # | 目标 | 现状 → 未来                                                   |
|---|------|-----------------------------------------------------------|
| 1 | **后端 + 测试共用一套契约** | proto 定义既是 API 文档也是测试输入。后端加字段，测试自动感知。                     |
| 2 | **测试场景即时更新** | 场景清单是活的 Markdown 文件，PM/测试随时增删改，不需要改 Go 代码。                |
| 3 | **自动化回炉测试用例** | proto 或场景清单变更 → CI 自动触发 → AI 重新生成 Entry → 提交新用例 PR。零人工介入。 |
| 4 | **解放双手** | 不再需要去手动执行繁琐的场景验证，不再有"漏测上线背锅"。精力放在定义场景和设计边界上，枯燥的重复执行交给机器。  |

> **自动化测试的最高形态不是"写代码测代码"，而是"人定场景，AI 写用例，机器跑全量"。写一次，跑无数次，每次更新都是自动的。**

---

## 第五部分：进阶 — 用 Claude Code 加速测试工作流

> 以下特性依赖 Claude Code 环境，非必需。如果你的团队已在用 Claude Code，这些技巧能进一步消除"写测试"这个动作本身。

### 5.1 一键生成测试（Skill Command）

把 Prompt 模板注册为自定义 Skill，以后在终端敲一行命令就能生成测试：

```bash
# 在 .claude/skills/ 下注册 gen-test 技能（参考 ai/skills/gen-test.md），内部引用 §4.4 的模板
/gen-test 为用户注册接口生成 DescribeTable 测试，覆盖空值、重复、边界
```

**效果**：不用粘贴 Prompt、不用切换窗口。AI 自动读取你的接口定义，按模板生成 Entry，跑一遍编译验证，完成后可直接 `/commit` 提交。

**适合场景**：新接口写完 handler 后，顺手敲一条命令生成测试套件。

### 5.2 并行回归验证（Sub-agent）

改动涉及多个模块时，让 AI 自动拆解任务、并行验证：

```bash
# AI 分析 git diff → 找出受影响 API → 为每个端点派一个 agent 生成回归测试
/code-review --level high
```

**背后逻辑**：
- 主 agent 分析改动范围，拆出 N 个受影响端点
- 每个端点分配一个 sub-agent 并行生成回归测试
- 全部跑完后汇总报告：哪些端点覆盖了、哪些遗漏

**效果**：改了一个核心函数，10 分钟后收到 5 个端点的回归测试 PR，CI 全绿。

**适合场景**：重构核心逻辑后，快速验证影响面。

### 5.3 日常提交流程闭环

```bash
# 一条命令走完全部流程
1. 改完 handler 代码
2. /gen-test 生成测试用例           # Skill 调用
3. ginkgo run ./specs/...          # 本地验证
4. /commit                          # 自动生成 commit message 并提交
```

> **核心理念**：写测试不应该是一个需要单独安排的任务。它应该是"改完代码 → 敲一条命令 → 测试就生成了"的自然环节。Skill 和 Sub-agent 消除了最后那点摩擦。

## 第六部分：附录

### A. 预习材料（分享前 5 分钟可看完）

- [QUICK_START.md](./QUICK_START.md) — 环境搭建 & Hello World（**推荐先跑这个**）
- [Ginkgo 官方 Quick Start](https://onsi.github.io/ginkgo/#getting-started)

### B. 会后可拿走的资料

| 资料 | 形式 |
|------|------|
| 快速入门指南 | [QUICK_START.md](./QUICK_START.md) |
| 改造后的示例 repo | `ginkgo-tutorial/example/` |
| AI Prompt 模板 | 本文档 4.4 节 · [`ai/prompts/`](./ai/prompts/) |
| Claude Code Skill 定义 | [`ai/skills/gen-test.md`](./ai/skills/gen-test.md) |
| 配套案例源码 | [test1](./test1/) ~ [test5](./test5/) |
| Gomega 匹配器速查表 | 本文档 2.3 节 |

### C. 依赖安装

```bash
go get github.com/onsi/ginkgo/v2/ginkgo
go get github.com/onsi/gomega
```

### D. 配套案例索引

| 目录 | 核心概念 | 文档章节 | 运行命令 |
|------|---------|---------|---------|
| [test1](./test1/) | 四类块骨架：Describe + Context + BeforeEach + It | §2.1 | `ginkgo -v ./test1/` |
| [test2](./test2/) | DescribeTable 数据驱动 + Label 标签（含故意错误） | §2.2 / §2.4 | `ginkgo -v ./test2/` |
| [test3](./test3/) | Context 嵌套 + 内层 BeforeEach + ContainElement | §2.1 嵌套 / §2.3 | `ginkgo -v ./test3/` |
| [test4](./test4/) | Eventually 异步等待 | §2.4 附录 | `ginkgo -v ./test4/` |
| [test5](./test5/) | AfterEach 资源清理（临时文件） | §2.1 钩子块 | `ginkgo -v ./test5/` |

### E. 实用链接汇总

| 资源 | 链接 |
|------|------|
| Ginkgo 官方文档 | [onsi.github.io/ginkgo](https://onsi.github.io/ginkgo) |
| Gomega 官方文档 | [onsi.github.io/gomega](https://onsi.github.io/gomega) |
| Ginkgo JetBrains 插件 | [plugins.jetbrains.com/plugin/17554](https://plugins.jetbrains.com/plugin/17554-ginkgo/versions/stable) |
| Ginkgo GitHub | [github.com/onsi/ginkgo](https://github.com/onsi/ginkgo) |
| Gomega GitHub | [github.com/onsi/gomega](https://github.com/onsi/gomega) |
