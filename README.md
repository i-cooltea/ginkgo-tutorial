# 《用 Ginkgo+Gomega 实现 AI 驱动的自动化测试》

**时长**：60 分钟 | **目标**：听完就能上手，阅读完本文档就能开始写你的第一条用例

**适合谁**：写后端、做 API、目前还在靠手工冒烟和回归保发版的 Go 同学

---

## 📋 演讲大纲速览

```
第一部分：Why — 为什么要测试 & 为何引入这个框架？（8 分钟）
├── 1.1 痛点：手工测试的五个死局
├── 1.2 破局：人搭框架，AI 生成用例
└── 1.3 选型：为什么选 Ginkgo 而不是其他

第二部分：What — Ginkgo 核心骨架（15 分钟）
├── 2.1 四类块：Describe / Context / BeforeEach / It ⭐
├── 2.2 数据驱动：DescribeTable + Entry ⭐
├── 2.3 断言：Gomega + 自定义匹配器
└── 2.4 标签机制：Label — 按需运行

第三部分：How — 动手运行配套案例（15 分钟） 🔥
├── test1：四类块骨架
├── test2：DescribeTable + 失败输出
├── test3：嵌套 Context + BeforeEach
├── test4：Eventually 异步等待
└── test5：AfterEach 资源清理

第四部分：Production — 落地方案（12 分钟）
├── 4.1 推荐分层架构
├── 4.2 CI 集成
├── 4.3 项目实战：user_server 试点数据
└── 4.4 常见踩坑：变量串数据 / 并行抢库 / defer 泄漏

第五部分：进阶 — AI 驱动测试工作流（10 分钟）
├── 5.1 Prompt 模板：让 AI 写出更好的测试
├── 5.2 Skill Command：一键生成测试
├── 5.3 Sub-agent：并行回归验证
├── 5.4 日常提交流程闭环
├── 5.5 终极愿景：解放双手
└── 5.6 FAQ：后端同学最常问的 5 个问题

第六部分：附录
├── 预习材料 / 依赖安装 / 链接汇总
```

---

> 📘 **演讲者备注**：常见问题预答、时长分配等内容已移至 [SPEAKER_NOTES.md](./SPEAKER_NOTES.md)，仅供演讲者参考。

## 第一部分：Why — 为什么要测试 & 为何引入这个框架 ?（8 分钟）

### 1.1 为什么需要做自动化测试？

| 痛点 | 场景                                                    | 一句话 |
|------|-------------------------------------------------------|--------|
| **蝴蝶效应** | 改了一个字段名主流程通过就上线，第二天报表导出挂了——两个看似无关的功能藏着一条运行时依赖。        | 没有测试兜底，每一次重构都是在赌运气。 |
| **前置基建** | 测权限需要：建用户→配角色→绑权限→造数据→才到验证那一步。15 分钟准备，30 秒验证。         | 手工测试 90% 的时间花在了"准备条件"上，而不是"验证逻辑"。 |
| **人工执行不可靠** | 对着用例清单一条条核对，1 小时过 20 条。同样步骤做 10 次，第 8 次和第 1 次的专注度完全不同。 | 人不是测试机器，重复劳动必然失焦。 |
| **全量回归不可持续** | "今晚发版留一下跑回归"全员开机过 3 小时；嫌慢只跑改动部分，副作用把没人跑的模块漏测了。        | 跑全了加班、跑少了漏测——两难选择本质都是手工不可扩展。 |
| **反馈周期太长** | Bug 不是开发时发现，是用户投诉时才发现：用户报障→客服→PM→开发→定位→修复→发版，3 天起步。   | **测试左移**：把发现 Bug 的时机从"上线后"挪到"提交前"，反馈从天压到秒，修复成本指数级下降。 |

**破局**

