# SPEECH_SCRIPT_V2：用 Ginkgo+Gomega 实现 AI 驱动的自动化测试

> **时长**：60 分钟（含 Q&A 10 分钟）\
> **风格**：口语化，有互动，有 demo\
> **对象**：后端开发同学

---

## 开场（2 分钟）

大家好，今天分享的主题是《用 Ginkgo + Gomega 实现 AI 驱动的自动化测试》。

先定个调：**今天的目标是"听完就能上手，回去就能开始写你的第一条用例"**。

节奏是这样——先讲 Why，为什么我们要折腾自动化测试。再讲 What，Ginkgo 是个什么东西。然后是 How，现场带你跑一遍。最后是 Production，回到真实项目怎么落地。

好，进入第一部分。

---

## 第一部分：Why — 为什么要测试 & 为何引入这个框架？（8 分钟）

### 1.1 痛点：手工测试的五个死局（3 分钟）

[📺 Slide: 痛点总览 — pain-points.jpg]

在坐的都是后端同学，我问你们一个问题：**有没有经历过这种场景？**

改了一个字段名，主流程测了没问题，上线了。第二天报表导出挂了。——两个看似无关的功能，藏着一条运行时依赖。这叫**蝴蝶效应**。没有测试兜底，每一次重构都是在赌运气。

再比如测权限功能：建用户、配角色、绑权限、造数据，然后才到验证那一步。15 分钟准备，30 秒验证。**手工测试 90% 的时间花在了准备条件上，而不是验证逻辑。**

还有漏测死局："全量回归要 2 小时，我只跑了改动的部分。"上线后改动没问题，副作用把没人跑的模块炸了。漏测不是因为不认真，是因为手工全量回归不可持续。

[互动] 有没有同学遇到过类似的？举个手我看看……

好，那我们来看看，Ginkgo + Gomega 怎么破这些局。

重构引起蝴蝶效应？全量自动化回归，改一行跑全量，5 分钟扼杀连锁反应。
前置基建繁重？造数据的逻辑写成可复用的代码，BeforeEach 每次自动执行，人手只做一次。
人工执行失焦？AI + DescribeTable 穷举边界，机器跑不会划水。
反馈周期 3 天？测试左移到提交之前，`ginkgo --label-filter="p0"` 30 秒出结果，Bug 在代码提测前就修掉。

### 1.2 破局：人搭框架，AI 生成用例（2 分钟）

[📺 Slide: 人搭框架 AI 生成用例 — human-ai-flow.jpg]

既然手工不可持续，那能不能让 AI 替我们写测试？答案是肯定的——但前提是：**人先把框架搭好，AI 才能稳定产出。**

AI 不是来取代测试的，是来消除重复劳动的。Ginkgo 框架本身解决了执行层的问题——BeforeEach 自动准备数据、DescribeTable 声明式填表、CI 自动运行。AI 在此之上提供两个人工做不到的增量价值：

**第一，边界穷举。** 人脑穷举 "type × isFallback = 15 种组合"，漏一半。AI 根据接口定义生成全量组合，一行一个 Entry，编译器兜底。

**第二，知识沉淀。** 测试步骤在 A 的脑子里，B 接手要重新摸一遍业务。现在中文场景描述 → AI 翻译成 Go 用例 → 团队共享一份可执行的业务说明书。

> **核心分工：人用中文定义业务场景 → AI 生成 Entry 用例 → 编译器做类型兜底。人出思路，AI 出体力，编译器把关。**

### 1.3 选型：为什么选 Ginkgo 而不是其他？（3 分钟）

[📺 Slide: 三个关键优势 — three-reasons.jpg]

你可能会问：测试框架那么多，凭什么选 Ginkgo？

我们的选型逻辑很直接：**核心需求是"AI 能帮忙写"**。这不是技术问题，是生产力问题。

我们对比了 4 种方案：
- 标准 go test + 表驱动：AI 生成成功率两颗星，适合纯单测
- apitest + jsonpath：我们少量在用，三颗星
- **Ginkgo + Gomega：AI 生成成功率五颗星**，是今天的主角
- godog/Gherkin：学习成本高，但 PM 可读

