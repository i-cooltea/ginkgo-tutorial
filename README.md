# 《用 Ginkgo+Gomega 实现 AI 驱动的自动化测试》分享大纲

**时长**：60 分钟 | **目标**：听完就能上手，周一就能写第一条用例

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
├── 2.1 核心骨架：三种块与嵌套执行顺序 ⭐
│   ├── 容器块 Describe / Context
│   ├── 主体块 It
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
├── 4.3 API Client 封装
├── 4.4 自定义匹配器
├── 4.5 CI 集成
├── 4.6 AI Prompt 模板
└── 4.7 渐进式推广策略

第五部分：Q&A（10 分钟）
├── 常见问题预答
└── 附录：预习材料 / 参考资料
```

---

## 第一部分：Why — 为什么选 Ginkgo+Gomega？（8 分钟）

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

2. Gomega 断言的错误信息直接告诉你"什么值不对"
   不用查日志，不用翻代码，测试红了一看就明白。

3. Label 标签机制 — 按场景精准运行
   改权限代码？只跑 Label("permission") 的用例。
   不用陪跑无关测试，跑测试不再是一件需要心理建设的事。
```

### 1.3 为什么结合 AI？

**AI 不是来取代测试的，是来消除重复劳动的。** 几个直接提效的场景：

| 场景 | 以前 | 现在 |
|------|------|------|
| **造测试数据** | 每次手动建用户→配角色→绑权限→造数据，15 分钟 | AI 根据 struct 定义生成 fixture 代码，`BeforeEach` 自动执行 |
| **冒烟测试** | 对着用例清单一条条手动点，1 小时 | 用例文档直接翻译成 `Entry(...)`，30 秒跑完，每次发版自动跑 |
| **边界枚举** | 人脑穷举 "type×isFallback=15 种组合"，漏一半 | AI 根据接口定义生成全量组合，一行一个 `Entry(...)` |
| **回归验证** | 改动代码后手动点主流程，漏了就是线上事故 | `ginkgo --label-filter="p0"` 30 秒全量回归 |
| **团队知识沉淀** | 测试步骤在 A 的脑子里，B 来接手重来一遍 | 测试用例写成 Go 代码，团队共享，谁都能跑 |

> **核心分工**：人用中文定义业务场景 → AI 生成 `Entry(...)` 用例 → 编译器做类型兜底。人出思路，AI 出体力，编译器把关。**跑测试像格式化代码一样轻——敲一条命令，只跑你改过的部分，30 秒出结果，不打断思路。**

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

| # | 目标 | 现状 → 未来 |
|---|------|------------|
| 1 | **后端 + 测试共用一套契约** | proto 定义既是 API 文档也是测试输入。后端加字段，测试自动感知。 |
| 2 | **测试场景即时更新** | 场景清单是活的 Markdown 文件，PM/测试随时增删改，不需要改 Go 代码。 |
| 3 | **自动化回炉测试用例** | proto 或场景清单变更 → CI 自动触发 → AI 重新生成 Entry → 提交新用例 PR。零人工介入。 |
| 4 | **解放双手** | 不再有"周五晚上点 Postman"，不再有"漏测上线背锅"。精力放在定义场景和设计边界上，枯燥的重复执行交给机器。 |

> **自动化测试的最高形态不是"写代码测代码"，而是"人定场景，AI 写用例，机器跑全量"。写一次，跑无数次，每次更新都是自动的。**

---

## 第二部分：What — Ginkgo 核心骨架 + 三件套（15 分钟）

### 2.1 核心骨架：三种块（Blocks）与执行顺序

> **这是理解 Ginkgo 最重要的概念——搞懂这三种块，其他都是语法糖。**

#### 三类块速览

| 类型 | 关键字 | 作用 | 执行次数 |
|------|--------|------|:--------:|
| **容器块** `Container` | `Describe` / `Context` | 组织代码结构，嵌套定义作用域 | 1 次（注册阶段） |
| **主体块** `Subject` | `It` | 一条最小测试用例 | 每条 `It` 执行 1 次 |
| **钩子块** `Hook` | `BeforeEach` / `JustBeforeEach` / `AfterEach` | 测试前后自动执行 | 每个 `It` 前/后各执行 1 次 |

#### 容器块：Describe / Context

- **`Describe`** — 描述"一个功能模块"，通常对应 API 或业务对象
- **`Context`** — 描述"在某种条件下"，对应具体场景/前置状态