| 痛点         | Ginkgo + Gomega 怎么破                                            |
|------------|----------------------------------------------------------------|
| 重构引起蝴蝶效应   | 全量自动化回归，改一行跑全量，5 分钟扼杀连锁反应                                      |
| 前置基建繁重     | 造数据的逻辑写成 可以重复调用的代码，BeforeEach 每次自动执行，人手只做一次                    |
| 人工执行失焦     | AI + DescribeTable 穷举边界，用例文档翻译成 `Entry(...)`，机器跑不会划水           |
| 全量回归 vs 漏测两难 | CI 定时跑全量，将人工测试 换成自动化测试报告，压缩发版时间 避免无效加班                         |
| 反馈周期 3 天   | 测试左移到提交测试之前：`ginkgo --label-filter="p0"` 30 秒出结果，Bug 在代码提测前就修掉 |

![痛点总览](./images/pain-points.jpg)

### 1.2 人搭框架，AI 生成用例

> 既然手工不可持续，那能不能**让 AI 替我们写测试**？答案是肯定的——但前提是：人先把框架搭好，AI 才能稳定产出。

**AI 不是来取代测试的，是来消除重复劳动的。** Ginkgo 框架本身解决了执行层（BeforeEach、DescribeTable、CI），AI 在此之上提供两个**人工做不到**的增量价值：

| 场景 | 以前 | AI 加持后 |
|------|------|------|
| **边界穷举** | 人脑穷举 "type × isFallback = 15 种组合"，漏一半 | AI 根据接口定义生成全量组合，一行一个 `Entry(...)`，编译器兜底 |
| **知识沉淀** | 测试步骤在 A 的脑子里，B 接手要重新摸一遍业务 | 中文场景描述 → AI 翻译成 Go 用例 → 团队共享一份**可执行的业务说明书** |

> **核心分工**：人用中文定义业务场景 → AI 生成 `Entry(...)` 用例 → 编译器做类型兜底。人出思路，AI 出体力，编译器把关。**跑测试像格式化代码一样轻——敲一条命令，只跑你改过的部分，30 秒出结果，不打断思路。**

![人搭框架 AI 生成用例](./images/human-ai-flow.jpg)

### 1.3 为什么选 Ginkgo 而不是其他？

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

---

## 第二部分：What — Ginkgo 核心骨架 + 三件套（15 分钟）

### 2.1 一个案例看懂核心骨架

> 先看一个完整测试，再拆解四类块。看完这个例子，Ginkgo 怎么组织测试你就懂了。

```go
var _ = Describe("Bank Account", func() {

    var account *Account                              // ① 变量：Describe 内声明，每条 It 独立

    BeforeEach(func() {                               // ② 钩子块：每个 It 前自动准备数据
        account = NewAccount(100)                     // 初始资金显式传入，避免被工厂默认值隐藏
    })

    Context("存款", func() {                          // ③ Context（when）：表达业务条件
        It("存款后余额增加", func() {
            account.Deposit(50)
            Expect(account.Balance).To(Equal(150.0))
        })
    })

    Context("取款", func() {
        // 下面两条 It 各自拿到一个全新的 account（余额 100），BeforeEach 自动重置，用例之间互不干扰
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

**进阶：自定义匹配器 — 减少重复断言**

核心思路：**统一响应体**（code + msg + data）封装成 `client.Response` 后，自定义匹配器可以直接在这层结构上做断言，测试代码不用每次都拆响应。

```go
// pkg/matcher/biz.go
package matcher

import (
    . "github.com/onsi/gomega"        // 使用 Gomega 的 WithTransform / Equal
    "github.com/onsi/gomega/types"
)

// HaveCode — 验证业务错误码
func HaveCode(expected int) types.GomegaMatcher {
    return WithTransform(func(resp *client.Response) int {
        return resp.Code
    }, Equal(expected))
}