Ginkgo 胜出有三个关键理由：

**第一，DescribeTable + Entry**——一行就是一条用例。其他框架写测试是写流程，Ginkgo 写测试是填表格。对 AI 来说，填表格比写流程靠谱得多。

写流程：创建请求 → 设置 header → 发请求 → 断言 code → 断言字段 → End。
填表格：`Entry("场景名", 输入参数, 期望结果)`。

**第二，Describe / Context 嵌套**——测试结构就是业务结构。用嵌套就能表达"在什么条件下、做什么事、期望什么结果"。写测试就像画业务流程图。

**第三，Label 标签机制**——按场景精准运行。改权限代码？只跑 Label("permission") 的用例。不用陪跑无关测试。跑测试不再是一件需要心理建设的事。

[📺 过渡页]

好，Why 部分就到这。接下来进入 What 部分，看看 Ginkgo 的核心骨架长什么样。

---

## 第二部分：What — Ginkgo 核心骨架（15 分钟）

### 2.1 四类块：Describe / Context / BeforeEach / It（6 分钟）

[📺 Slide: Bank Account 示例代码]

直接看代码。这是一个银行存款的测试用例，我把它拆成四类块：

```go
var _ = Describe("Bank Account", func() {
    var account *Account

    BeforeEach(func() {
        account = NewAccount(100)
    })

    Context("存款", func() {
        It("存款后余额增加", func() {
            account.Deposit(50)
            Expect(account.Balance).To(Equal(150.0))
        })
    })

    Context("取款", func() {
        It("取款成功余额减少", func() { ... })
        It("余额不足时取款失败，余额不变", func() { ... })
    })
})
```

**四类块各司其职，记住四句话就够了：**

| 块 | 一句话 |
|------|--------|
| `Describe` | 描述被测主体，组织代码结构 |
| `Context` / `When` | 嵌套表达业务场景，条件越具体层次越深 |
| `It` | 一条用例，只放断言，不负责准备数据 |
| `BeforeEach` / `AfterEach` | 每个 It 前后自动执行，确保互不干扰 |

[📺 Slide: 四类块执行顺序 — block-execution.jpg]

**执行顺序**：BeforeEach 外层 → 内层 → It → AfterEach 内层 → 外层。外层搭环境，内层补细节。

还有个关键点：**变量要声明在 Describe 内、在 BeforeEach 中赋值**。这样确保每个 It 拿到的数据都是全新的，互不干扰。

📎 配套案例：test1 — 四类块骨架，test5 — AfterEach 资源清理

### 2.2 数据驱动：DescribeTable + Entry（3 分钟）

[📺 Slide: DescribeTable 概念 — describe-table.jpg]

刚才我们看到一条 It 测一个场景。那如果要测 10 个相似场景呢？不用写 10 个 It。

Ginkgo 的 **DescribeTable** 把测试变成了声明式数据——函数体只写一次，后面的 Entry 只管填数据：

```go
DescribeTable("计算两数之和",
    func(a, b, expected int) {
        Expect(Add(a, b)).To(Equal(expected))
    },
    Entry("正数相加", 2, 3, 5),
    Entry("含负数", -1, 1, 0),
    Entry("零加零", 0, 0, 0),
)
```

三件事值得注意：

**第一，每一行 Entry 就是一条业务场景。** 不需要 for 循环、不需要 if 分支。新增用例=加一行，改参数=改一行。

**第二，参数顺序即协议。** Entry 的参数顺序必须匹配测试函数的形参——编译器直接检查，顺序错了就编译不过。

**第三，零控制流。** 没有分支、没有循环。每条 Entry 纯数据，AI 只需要填参数，不需要理解控制逻辑。

> **核心价值：写测试不是写代码，而是定义场景。新增场景就是加一行 Entry，不改控制流，不改断言逻辑。**

### 2.3 断言：Gomega + 自定义匹配器（3.5 分钟）

[📺 Slide: 基本断言 + 复合断言]