```go
Describe("渠道管理", func() {             // 一、渠道管理
    Context("创建渠道", func() {           // 1.1 创建渠道
        Context("参数校验", func() {       // 1.1.1 参数校验
            It("名称为空-返回参数错误", func() { ... })
        })
        Context("业务逻辑", func() {       // 1.1.2 业务逻辑
            It("内部渠道-创建成功", func() { ... })
        })
    })
})
```

#### 主体块：It

`It("一句话描述预期行为", func() { ... })` —— 每条 `It` 就是一条可独立执行的测试用例。`It` 中只放**验证逻辑**，不负责准备数据或清理。

#### 钩子块：BeforeEach / JustBeforeEach / AfterEach ⭐

| 钩子 | 执行时机 | 典型用途 |
|------|----------|----------|
| `BeforeEach` | 每个 `It` **之前**执行 | 准备测试数据、初始化变量 |
| `JustBeforeEach` | `BeforeEach` **之后**、`It` **之前**执行 | 执行被测试的动作（统一调用 API） |
| `AfterEach` | 每个 `It` **之后**执行 | 清理数据、重置状态 |

#### 📌 嵌套执行顺序（演讲重点）

```go
Describe("外层模块", func() {
    BeforeEach(func() { fmt.Print("A0 ") })       // ┐

    Context("内层 A", func() {
        BeforeEach(func() { fmt.Print("A1 ") })   // │ 先执行外层 BeforeEach
        JustBeforeEach(func() { fmt.Print("A2 ") }) // │ 再执行内层 BeforeEach
        AfterEach(func() { fmt.Print("A3 ") })    // │ 再执行 JustBeforeEach
        It("测试 A", func() { fmt.Print("It ") }) // │ → 然后执行 It
        AfterEach(func() { fmt.Print("A4 ") })    // │ 最后执行 AfterEach（由内向外）
    })                                            // ┘

    Context("内层 B", func() {
        // 对 内层 B 也重复相同的嵌套执行顺序
    })
})
// 输出：A0 A1 A2 It A4 A3（AfterEach 由内向外）
```

**嵌套核心规则（一句话记住）：**

> **BeforeEach 由外向内依次执行，AfterEach 由内向外逆序执行。**
> 外层负责"大环境"，内层负责"小细节"——数据隔离天然成立，测试互不干扰。

#### 💡 为什么推荐在 `BeforeEach` 中初始化变量？

**不推荐的做法**——包级变量污染：

```go
var channelID uint64 // ← 包级变量，所有测试共享
var _ = Describe("渠道管理", func() {
    BeforeEach(func() {
        channelID = createChannel() // 覆盖赋值
    })
    It("测试 A", func() { ... channelID ... })
    It("测试 B", func() { ... channelID ... })
})
// 并发运行时：测试 A 读到 B 的数据 → 随机失败
```

**推荐做法**——`BeforeEach` 内声明变量：

```go
var _ = Describe("渠道管理", func() {
    var channelID uint64 // ← 声明在 Describe 作用域内，每个 It 独立副本

    BeforeEach(func() {
        channelID = createChannel()
    })

    It("测试 A", func() { ... channelID ... })
    It("测试 B", func() { ... channelID ... })
})
// 每个 It 运行前 BeforeEach 重新赋值
// 并发安全，互不干扰
```

**关键原则**：`BeforeEach` 中只赋值不声明（反着来也行，但保持一致），确保每个 `It` 运行前拿到的是**全新的数据副本**。

### 2.2 数据驱动：DescribeTable + Entry

> **这是 AI 生成测试用例最友好的结构**

**标准 go test 表驱动写法**（过程式代码）：

```go
testCases := []testCase{
    {
        name:         "创建内部渠道-成功",
        body:         map[string]interface{}{"name": "E2E测试渠道-内部", "isFallback": 2, "type": 1},
        expectedCode: 0,
    },
    {
        name:           "创建渠道-名称为空",
        body:           map[string]interface{}{"name": "", "isFallback": 2, "type": 1},
        expectedCode:   26,
        httpStatusCode: 400,
    },
    // ... 手工维护，字段一多就乱
}

for _, tc := range testCases {
    t.Run(tc.name, func(t *testing.T) {
        req := PostApiClient("/xxx").JSON(tc.body).Expect(t)
        if tc.httpStatusCode != 0 {
            req = req.Status(tc.httpStatusCode)
        } else {
            req = req.Status(http.StatusOK)
        }
        req.Assert(jsonpath.Equal(`$.code`, float64(tc.expectedCode)))
        req.End()
    })
}
// 问题：map 无类型安全 → AI 容易编造字段名
//       控制流分支（if httpStatusCode） → AI 容易写错逻辑
//       float64 转换 → 新手 100% 踩坑
```

