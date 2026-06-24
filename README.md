# 《用 Ginkgo+Gomega 实现 AI 驱动的自动化测试》

**时长**：60 分钟 | **目标**：听完就能上手，阅读完本文档就能开始写你的第一条用例

---

## 📋 演讲大纲速览

```
第一部分：Why — 为什么自动化测试 & 为什么选 Ginkgo+Gomega？（8 分钟）
├── 1.1 为什么现在要做自动化测试？
│   ├── 裸奔的重构与蝴蝶效应
│   ├── 繁重的"前置基建"
│   ├── 提测盲区与漏测死局
│   ├── "一小时"的冒烟测试
│   └── 繁重的"回归测试"
└── 1.2 为什么选 Ginkgo 而不是其他？
    └── 1.3 为什么结合 AI？

第二部分：What — Ginkgo 核心骨架 + 三件套（15 分钟）
├── 2.1 核心骨架：四种块与嵌套执行顺序 ⭐
│   ├── Describe — 定义被测模块
│   ├── Context / When — 表达业务条件
│   ├── It — 定义具体场景
│   ├── 钩子块 BeforeEach / JustBeforeEach / AfterEach
│   └── 📌 嵌套执行规则 & BeforeEach 变量初始化
├── 2.2 数据驱动：DescribeTable + Entry ⭐
├── 2.3 断言：Gomega — 会说话的错误信息
└── 2.4 标签机制：Label — 按需运行，不陪跑

第三部分：How — 实战：从零写测试套件（15 分钟） 🔥
├── Step 1：定义请求/响应 struct
├── Step 2：写 DescribeTable，填 Entry
├── Step 3：用 Gomega 替代 jsonpath
├── Step 4：看一次失败的输出
└── Step 5：让 AI 生成新用例

第四部分：Production — 落地方案（12 分钟）
├── 4.1 推荐分层架构
├── 4.2 Suite 入口文件模板
├── 4.3 自定义匹配器（基于响应体断言错误码/消息）
├── 4.4 CI 集成
├── 4.5 AI Prompt 模板
├── 4.6 渐进式推广策略
└── 🎯 终极愿景：后端测试共用契约，全自动闭环

第五部分：附录
```

---

> 📘 **演讲者备注**：常见问题预答、时长分配等内容已移至 [SPEAKER_NOTES.md](./SPEAKER_NOTES.md)，仅供演讲者参考。

## 第一部分：Why — 为什么要测试 & 为何引入这个框架 ?（8 分钟）

### 1.1 为什么现在要做自动化测试？

**裸奔的重构与蝴蝶效应**

改了一个字段名，跑了一下主流程没问题就上线了。第二天客服反馈——另一个模块的报表导出挂了。两个功能看似无关，但在数据流里藏着一条只有上线后才会发现的依赖。

> 没有测试兜底，每一次重构都是在赌运气。

**繁重的"前置基建"**

测一个边界场景：某个角色对某个数据范围的权限。需要先建用户 → 配角色 → 绑权限 → 造数据 → 才到真正要测的那一步。前置准备花了 15 分钟，真正的测试动作 30 秒。

> 手工测试 90% 的时间花在了"准备条件"上，而不是"验证逻辑"。

**提测盲区与漏测死局**

"全量回归要 2 小时，我就跑了改动的部分。"然后上线后发现——改动的地方没问题，但改动的副作用把另一个没人跑的模块炸了。因为全量回归太贵，所以没人跑全量；因为没人跑全量，所以总有漏测；因为总有漏测，所以上线没底气。

> 漏测不是因为不认真，是因为手工全量回归不可持续。

**"一小时"的冒烟测试**

每次提测前，照着 测试提供的 用例清单一条一条核对, 逐个手工执行一遍：登录→建用户→配角色→新建意见→审批→确认状态变更。一条一条过，一条一条记结果。1 小时过去了，点完了 20 条。下次发版，再点一遍。严重拖慢了研发迭代的效率。

> 用例文档写得再好，手工执行就是不可重复的体力劳动。同样的步骤人做 10 次，第 8 次和第 1 次的专注度完全不同。

**繁重的"回归测试"**

"今晚发版，大家留一下，跑一遍回归。"——周五下午 5 点，群里弹出这条消息。然后所有人放下手头的事，打开 Postman，对着 Checklist 一条一条点，点完截图发群里。3 个小时过去了，微信群里堆了 50 张截图。下周五，再来一遍。

> 与其让一群人在发布日当天晚上当"手动测试机器"，不如把这些步骤写成一次代码，机器每周五替你在 CI 里跑完。

**破局**