// HaveMsg — 验证错误提示信息
func HaveMsg(expected string) types.GomegaMatcher {
    return WithTransform(func(resp *client.Response) string {
        return resp.Msg
    }, Equal(expected))
}
```

**应用代码**：

```go
// specs/suggestion/channel_test.go
var _ = Describe("渠道管理", Label("module-suggestion"), func() {

    Context("创建渠道", func() {
        It("参数缺失时返回 26 错误码", Label("p1"), func() {
            resp := client.Post("/api/channel", map[string]any{}) // 空参数

            Expect(resp).To(HaveCode(26))                  // ✅ 一行断言错误码
            Expect(resp).To(HaveMsg("参数不能为空"))         // ✅ 一行断言错误提示
        })

        It("正常创建成功", Label("p0"), func() {
            resp := client.Post("/api/channel", validPayload)

            Expect(resp).To(HaveCode(0))
            Expect(resp.Data).To(HaveField("Name", "测试渠道"))
        })
    })
})
```

> 匹配器都基于 `client.Response` 做断言，底层 HTTP 细节被屏蔽了。写测试时你只需要关心业务字段，不用管状态码、header、JSON 解析。**业务匹配器是 Gomega 的精髓——把"如何断言"沉淀成团队共享词汇，测试代码读起来像业务规则。**

📎 **配套案例**：[test3 — Context 嵌套 + 嵌套钩子](./test3/)（演示内层 BeforeEach + ContainElement 匹配器）

### 2.4 标签机制：Label — 按需运行，不陪跑

![人搭框架 AI 生成用例](./images/label-filter.jpg)

> Label 是 Ginkgo 的"测试分类器"——给每条用例贴标签，按标签精准运行。

```go
var _ = Describe("渠道管理", Label("module-suggestion", "p0"), func() {
    It("获取渠道详情", Label("p0"), func() { ... })
    It("获取不存在的渠道", Label("p2"), func() { ... })
})
```

**常用场景**：

```bash
# 只跑 P0 用例（PR CI 门禁）
ginkgo --label-filter="p0" --fail-fast ./specs/...

# 跑 P0 + P1（合并主干前）
ginkgo --label-filter="p0,p1" ./specs/...

# 跑某个模块的全部用例（调试用）
ginkgo --label-filter="module-suggestion" ./specs/...

# 排除 flaky 测试
ginkgo --label-filter="!flaky" ./specs/...

# CI 中使用 go test（兼容）
go test ./specs/... -ginkgo.label-filter="p0"
```

**Label 使用建议**：只用两个正交维度，避免认知负担。

| 标签 | 含义 | 运行时机 |
|------|------|:--------:|
| `p0` | 服务级核心，挂了就不可用（登录、支付、鉴权、核心 CRUD） | PR 必跑，0 容忍 flaky |
| `p1` | 主要功能，挂了影响主流程但可降级 | 合并主干前必跑 |
| `p2` | 边缘场景、异常分支、边界值 | 发版前 / 夜间全量 |
| `flaky` | 不稳定用例（临时绷带，需挂 issue 限期修） | 单独重试，不阻塞 CI |
| `module-xxx` | 按代码模块归属分类 | 改某模块时只跑该模块 |

> 💡 **两个维度怎么理解**：`p0/p1/p2` 表达"重要性 → 决定什么时候跑"；`flaky` / `module-xxx` 表达"状态/归属 → 决定怎么跑"。两套维度正交，每条用例最多打 1 个优先级 + 0~N 个辅助标签。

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

![终极愿景](./images/roadmap.jpg)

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

### 4.2 CI 集成

```bash
# Makefile
.PHONY: test test-p0 test-module

# 全量运行
test:
	ginkgo -r --randomize-all --trace --show-node-events ./specs/...

# 只跑 P0（日常开发提交前）
test-p0:
	ginkgo --label-filter="p0" --fail-fast ./specs/...

# 按模块跑
test-module:
	ginkgo --label-filter="$(MODULE)" ./specs/...

# 生成 JUnit 报告（CI 平台用）
test-report:
	ginkgo -r --junit-report=report.xml --json-report=report.json ./specs/...