**Ginkgo DescribeTable 写法**（声明式数据）：

```go
type CreateChannelReq struct {
    Name       string   `json:"name"`
    IsFallback int32    `json:"isFallback"`
    Type       int32    `json:"type"`
    UserIDs    []uint64 `json:"userIds,omitempty"`
}

DescribeTable("创建渠道",
    func(req CreateChannelReq, expectedCode int) {
        resp := apiClient.CreateChannel(req)
        Expect(resp.Code).To(Equal(expectedCode))
    },

    Entry("创建内部渠道-成功",
        CreateChannelReq{Name: "E2E测试渠道-内部", IsFallback: 2, Type: 1}, 0),

    Entry("创建供应商渠道-成功",
        CreateChannelReq{Name: "E2E测试渠道-供应商", IsFallback: 2, Type: 2}, 0),

    Entry("名称为空-返回参数错误",
        CreateChannelReq{Name: "", IsFallback: 2, Type: 1}, 26),

    Entry("Type为0-返回参数错误",
        CreateChannelReq{Name: "无类型渠道", IsFallback: 2, Type: 0}, 26),

    Entry("创建经销商渠道(type=3)-成功",
        CreateChannelReq{Name: "E2E测试渠道-经销商", IsFallback: 2, Type: 3}, 0),
)
```

**为什么这对 AI 更友好？**

```
1. Entry 是独立的一行 — LLM 擅长逐行生成，不容易断
2. struct 有类型 — AI 从类型定义知道有哪些字段，不会编造
3. 编译期检查 — 字段写错当场红字，不会跑到一半才发现
4. 无控制流分支 — 没有 if httpStatusCode != 0 这种逻辑，每条 Entry 纯数据
```

### 2.3 断言：Gomega — 会说话的错误信息

```go
// ✗ jsonpath 风格：失败信息需要二次查代码才能定位
jsonpath.Equal(`$.code`, float64(0))
// → expected value at `$.code` to be 0, but got 26

// ✓ Gomega：失败信息直接告诉你业务含义
Expect(resp.Code).To(Equal(0))
// → Expected <26> to equal <0>

// ✗ jsonpath 风格：数组断言不直观
jsonpath.GreaterThan(`$.data.list`, 0)  // 只能用在数组字段！

// ✓ Gomega：语义清晰
Expect(resp.Data.Items).NotTo(BeEmpty())
Expect(resp.Data.Items).To(HaveLen(3))
Expect(resp.Data.Total).To(BeNumerically(">", 0))

// ✗ 标准断言：复杂条件写起来啰嗦
if code != 0 && code != 26 { t.Fatal("unexpected code") }

// ✓ Gomega：组合匹配一目了然
Expect(resp.Data.Items).To(ContainElement(
    HaveField("Name", "E2E测试渠道-内部"),
))
Expect(resp.Code).To(SatisfyAny(
    Equal(0),       // 成功
    Equal(26),      // 参数错误
))
```

**常用 Gomega 匹配器速查**：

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
| `Succeed()` | err == nil | `Expect(err).To(Succeed())` |
| `HaveOccurred()` | err != nil | `Expect(err).To(HaveOccurred())` |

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

**Step 3**：用 Gomega 替代 jsonpath（2 分钟）

```go
// ✗ jsonpath → 字符串路径，IDE 不感知
jsonpath.Equal(`$.code`, float64(0))
jsonpath.Present(`$.data.id`)

// ✓ Gomega → 类型安全，IDE 自动补全
Expect(resp.Code).To(Equal(0))
Expect(resp.Data.ID).NotTo(BeZero())
```

**Step 4**：看一次失败的输出（2 分钟）

| 标准 go test + jsonpath 失败时 | Ginkgo 失败时 |
|---|---|
| `--- FAIL: TestCreateChannel/创建渠道-名称为空 (0.02s)` <br> `JSON path "$.code" expected to be 0, but got 26` | `[FAIL] 渠道管理 创建渠道 名称为空-返回参数错误 [It]` <br> `Expected <26> to equal <0>` <br> `/path/to/channel_test.go:45` |
| 只能看到哪个 test 函数失败，子测试名不显眼 | 精确到场景，一眼看到值，所见即所得 |

**Step 5**：让 AI 生成新用例（2 分钟）

> 现场演示：把一个 proto 定义 + 上面的 DescribeTable 示例喂给 AI，让它生成"审批节点创建"的测试套件。30 秒出结果，3 条 Entry 编译通过。