| 痛点 | Ginkgo + Gomega 怎么破                          |
|------|----------------------------------------------|
| 重构引起蝴蝶效应 | 全量自动化回归，改一行跑全量，5 分钟扼杀连锁反应                    |
| 前置基建繁重 | 造数据的逻辑写成 可以重复调用的代码，BeforeEach 每次自动执行，人手只做一次 |
| 提测盲区漏测死局 | AI + DescribeTable 穷举边界，生成人脑容易漏的用例           |
| 冒烟测试耗时 1h+ | 用例文档直接翻译成 `Entry(...)`，1 小时变 30 秒，每次发版自动跑    |
| 周五晚上加班回归 | CI 定时跑全量，截图换成 JUnit 报告，周五 6 点准时下班            |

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

---

## 第二部分：What — Ginkgo 核心骨架 + 三件套（15 分钟）

### 2.1 一个案例看懂核心骨架

> 先看一个完整测试，再拆解三块结构。看完这个例子，Ginkgo 怎么组织测试你就懂了。

```go
var _ = Describe("渠道管理", func() {                              // ① Describe：描述功能模块

    var channelID uint64                                           // ② 变量：声明在 Describe 内，每条 It 独立

    BeforeEach(func() {                                            // ③ 钩子块：每个 It 执行前自动运行
        channelID = createChannel()                                //    准备数据、初始化变量
    })

    AfterEach(func() {                                             // ④ 钩子块：每个 It 执行后自动清理
        deleteChannel(channelID)
    })

    It("名称为空-返回参数错误", func() {                            // ⑤ 主体块：一条最小测试用例
        resp := CreateChannel(CreateChannelReq{Name: ""})
        Expect(resp.Code).To(Equal(26))                            //    放验证逻辑，不负责准备数据
    })

    It("创建内部渠道-成功", func() {
        resp := CreateChannel(CreateChannelReq{Name: "内部渠道"})
        Expect(resp.Code).To(Equal(0))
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

📎 **配套案例**：[test0 — 四类块骨架](./test0/) · [test4 — AfterEach 资源清理](./test4/)

### 2.2 数据驱动：DescribeTable + Entry

> **用"填表格"替代"写流程"，场景一目了然**

Ginkgo 的 `DescribeTable` 把测试变成了**声明式数据**——你不用写创建请求→设置 header→发请求→断言的流程，而是直接"填一行描述一个场景"：

```go
type CreateChannelReq struct {
    Name       string   `json:"name"`
    IsFallback int32    `json:"isFallback"`
    Type       int32    `json:"type"`
    UserIDs    []uint64 `json:"userIds,omitempty"`
}

// 函数体只写一次，后面的 Entry 只管填数据
DescribeTable("创建渠道",
    func(req CreateChannelReq, expectedCode int) {
        resp := apiClient.CreateChannel(req)
        Expect(resp.Code).To(Equal(expectedCode))
    },

    Entry("创建内部渠道-成功",
        CreateChannelReq{Name: "E2E测试渠道-内部", IsFallback: 2, Type: 1}, 0),

    Entry("名称为空-返回参数错误",
        CreateChannelReq{Name: "", IsFallback: 2, Type: 1}, 26),

    Entry("Type为0-返回参数错误",
        CreateChannelReq{Name: "无类型渠道", IsFallback: 2, Type: 0}, 26),
)
```

**三件事值得注意**：

| 特性 | 意味着什么 |
|------|-----------|
| **每一行 `Entry` 就是一条业务场景** | 不需要写 for 循环、不需要 if 分支。新增用例=加一行，改参数=改一行。测试代码 ≈ 业务描述。 |
| **`struct` 约束字段** | 类型定义在哪、字段名是什么，一目了然。AI 从类型签名就能知道要填什么数据，不会编造字段。 |
| **编译期检查** | 字段名写错了、类型传反了——`go build` 就报错，不会跑到一半才发现。 |

> **核心价值**：写测试不是"写代码"，而是"定义场景"。新增场景就是加一行 `Entry(...)`，不改控制流，不改断言逻辑。

📎 **配套案例**：[test1 — DescribeTable 数据驱动 + Label 标签](./test1/)（含故意错误，可演示失败输出）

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

📎 **配套案例**：[test2 — Context 嵌套 + 嵌套钩子](./test2/)（演示内层 BeforeEach + ContainElement 匹配器）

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

📎 **配套案例**：[test1 — Label 标签标记](./test1/) · [test3 — Eventually 异步等待](./test3/)

---

## 第三部分：How — 实战：从零写一个测试套件（15 分钟）

### 现场演示：为"创建渠道 API"写测试

> 从 struct 定义 → DescribeTable → Entry → 断言，全程只用 Ginkgo 原生语法。

**Step 1**：定义请求/响应 struct（3 分钟）

```go
// 请求体 — 替代 map[string]interface{}
type CreateChannelReq struct {
    Name       string   `json:"name"`
    IsFallback int32    `json:"isFallback"`
    Type       int32    `json:"type"`
    UserIDs    []uint64 `json:"userIds,omitempty"`
}