断言是测试的判官——Gomega 的判官开口说人话。

```go
Expect(resp.Code).To(Equal(0))
```

失败时告诉你：`Expected <26> to equal <0>`。直接说"期望是 0，实际是 26"，不用翻代码猜。

还有复合断言：

```go
// 组合条件
Expect(resp.Code).To(SatisfyAny(Equal(0), Equal(26)))

// 嵌套结构检查
Expect(resp.Data.Items).To(ContainElement(
    HaveField("Name", "E2E测试渠道-内部"),
))
```

[📺 Slide: 自定义匹配器代码]

写多了你会发现，有些断言反复出现——验证 code、验证 msg、验证某个字段。每次都拆响应太烦了。这时候可以封装自定义匹配器：

```go
func HaveCode(expected int) types.GomegaMatcher {
    return WithTransform(func(resp *client.Response) int {
        return resp.Code
    }, Equal(expected))
}
```

然后测试里直接写：

```go
Expect(resp).To(HaveCode(0))
Expect(resp).To(HaveMsg("参数不能为空"))
```

匹配器都基于统一响应体做断言，底层 HTTP 细节被屏蔽了。你只需要关心业务字段，不用管状态码、header、JSON 解析。**业务匹配器是 Gomega 的精髓——把"如何断言"沉淀成团队共享词汇，测试代码读起来像业务规则。**

### 2.4 标签机制：Label — 按需运行（2.5 分钟）

[📺 Slide: Label 示例代码]

Label 是 Ginkgo 的测试分类器——给每条用例贴标签，按标签精准运行。

```go
var _ = Describe("渠道管理", Label("module-suggestion", "p0"), func() {
    It("获取渠道详情", Label("p0"), func() { ... })
    It("获取不存在的渠道", Label("p2"), func() { ... })
})
```

**常用场景：**

```bash
# 只跑 P0 用例（PR CI 门禁）
ginkgo --label-filter="p0" --fail-fast ./specs/...

# 排除 flaky 测试
ginkgo --label-filter="!flaky" ./specs/...

# 跑某个模块的全部用例
ginkgo --label-filter="module-suggestion" ./specs/...
```

**Label 使用建议**：只用两个正交维度。

| 标签 | 含义 | 运行时机 |
|------|------|:--------:|
| `p0` - `p2` | 重要性 | PR 必跑 / 合并前 / 夜间全量 |
| `flaky` / `module-xxx` | 状态/归属 | 单独重试 / 改某模块时只跑该模块 |

两套维度正交，每条用例最多打 1 个优先级 + 0~N 个辅助标签。

[📺 过渡页]

好，What 部分到此结束。接下来进入第三部分——动手跑案例。

---

## 第三部分：How — 动手运行配套案例（15 分钟）🔥

[📺 Slide: 五個案例一覽表]

> 演讲提示：切到终端，提前打开 tab。

概念讲完了，现在直接跑起来感受一下。我准备了 5 个案例，建议从 test1 开始按顺序跑：

**test1 — 四类块骨架（3 分钟）**
```bash
ginkgo -v ./test1/
```
看，Describe 套 Context，Context 套 It。BeforeEach 在 It 前面自动执行。输出的缩进层次就是代码里的嵌套层次。代码怎么嵌套，输出就怎么缩进，非常直观。

**test2 — DescribeTable + 失败输出（4 分钟）**
```bash
ginkgo -v ./test2/
```
这里我故意写了一个错误的 Entry，看 Gomega 的失败输出——"Expected X to equal Y"，一目了然。这就是会说话的错误信息。

**test3 — 嵌套 Context + BeforeEach（3 分钟）**
```bash
ginkgo -v ./test3/
```
演示内层 BeforeEach 只在对应 Context 下执行，外层不受影响。

**test4 — Eventually 异步等待（2 分钟）**
```bash
ginkgo -v ./test4/
```
异步场景下轮询等待，超时自动失败。

**test5 — AfterEach 资源清理（3 分钟）**
```bash
ginkgo -v ./test5/
```
AfterEach 自动清理临时文件，用例跑完不留痕迹。