**关键收获**：

| | 标准 go test 表驱动 | DescribeTable |
|---|---|---|
| 代码行数（7 用例） | ~60 行 | ~30 行 |
| AI 生成成功率 | ~70% | ~95% |
| 新增用例成本 | 写 struct + 控制流 | 加一行 `Entry(...)` |
| 失败定位时间 | 翻日志 >30s | 读输出 <5s |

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

### 4.3 API Client 封装示例

```go
// pkg/client/client.go
package client

import (
    "encoding/json"
    "net/http"
    "digitizing_center/test/pkg/auth"
)

var API *Client

type Client struct {
    BaseURL string
    HTTP    *http.Client
}

func NewClient(baseURL string) *Client {
    return &Client{
        BaseURL: baseURL,
        HTTP:    &http.Client{Timeout: 10 * time.Second},
    }
}

// doPost 通用 POST 请求（封装 token + headers）
func (c *Client) doPost(path string, reqBody, respData interface{}) (*Response, error) {
    body, _ := json.Marshal(reqBody)
    req, _ := http.NewRequest("POST", c.BaseURL+path, bytes.NewReader(body))
    req.Header.Set("Authorization", "Bearer "+auth.TokenMgr.GetAccessToken())
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("x-device-id", "1234567")
    req.Header.Set("x-menu-id", "1034")

    rawResp, err := c.HTTP.Do(req)
    if err != nil { return nil, err }
    defer rawResp.Body.Close()

    var resp Response
    json.NewDecoder(rawResp.Body).Decode(&resp)
    if respData != nil && resp.Data != nil {
        json.Unmarshal(resp.Data, respData)
    }
    return &resp, nil
}

// Response 统一响应格式
type Response struct {
    Code  int             `json:"code"`
    Msg   string          `json:"msg"`
    Data  json.RawMessage `json:"data"`
}
```

### 4.4 自定义匹配器 — 减少重复断言

```go
// pkg/matcher/biz.go
package matcher

import "github.com/onsi/gomega/types"

// HaveCode 业务 code 匹配器
func HaveCode(expected int) types.GomegaMatcher {
    return WithTransform(func(resp *client.Response) int {
        return resp.Code
    }, Equal(expected))
}

// 使用：Expect(resp).To(HaveCode(0))
```

### 4.5 CI 集成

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

### 4.6 让 AI 写出更好测试的 Prompt 模板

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

### 4.7 渐进式推广策略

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

## 第五部分：Q&A（10 分钟）

### 常见问题预答

| 问题 | 回答 |
|------|------|
| **现在还没有自动化测试，从零开始难吗？** | 不难。今天就能搭好第一个 suite，下周就能覆盖一个模块 |
| **Ginkgo 学习曲线陡吗？** | 三个概念就够了：`DescribeTable` + `Entry` + `Expect`，15 分钟上手 |
| **和标准 go test 冲突吗？** | 零冲突。Ginkgo 就是 `go test` 的 wrapper，同一包里可以混用 |
| **CI 要改吗？** | 不改。`go test ./...` 照样跑，CI 脚本一行不动 |
| **运行速度怎样？** | Ginkgo 内置并行执行（`ginkgo -p`），比串行 go test 快 N 倍 |

---

## 附录

### A. 预习材料（分享前 5 分钟可看完）

- [Ginkgo 官方 Quick Start](https://onsi.github.io/ginkgo/#getting-started)

### B. 会后可拿走的资料

| 资料 | 形式 |
|------|------|
| 改造后的示例 repo | `ginkgo-tutorial/example/` |
| AI Prompt 模板 | 本文档 4.6 节 |
| 迁移 checklist | 本文档 4.7 节 |
| Gomega 匹配器速查表 | 本文档 2.3 节 |

### C. 依赖安装

```bash
go get github.com/onsi/ginkgo/v2/ginkgo
go get github.com/onsi/gomega
```

### D. 时长分配

| 环节 | 时长 | 占比 |
|------|:---:|------|
| Why — 痛点共鸣 | 8 min | ████░░░░░░░░░░░░░░░ |
| What — 核心概念 | 15 min | ███████░░░░░░░░░░░░ |
| How — 现场改造（最干货） | 15 min | ███████░░░░░░░░░░░░ |
| Production — 落地 | 12 min | ██████░░░░░░░░░░░░ |
| Q&A + 动手 | 10 min | █████░░░░░░░░░░░░░ |
| **总时长** | **60 min** | |