// 用法：CreateChannelReq{Name: "测试", IsFallback: 2, Type: 1}
// map[string]interface{}{"name": "测试", ...} ← 这样写的时代该结束了
```

**Step 2**：写一个 DescribeTable，填入 7 条 Entry（5 分钟）

```go
// 函数体只需写一次，Entry 只管填数据
DescribeTable("创建渠道",
    func(req CreateChannelReq, expectedCode int) {
        resp := APIClient.CreateChannel(req)
        Expect(resp.Code).To(Equal(expectedCode))
    },
    Entry("创建内部渠道-成功",          CreateChannelReq{Name: "内部渠道", IsFallback: 2, Type: 1}, 0),
    Entry("创建供应商渠道-成功",        CreateChannelReq{Name: "供应商渠道", IsFallback: 2, Type: 2}, 0),
    Entry("创建经销商渠道-成功",        CreateChannelReq{Name: "经销商渠道", IsFallback: 2, Type: 3}, 0),
    Entry("名称为空-返回参数错误",      CreateChannelReq{Name: "", IsFallback: 2, Type: 1}, 26),
    Entry("Type为0-非兜底-返回参数错误", CreateChannelReq{Name: "无类型", IsFallback: 2, Type: 0}, 26),
    Entry("兜底渠道 Type=0-创建成功",   CreateChannelReq{Name: "兜底", IsFallback: 1, Type: 0}, 0),
    Entry("指定关联用户-创建成功",
        CreateChannelReq{Name: "关联用户渠道", IsFallback: 2, Type: 1, UserIDs: []uint64{90901}}, 0),
)
// 7 条用例，30 行代码，没有一行控制流（if/for）
```

**Step 3**：用 Gomega 做断言（2 分钟）

```go
Expect(resp.Code).To(Equal(0))
Expect(resp.Data.ID).NotTo(BeZero())
```

> `Expect(...).To(...)` 读起来像一句英文：期望 `resp.Code` 等于 0。失败时输出直接告诉你"期望 0，实际拿到了 XX"，不用去查 jsonpath 路径。

**Step 4**：看一次失败的输出（2 分钟）

Go 测试失败时，Ginkgo 会把失败信息精确到场景和字段值：

```
[FAIL] 渠道管理 创建渠道 名称为空-返回参数错误 [It]
Expected <26> to equal <0>
/path/to/channel_test.go:45
```

> 一眼看到三件事：**哪个场景**（名称为空）、**什么值不对**（期望 0 实际 26）、**在哪行失败**。不用查日志、不用翻代码。

**Step 5**：让 AI 生成新用例（2 分钟）

> 现场演示：把一个 proto 定义 + 上面的 DescribeTable 示例喂给 AI，让它生成"审批节点创建"的测试套件。30 秒出结果，3 条 Entry 编译通过。

**关键收获**：DescribeTable 的三个特征决定了测试质量和 AI 友好度

| 特征 | 好处 |
|------|------|
| **每行 Entry 就是一条业务场景** | 新增用例=加一行，不改任何逻辑。失败时精确告诉你哪个场景出问题。 |
| **struct 约束输入** | 字段名、类型由编译器兜底，不会出现"运行时字段名拼错了"这种事。 |
| **纯数据无控制流** | AI 只需要填数据，不需要写 if/for 逻辑，生成成功率天然高。 |

### 🧪 动手试试

看完上面的演示，可以直接跑仓库里的配套案例：

| 案例 | 概念 | 命令 |
|------|------|------|
| [test0](./test0/) | 四类块骨架（Describe + Context + BeforeEach + It） | `ginkgo -v ./test0/` |
| [test1](./test1/) | DescribeTable 数据驱动 + Label 标签（含故意错误） | `ginkgo -v ./test1/` |
| [test2](./test2/) | Context 嵌套 + 内层 BeforeEach + ContainElement | `ginkgo -v ./test2/` |
| [test3](./test3/) | Eventually 异步等待 | `ginkgo -v ./test3/` |
| [test4](./test4/) | AfterEach 资源清理（临时文件） | `ginkgo -v ./test4/` |

---

## 第四部分：Production — 落地方案（12 分钟）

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

### 4.2 Suite 入口文件模板

```go
// suggestion_suite_test.go
package suggestion_test

import (
    "testing"

    . "github.com/onsi/ginkgo/v2"
    . "github.com/onsi/gomega"
)