```

### 4.3 项目实战：user_server 试点数据

> 🎯 **试点模块**：`user_server/test/specs/` 下的 `channel`（渠道管理）+ `suggestion`（意见反馈）两个模块。从 0 到 1 完成 API 集成测试覆盖。

**试点数据**：

| 维度 | 实际数据 |
|------|--------|
| 覆盖模块 | 2 个：`channel`（渠道 / 节点 / 用户）+ `suggestion`（意见 / 回复 / 收件箱） |
| 覆盖 API 端点 | **21 个** HTTP 端点 |
| Ginkgo 测试块 | **63 个** `It` / `DescribeTable` |
| 测试用例总数 | **约 126 条**（含 Entry 展开） |
| 代码量 | ~1186 行 Go 代码（含 suite/seed/cleanup） |
| AI 辅助生成占比 | 80%+ 用例由 AI 根据 handler + proto 生成初稿 |
| 单模块跑完耗时 | < 30 秒（含 BeforeSuite seed + AfterSuite cleanup） |

**目录结构（实际落地）**：

```
test/
├── pkg/
│   ├── bootstrap/   # 数据库初始化、配置加载、SQL 文件执行
│   ├── client/      # HTTP 客户端封装（POST/GET + token 注入）
│   ├── fixture/     # Admin 登录、夹具工厂（EnsureAdminToken 等）
│   └── matcher/     # 自定义匹配器：BeSuccess / HaveCode / HaveHTTPCode
├── data/global/     # 全局共享数据（seed.sql + cleanup.sql）
└── specs/
    ├── channel/     # 10 个 *_test.go + seed.sql + cleanup.sql + suite_test.go
    └── suggestion/  # 11 个 *_test.go + seed.sql + cleanup.sql + suite_test.go
```

**典型用例长这样**（`specs/channel/create_test.go`）：

```go
var _ = Describe("POST /dc/v2/user/suggestion/channel/create",
    Label("channel", "channel_create"), func() {

    Context("正常创建", func() {
        DescribeTable("创建渠道",
            func(req map[string]interface{}, expectedCode float64) {
                resp := client.POST("/dc/v2/user/suggestion/channel/create", req)
                Expect(resp).To(HaveHTTPCode(http.StatusOK))
                Expect(resp).To(HaveCode(expectedCode))
            },
            Entry("类型1-管理流程与制度", map[string]interface{}{"name": "管理流程与制度渠道", "type": 1, "sort": 1}, float64(0)),
            Entry("类型2-生产环节",       map[string]interface{}{"name": "生产环节渠道",       "type": 2, "sort": 2}, float64(0)),
            Entry("类型3-销售渠道",       map[string]interface{}{"name": "销售渠道",           "type": 3, "sort": 3}, float64(0)),
            Entry("类型4-供应链管理",     map[string]interface{}{"name": "供应链管理渠道",     "type": 4, "sort": 4}, float64(0)),
            Entry("类型5-产品研发",       map[string]interface{}{"name": "产品研发渠道",       "type": 5, "sort": 5}, float64(0)),
            Entry("类型6-市场其他",       map[string]interface{}{"name": "市场其他渠道",       "type": 6, "sort": 6}, float64(0)),
        )
    })

    Context("参数校验", func() {
        DescribeTable("参数缺失或错误", ...,
            Entry("name为空", map[string]interface{}{"name": "", "type": 1}),
            Entry("type=0", map[string]interface{}{"name": "测试渠道", "type": 0}),
        )
    })

    Context("兜底渠道", func() { It(...); It(...); It(...) })
    Context("关联用户", func() { It(...); It(...) })
})
```

**Suite 入口的真实做法**（`channel/suite_test.go`）：

```go
var _ = BeforeSuite(func() {
    cfg := bootstrap.LoadConfig()
    Expect(bootstrap.InitDB(cfg.DSN)).To(Succeed(), "数据库连接失败")

    bootstrap.ExecFile(filepath.Join("..", "..", "data/global/seed.sql")) // 全局数据
    bootstrap.ExecFile(filepath.Join(suiteSQLDir(), "seed.sql"))           // 本模块数据
    Expect(fixture.EnsureAdminToken()).To(Succeed(), "Admin 登录失败")
})