> 🚀 还没搭好环境？参照 QUICK_START.md 完成 Ginkgo 脚手架搭建和 Hello World，5 分钟搞定。

**关键收获**：跑完这 5 个案例，你已经掌握了 Ginkgo 80% 的日常用法。剩下的就是根据业务场景灵活组合。

[📺 过渡页]

demo 跑完了。回到你的项目，你可能会想：这东西在真实项目里怎么落地？

---

## 第四部分：Production — 落地方案（12 分钟）

### 4.1 推荐分层架构（2 分钟）

[📺 Slide: 分层架构图]

我们推荐的分层架构，三层职责非常清晰：

```
test/
├── pkg/          # 框架层——放一次，到处用
│   ├── client/   #   HTTP 客户端封装
│   ├── fixture/  #   测试夹具/用户管理
│   └── matcher/  #   自定义匹配器
├── specs/        # 用例层——按模块分目录
│   └── suggestion/
└── data/         # 数据层——全局 seed/cleanup
```

这个结构的好处是：框架代码和测试代码分离。pkg 下的东西一次封装，所有 specs 复用。新增模块只需要在 specs 下建个目录、写 seed.sql、写测试用例就行。

### 4.2 CI 集成（1 分钟）

[📺 Slide: Makefile 片段]

CI 集成很简单，一个 Makefile 搞定：

```makefile
test-p0:
    ginkgo --label-filter="p0" --fail-fast ./specs/...

test-report:
    ginkgo -r --junit-report=report.xml ./specs/...
```

门禁用 `--label-filter="p0"`，全回归用 `ginkgo -r`，生成 JUnit 报告对接 CI 平台。

### 4.3 项目实战：user_server 试点数据（4 分钟）

[📺 Slide: 试点数据表格]

接下来给大家看一组真实数据。这是我们已经在 user_server 项目里跑通的试点结果：

| 维度 | 实际数据 |
|------|--------|
| 覆盖模块 | channel（渠道/节点/用户）+ suggestion（意见/回复/收件箱）|
| 覆盖 API 端点 | **21 个** HTTP 端点 |
| 测试用例总数 | **约 126 条**（含 Entry 展开）|
| AI 辅助生成占比 | **80%+** 用例由 AI 根据 handler + proto 生成初稿 |
| 单模块跑完耗时 | **< 30 秒**（含 BeforeSuite seed + AfterSuite cleanup）|