func TestSuggestion(t *testing.T) {
    RegisterFailHandler(Fail)
    RunSpecs(t, "意见模块测试套件")
}
```

### 4.3 自定义匹配器 — 减少重复断言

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

### 4.4 CI 集成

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

### 4.5 让 AI 写出更好测试的 Prompt 模板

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

### 4.6 渐进式推广策略

| 阶段 1（本周）             | 阶段 2（下周）          | 阶段 3（一个月内） |
|----------------------|-------------------|---|
| 先在一个模块建 Ginkgo suite | 挑一个改动频繁的模块全量覆盖    | 其他模块逐步跟进 |
| 寻找稳定的模块中引入这个工具       | 每天 CI 跑，验证稳定性     | 不强制，靠"写一次跑 N 次"的价值感自然扩散 |
| 给团队一个可复制的样板          | 收集反馈，补充匹配器/测试基础数据 | — |

**关键点**：Ginkgo 与 `go test` 原生兼容，可以和一个包里任何已有测试代码共存。第一天就能在现有项目里新建一个 `*_suite_test.go`。

```
同一个包里的测试：
├── old_school_test.go      # 标准 go test，继续跑
├── suggestion_suite_test.go # Ginkgo Suite 入口
├── channel_test.go          # Ginkgo DescribeTable 用例
└── ...
```

`go test ./...` 一条命令全部运行，互不影响。

---

### 终极愿景：解放双手，让测试成为自动化闭环

```
                  proto/契约定义
                  (后端 & 测试共用)
                       │
                       ▼
              测试场景清单 (Markdown)
              ─── 人维护，一条场景一行
              ─── 不写代码，只描述业务
                       │
                       ▼
     ┌──── AI 自动生成 DescribeTable + Entry ────┐
     │                   │                       │
     │         后端代码变更触发                    │
     │     proto 更新 → 测试用例自动重新生成       │
     │                   │                       │
     └───→ ginkgo run，全绿 → 放心上线 ←─────────┘
                失败 → 回滚/修复
```

**四个目标，逐个落地：**

| # | 目标 | 现状 → 未来                                                   |
|---|------|-----------------------------------------------------------|
| 1 | **后端 + 测试共用一套契约** | proto 定义既是 API 文档也是测试输入。后端加字段，测试自动感知。                     |
| 2 | **测试场景即时更新** | 场景清单是活的 Markdown 文件，PM/测试随时增删改，不需要改 Go 代码。                |
| 3 | **自动化回炉测试用例** | proto 或场景清单变更 → CI 自动触发 → AI 重新生成 Entry → 提交新用例 PR。零人工介入。 |
| 4 | **解放双手** | 不再需要去手动执行繁琐的场景验证，不再有"漏测上线背锅"。精力放在定义场景和设计边界上，枯燥的重复执行交给机器。  |

> **自动化测试的最高形态不是"写代码测代码"，而是"人定场景，AI 写用例，机器跑全量"。写一次，跑无数次，每次更新都是自动的。**

---

## 第五部分：附录

### A. 预习材料（分享前 5 分钟可看完）

- [Ginkgo 官方 Quick Start](https://onsi.github.io/ginkgo/#getting-started)

### B. 会后可拿走的资料

| 资料 | 形式 |
|------|------|
| 改造后的示例 repo | `ginkgo-tutorial/example/` |
| AI Prompt 模板 | 本文档 4.5 节 |
| 迁移 checklist | 本文档 4.6 节 |
| Gomega 匹配器速查表 | 本文档 2.3 节 |

### C. 依赖安装

```bash
go get github.com/onsi/ginkgo/v2/ginkgo
go get github.com/onsi/gomega
```

### D. 配套案例索引

| 目录 | 核心概念 | 文档章节 | 运行命令 |
|------|---------|---------|---------|
| [test0](./test0/) | 四类块骨架：Describe + Context + BeforeEach + It | §2.1 | `ginkgo -v ./test0/` |
| [test1](./test1/) | DescribeTable 数据驱动 + Label 标签（含故意错误） | §2.2 / §2.4 | `ginkgo -v ./test1/` |
| [test2](./test2/) | Context 嵌套 + 内层 BeforeEach + ContainElement | §2.1 嵌套 / §2.3 | `ginkgo -v ./test2/` |
| [test3](./test3/) | Eventually 异步等待 | §2.4 附录 | `ginkgo -v ./test3/` |
| [test4](./test4/) | AfterEach 资源清理（临时文件） | §2.1 钩子块 | `ginkgo -v ./test4/` |

### E. 实用链接汇总

| 资源 | 链接 |
|------|------|
| Ginkgo 官方文档 | [onsi.github.io/ginkgo](https://onsi.github.io/ginkgo) |
| Gomega 官方文档 | [onsi.github.io/gomega](https://onsi.github.io/gomega) |
| Ginkgo JetBrains 插件 | [plugins.jetbrains.com/plugin/17554](https://plugins.jetbrains.com/plugin/17554-ginkgo/versions/stable) |
| Ginkgo GitHub | [github.com/onsi/ginkgo](https://github.com/onsi/ginkgo) |
| Gomega GitHub | [github.com/onsi/gomega](https://github.com/onsi/gomega) |