var _ = AfterSuite(func() {
    bootstrap.ExecFile(filepath.Join(suiteSQLDir(), "cleanup.sql"))
    bootstrap.ExecFile(filepath.Join("..", "..", "data/global/cleanup.sql"))
    bootstrap.CloseDB()
})
```

**落地过程中的关键决策**：

1. **测试数据双层 seed**：全局共享数据放 `data/global/`，模块专属数据放 `specs/<module>/seed.sql`。BeforeSuite 跑两次，cleanup 反向执行，模块之间互不污染。
2. **统一响应断言**：自定义 `BeSuccess` / `HaveCode` / `HaveHTTPCode` 三个 matcher，把 100+ 处响应断言压成一行 `Expect(resp).To(BeSuccess())`。
3. **Label 双标签法**：每条 Describe 同时打 `Label("channel", "channel_create")` —— 一个跑整个模块，一个跑单个端点，定位回归问题效率更高。
4. **AI 生成 + 编译兜底**：handler 改动后，把 git diff 喂给 AI，按 §5.1 模板生成 Entry 补丁；编译器和现有用例做双重校验，AI 幻觉无处遁形。

### 4.4 常见踩坑：这样写就会翻车

> 全文都在讲"怎么做对"，但避坑往往比学新姿势更值钱。下面 4 个反例都是真实场景里栽过的跟头。

**坑 1：变量在 Describe 顶层赋值，用例之间串数据**

```go
// ❌ 反例：account 只被赋值一次，第二个 It 看到的是上一次留下的状态
var _ = Describe("Account", func() {
    account := NewAccount(100)   // 注意是 := 不是 BeforeEach
    It("存款", func() { account.Deposit(50) })          // Balance = 150
    It("初始余额", func() {                              //
        Expect(account.Balance).To(Equal(100.0))        // 💥 实际是 150
    })
})

// ✅ 正例：声明在 Describe 内，BeforeEach 每次重置
var _ = Describe("Account", func() {
    var account *Account
    BeforeEach(func() { account = NewAccount(100) })
    It("存款", func() { account.Deposit(50) })
    It("初始余额", func() { Expect(account.Balance).To(Equal(100.0)) })
})
```

> **教训**：Ginkgo 的 `Describe` 函数体在 *启动阶段* 跑一次，不是每条 It 都跑。共享状态必须放进 `BeforeEach`。

**坑 2：并行（`ginkgo -p`）下多个 worker 抢同一张表**

多个 worker 同时连一个 MySQL，`BeforeSuite` 各跑各的 seed，主键冲突 / 数据被互相覆盖。

```go
// ❌ 反例：所有 worker 共享同一个 DSN，谁先跑谁先污染
var _ = BeforeSuite(func() {
    cfg := bootstrap.LoadConfig()
    Expect(bootstrap.InitDB(cfg.DSN)).To(Succeed())   // 多进程连同一个 schema
    bootstrap.ExecFile("seed.sql")                    // 💥 同时 INSERT 主键冲突
})

// ✅ 正例：用 GinkgoParallelProcess() 给每个 worker 分一个独立 schema
var _ = BeforeSuite(func() {
    cfg := bootstrap.LoadConfig()

    // ① 算出当前 worker 编号：并行时是 1/2/3…，串行时固定返回 1
    suffix := GinkgoParallelProcess()
    dsn := fmt.Sprintf("%s_test_%d", cfg.DSN, suffix) // 每个进程独立库名

    // ② 用独立 DSN 连库，后续 seed/cleanup 全在自己的库里跑
    Expect(bootstrap.InitDB(dsn)).To(Succeed())
    bootstrap.ExecFile("seed.sql")
})
```

> **教训**：`GinkgoParallelProcess()` 必须放在 `InitDB` 之前；数据库本身需要预先 `CREATE DATABASE test_1; test_2; ...`（或在 BeforeSuite 里 `CREATE DATABASE IF NOT EXISTS`）。集成测试默认想并行，从一开始就把"每个进程一份数据"作为前提，不要等 CI 抢库报红再补。

**坑 3：`AfterEach` 写成 `defer`**

```go
// ❌ 反例：It 内部用 defer 清理资源
It("写临时文件", func() {
    f, _ := os.CreateTemp("", "x")
    defer os.Remove(f.Name())     // 看起来没问题，但下面这几种情况会泄漏
    Fail("故意失败")
})