**典型用例长这样：**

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
            Entry("类型1-管理流程与制度", ..., float64(0)),
            Entry("类型2-生产环节",       ..., float64(0)),
            Entry("类型3-销售渠道",       ..., float64(0)),
            // 一共 6 种类型，一行一个 Entry
        )
    })
})
```

**落地过程中的关键决策：**

第一，**测试数据双层 seed**：全局共享数据放 `data/global/`，模块专属数据放 `specs/<module>/seed.sql`。BeforeSuite 跑两次，cleanup 反向执行，模块之间互不污染。

第二，**统一响应断言**：自定义 `BeSuccess` / `HaveCode` / `HaveHTTPCode` 三个 matcher，把 100+ 处响应断言压成一行 `Expect(resp).To(BeSuccess())`。

第三，**Label 双标签法**：每条 Describe 同时打 `Label("channel", "channel_create")`——一个跑整个模块，一个跑单个端点，定位回归问题效率更高。

### 4.4 常见踩坑：这样写就会翻车（5 分钟）

> 全文都在讲怎么做对，但避坑往往比学新姿势更值钱。下面 4 个反例都是真实场景里栽过的跟头。

**坑 1：变量在 Describe 顶层赋值，用例之间串数据**

```go
// ❌ 反例
var _ = Describe("Account", func() {
    account := NewAccount(100)   // 只赋值一次！
    It("存款", func() { account.Deposit(50) })
    It("初始余额", func() {
        Expect(account.Balance).To(Equal(100.0))  // 💥 实际是 150
    })
})
```

Ginkgo 的 Describe 函数体在**启动阶段**跑一次，不是每条 It 都跑。共享状态必须放进 BeforeEach。

```go
// ✅ 正例
var _ = Describe("Account", func() {
    var account *Account
    BeforeEach(func() { account = NewAccount(100) })
    It("存款", func() { account.Deposit(50) })
    It("初始余额", func() { Expect(account.Balance).To(Equal(100.0)) })
})
```

**坑 2：并行模式下多个 worker 抢同一张表**

多个 worker 同时连一个 MySQL，BeforeSuite 各跑各的 seed，主键冲突。

```go
// ✅ 正例：用 GinkgoParallelProcess() 给每个 worker 分一个独立 schema
var _ = BeforeSuite(func() {
    suffix := GinkgoParallelProcess()
    dsn := fmt.Sprintf("%s_test_%d", cfg.DSN, suffix)
    Expect(bootstrap.InitDB(dsn)).To(Succeed())
    bootstrap.ExecFile("seed.sql")
})
```

集成测试默认就要考虑并行，从一开始就把"每个进程一份数据"作为前提，不要等 CI 抢库报红再补。

**坑 3：AfterEach 写成 defer**

```go
// ❌ 反例
It("写临时文件", func() {
    f, _ := os.CreateTemp("", "x")
    defer os.Remove(f.Name())   // 超时了就来不及跑
})
```

如果用例超时，Ginkgo 直接 kill 当前 goroutine，defer 来不及跑。清理逻辑必须交给 Ginkgo 托管的 `DeferCleanup` 或 `AfterEach`。

```go
// ✅ 正例
It("写临时文件", func() {
    f, _ := os.CreateTemp("", "x")
    DeferCleanup(os.Remove, f.Name())
})
```

| 场景 | defer 的表现 |
|------|------|
| 用例超时（SpecTimeout）| Ginkgo 直接 kill goroutine，defer 来不及跑 |
| BeforeEach 里就失败 | 根本进不去 It，defer 没机会注册 |
| 并行 worker 被 kill | 进程直接死，所有 defer 都不跑 |

> **教训**：清理逻辑必须交给 Ginkgo 框架——`DeferCleanup` / `AfterEach` / `AfterSuite`，框架保证在超时、panic、并行崩溃等所有场景下都按倒序执行。

[📺 过渡页]

好，Production 部分就到这里。最后我们聊聊怎么用 AI 把写测试这件事本身也自动化掉。

---

## 第五部分：进阶 — AI 驱动测试工作流（10 分钟）

### 5.1 Prompt 模板：让 AI 写出更好的测试（2 分钟）

AI 写测试的质量取决于你喂什么。给一份业务清单 + 一份接口实现，AI 就能稳定产出可编译的 DescribeTable；只丢一句"帮我写测试"，得到的就是占位符。

**模板 1：新功能生成测试用例**（最常用）

```
你是一个 Go 测试工程师。基于以下两份资料，用 Ginkgo + DescribeTable
为 <功能名> 生成测试套件。

【输入 1：测试用例清单】
<场景名 → 入参 → 预期 HTTP 状态码 → 预期业务 code/msg>

【输入 2：接口 logic 文件】
<粘贴 logic 代码或文件路径>

要求：
1. 正向用例 ≥ 3 个，异常用例 ≥ 1 个
2. 每个 Entry 用中文场景名，与清单一一对应
3. HTTP 调用统一走 test/pkg/client；断言优先用业务匹配器
```

**模板 2：为改动生成回归测试**

```
基于以下 git diff，找出受影响的 API 端点。
为每个受影响的功能点，生成一个 Ginkgo Context("xxx") 回归测试块，
用 Label("regression") 标记。
```

三份模板收录在 `ai/prompts/` 目录下，会后直接复制使用。

### 5.2 Skill Command：一键生成测试（2 分钟）

把上面的模板注册为自定义 Skill，以后在终端敲一行命令就能生成测试：

```bash
/gen-test 用例清单：<URL 或本地路径> logic 文件：<路径>
```

**效果**：不用粘贴 Prompt、不用切换窗口。Skill 自动拉清单、读 logic、生成 Entry，跑一遍 go vet + ginkgo build 验证，完成后可直接 `/commit` 提交。

**适合场景**：新接口写完 handler 后，顺手敲一条命令生成测试套件。

### 5.3 Sub-agent：并行回归验证（2 分钟）

改动涉及多个模块时，让 AI 自动拆解任务、并行验证：

```bash
/regress-diff
```

**背后逻辑**：
- 主 agent 分析 git diff，拆出 N 个受影响端点
- 每个端点分配一个 sub-agent 并行生成回归测试
- 全部跑完后汇总报告：哪些端点覆盖了、哪些遗漏

**效果**：改了一个核心函数，10 分钟后收到 5 个端点的回归测试 PR，CI 全绿。

### 5.4 日常提交流程闭环（1 分钟）

```bash
1. 改完 handler 代码
2. /gen-test 生成测试用例      # Skill 调用
3. ginkgo run ./specs/...     # 本地验证
4. /commit                     # 自动提交
```

> **核心理念**：写测试不应该是一个需要单独安排的任务。它应该是"改完代码 → 敲一条命令 → 测试就生成了"的自然环节。

### 5.5 终极愿景：解放双手（1.5 分钟）

[📺 Slide: 终极愿景图 — ultimate-vision.jpg]

最后说说我们的愿景。四个目标，逐个落地：

| # | 目标 | 现状 → 未来 |
|---|------|-----------|
| 1 | **后端 + 测试共用一套契约** | 提测前通过测试点汇总表格生成用例 |
| 2 | **测试场景即时更新** | 场景清单是活的 Markdown 文件，测试随时增删改 |
| 3 | **无人值守的自动化回归** | 每天半夜定时触发全量回归，自动推送报告 |
| 4 | **解放双手** | 精力放在定义场景和设计边界上，枯燥的执行交给机器 |

> **自动化测试的最高形态不是"写代码测代码"，而是"人定场景，AI 写用例，机器跑全量"。写一次，跑无数次，每次更新都是自动的。**

### 5.6 FAQ：后端同学最常问的 5 个问题（1.5 分钟）

散场前再补一组高频疑问：

| 担忧 | 答案 |
|------|------|
| **要不要 mock 数据库？** | 集成测试用真 DB，单测用 Fake Repo，不要用 SQL mock |
| **数据库状态怎么管理？** | **seed + cleanup**：每个套件在 seed.sql 定义共用数据，跑完 cleanup 自动清理 |
| **Ginkgo 比 go test 慢多少？** | Suite 启动多 ~40ms，对集成测试可忽略。`ginkgo -p` 并行反而比串行快 |
| **gRPC 不是 HTTP，能用吗？** | 推荐用 HTTP 测。gRPC 改接口要更新 proto 依赖成本高，HTTP 网关即可覆盖 |
| **和现有 go test 能共存吗？** | 能。`go test ./...` 一条命令全跑。已有测试不用改，各取所长 |

> **一句话**：Ginkgo 不要求你推翻现有测试体系。它是在 go test 之上的一层 DSL，用在它擅长的地方就行。

---

## 结尾（1 分钟）

好，今天的分享就到这里。

最后送大家一句话：**测试不是成本，是对信心的投资。Ginkgo 让写测试像填空一样简单，AI 让填空变成自动的。**

会后所有资料都在 repo 里——快速入门指南、AI Prompt 模板、配套案例源码、Gomega 匹配器速查表。欢迎大家来拷资料、跑案例。

谢谢大家！

---

## 附录：会后可拿走的资料

| 资料 | 位置 |
|------|------|
| 快速入门指南 | `QUICK_START.md` |
| AI Prompt 模板 | `ai/prompts/` |
| Claude Code Skill 定义 | `ai/skills/gen-test.md` |
| 配套案例源码 | `test1/` ~ `test5/` |
| Gomega 匹配器速查表 | README.md §2.3 |
| 本篇演讲稿 | `SPEECH_SCRIPT_V2.md` |