// ✅ 正例：用 DeferCleanup（或 AfterEach）
It("写临时文件", func() {
    f, _ := os.CreateTemp("", "x")
    DeferCleanup(os.Remove, f.Name())   // Ginkgo 框架托管，框架保证执行
    Fail("故意失败")
})
```

**不用 `DeferCleanup` / `AfterEach`，直接 `defer` 会出什么问题**：

| 场景 | `defer` 的表现 | 后果 |
|------|------|------|
| 用例 **超时**（`SpecTimeout` / `--timeout` 触发）| Ginkgo 直接 kill 当前 goroutine，`defer` 来不及跑 | 临时文件、DB 连接、容器都留在那里 |
| 用例在 **`BeforeEach` 里就失败**了 | 根本进不去 It，里面的 `defer` 没机会注册 | 准备一半的资源没人清，下一条用例继承垃圾状态 |
| 并行 worker 被 **`Ctrl+C` 或 OOM kill** | 进程直接死，所有 `defer` 都不跑 | CI 残留资源累积，几天后磁盘 / 连接池爆掉 |
| 清理需要按 **倒序 + 跨 It 共享**（如 BeforeSuite 起的容器）| `defer` 只活在当前函数作用域，跨不出去 | 想在 `AfterSuite` 阶段清的资源，根本写不到 `defer` 里 |
| 清理日志要进 **Ginkgo 报告** | `defer` 的 panic/输出 不会被框架捕获 | 清理失败也看不到，Bug 沉默地发生 |

> **教训**：清理逻辑必须交给 Ginkgo（`DeferCleanup` / `AfterEach` / `AfterSuite`）——框架保证在超时、panic、并行崩溃、跨节点共享等所有场景下都按倒序执行，并把结果纳入测试报告。`defer` 只在"用例正常跑完"这一条最幸运的路径上有效。

---

## 第五部分：进阶 — AI 驱动测试工作流

> 上一部分把架构和试点跑通了。这一部分把"写测试"这件事本身做掉——先用 Prompt 模板让 AI 写出能用的初稿，再用 Claude Code 的 Skill / Sub-agent 把它做成"敲一条命令就完成"的工作流。

### 5.1 Prompt 模板：让 AI 写出更好的测试

> AI 写测试的质量取决于你喂什么。给一份业务清单 + 一份接口实现，AI 就能稳定产出可编译的 `DescribeTable`；只丢一句"帮我写测试"，得到的就是占位符。

**模板 1：新功能生成测试用例**（最常用）

```
你是一个 Go 测试工程师。基于以下两份资料，用 Ginkgo + DescribeTable
为 <功能名> 生成测试套件，落点写到 test/specs/<module>/<action>_test.go。

【输入 1：测试用例清单】     // 远程 URL / 本地文件 / 直接粘贴均可
<场景名 → 入参 → 预期 HTTP 状态码 → 预期业务 code/msg>

【输入 2：接口 logic 文件】  // 本地路径，例如 internal/logic/<module>/<action>_logic.go
<粘贴 logic 代码或文件路径>

【参考代码风格】
<粘贴同目录下一个已有 _test.go 片段>

要求：
1. 正向用例 ≥ 3 个，异常用例 ≥ 1 个；边界值（空值、最大值、重复值、越权）必须覆盖
2. 每个 Entry 用中文场景名，与清单一一对应
3. HTTP 调用统一走 test/pkg/client；断言优先用 test/pkg/matcher 里的业务匹配器
4. 校对清单字段与 logic 字段一致；不一致先列差异让我确认，不要凭空编字段
```

**模板 2：为改动生成回归测试**

```
基于以下 git diff，找出受影响的 API 端点。
为每个受影响的功能点，生成一个 Ginkgo Context("xxx") 回归测试块，用 Label("regression") 标记。

Diff：
<粘贴 git diff 输出>
```

> 三份模板也收录在 [`ai/prompts/`](./ai/prompts/) 下，可直接复制。模板 1 的双输入设计与下面 5.2 的 `/gen-test` Skill 完全对齐——Skill 就是把这套模板封装成一行命令。

### 5.2 一键生成测试（Skill Command）

把上面的模板注册为自定义 Skill，以后在终端敲一行命令就能生成测试：

```bash
# 在 .claude/skills/ 下注册 gen-test 技能（完整定义见 ai/skills/gen-test.md），内部引用 §5.1 模板 1
/gen-test 用例清单：<URL 或本地路径>  logic 文件：<路径>  帮我生成上述接口的测试用例
```

**效果**：不用粘贴 Prompt、不用切换窗口。Skill 自动拉清单、读 logic、按 `test/specs/<module>/` 落点生成 Entry，跑一遍 `go vet` + `ginkgo build` 验证，完成后可直接 `/commit` 提交。

**适合场景**：新接口写完 handler 后，顺手敲一条命令生成测试套件。

### 5.3 并行回归验证（Sub-agent）

改动涉及多个模块时，让 AI 自动拆解任务、并行生成回归测试：

```bash
# AI 分析 git diff → 找出受影响 API → 为每个端点派一个 sub-agent 生成回归测试
/regress-diff
```

**背后逻辑**：
- 主 agent 分析 git diff，拆出 N 个受影响端点
- 每个端点分配一个 sub-agent 并行生成回归测试
- 全部跑完后汇总报告：哪些端点覆盖了、哪些遗漏

**效果**：改了一个核心函数，10 分钟后收到 5 个端点的回归测试 PR，CI 全绿。

**适合场景**：重构核心逻辑后，快速验证影响面。

### 5.4 日常提交流程闭环

```bash
# 一条命令走完全部流程
1. 改完 handler 代码
2. /gen-test 生成测试用例           # Skill 调用
3. ginkgo run ./specs/...          # 本地验证
4. /commit                          # 自动生成 commit message 并提交
```

> **核心理念**：写测试不应该是一个需要单独安排的任务。它应该是"改完代码 → 敲一条命令 → 测试就生成了"的自然环节。Prompt 模板、Skill、Sub-agent 消除了最后那点摩擦。

---

### 5.5 终极愿景：解放双手，让测试成为自动化闭环

> 工具有了，流程有了，最后留一帧画面给未来。

![终极愿景](./images/ultimate-vision.jpg)

**四个目标，逐个落地：**

| # | 目标                | 现状 → 未来                                                                           |
|---|-------------------|-----------------------------------------------------------------------------------|
| 1 | **后端 + 测试共用一套契约** | 提前测前, 通过测试点汇总表格(由测试维护) 生成测试用例。                                                    |
| 2 | **测试场景即时更新**      | 场景清单是活的 Markdown 文件，测试随时增删改，用例同步更新, 不需要手动改 Go 代码。                                 |
| 3 | **自动同步的测试用例**     | 测试用例更新 → CI 自动触发同步 → AI 重新生成 Entry → 提交新用例 PR。零人工介入。                              |
| 4 | **无人值守的自动化回归测试**  | 在每天半夜十二点(你睡着之后), 通过定时任务自动触发全量回归测试(零人工介入) 生成一份自动化测试报告, 当出现错误时推送给团队成员。 |
| 5 | **解放双手**          | 不再需要去手动执行繁琐的场景验证，不再有"漏测上线背锅"。精力放在定义场景和设计边界上，枯燥的重复执行交给机器。                          |

> **自动化测试的最高形态不是"写代码测代码"，而是"人定场景，AI 写用例，机器跑全量"。写一次，跑无数次，每次更新都是自动的。**

---

### 5.6 FAQ：后端同学最常问的 5 个问题

> 散场前再补一组高频疑问，照着抄就行。

| 担忧 | 答案                                                                                                   |
|------|------------------------------------------------------------------------------------------------------|
| **要不要 mock 数据库？用 sqlmock 行不行？** | **集成测试用真 DB，单测用 Fake Repo，不要用 SQL mock。** 集成测试的价值就是验证 SQL、事务、约束、索引——mock 把最容易出 bug 的那一层跳过了。推荐 `testcontainers-go` 或 `docker-compose` 起一个真实 MySQL，启动一次容器全套件共享，BeforeEach 清表 + seed，单条用例毫秒级。纯 service 层单测可以用手写 in-memory Repo（`map[ID]Entity` 实现 Repository 接口）。 |
| **数据库状态怎么管理？每次跑完数据不脏吗？** | 我们是 **seed + cleanup** 方案：每个测试套件在 `seed.sql` 中定义共用的测试数据，写一次即可复用；单个用例的特定数据在 `BeforeEach` 中按需插入。跑完 `cleanup` 自动清理所有数据，互不污染。 |
| **Ginkgo 比 go test 慢多少？** | Suite 启动多 ~40ms 开销，对集成测试可忽略。内置 `ginkgo -p` 进程级并行，多包场景反而比串行 go test 快。                                |
| **我们是 gRPC/tRPC 不是 HTTP，能用吗？** | 更推荐用 **HTTP** 测。gRPC 每次接口变更都要更新 proto 依赖，成本高。通常 gRPC 服务会同时暴露 HTTP 网关，测试走 HTTP 即可覆盖业务逻辑。 |
| **Ginkgo 和现有 go test 能共存吗？** | 能，同一个包里混用，`go test ./...` 一条命令全跑。已有的 go test 不需要改，Ginkgo 只用在 API 集成测试等更适合的场景。纯函数单测继续用标准 go test，各取所长。 |

> **一句话**：Ginkgo 不要求你推翻现有测试体系。它是在 go test 之上的一层 DSL，用在它擅长的地方就行。

---

## 第六部分：附录

### A. 预习材料（分享前 5 分钟可看完）

- [QUICK_START.md](./QUICK_START.md) — 环境搭建 & Hello World（**推荐先跑这个**）
- [Ginkgo 官方 Quick Start](https://onsi.github.io/ginkgo/#getting-started)

### B. 会后可拿走的资料

| 资料 | 形式 |
|------|------|
| 快速入门指南 | [QUICK_START.md](./QUICK_START.md) |
| AI Prompt 模板 | 本文档 5.1 节 · [`ai/prompts/`](./ai/prompts/) |
| Claude Code Skill 定义 | [`ai/skills/gen-test.md`](./ai/skills/gen-test.md) |
| 配套案例源码 | [test1](./test1/) ~ [test5](./test5/) |

### C. 依赖安装

```bash
go get github.com/onsi/ginkgo/v2/ginkgo
go get github.com/onsi/gomega
```

### D. 实用链接汇总

| 资源 | 链接 |
|------|------|
| Ginkgo 官方文档 | [onsi.github.io/ginkgo](https://onsi.github.io/ginkgo) |
| Gomega 官方文档 | [onsi.github.io/gomega](https://onsi.github.io/gomega) |
| Ginkgo JetBrains 插件 | [plugins.jetbrains.com/plugin/17554](https://plugins.jetbrains.com/plugin/17554-ginkgo/versions/stable) |
| Ginkgo GitHub | [github.com/onsi/ginkgo](https://github.com/onsi/ginkgo) |
| Gomega GitHub | [github.com/onsi/gomega](https://github.com/onsi/gomega) |
