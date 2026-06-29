# 演讲稿：用 Ginkgo + Gomega 实现 AI 驱动的自动化测试

> **时长**：60 分钟（含 Q&A 10 分钟）\
> **对象**：后端开发同学\
> **风格**：口语化，有 demo 穿插，有互动预留

---

## 开场（2 分钟）

[📺 Slide: 标题页 — 《用 Ginkgo + Gomega 实现 AI 驱动的自动化测试》]

大家好，今天分享的主题是《用 Ginkgo + Gomega 实现 AI 驱动的自动化测试》。

先简单说下今天的目标：**听完就能上手，回去就能开始写你的第一条用例**。不需要你们记住多少概念，我会把核心的东西控制在三个以内，剩下的都是肌肉记忆。

今天的节奏是这样——先讲 Why，为什么我们要折腾自动化测试。再讲 What，Ginkgo 是个什么东西。然后是 How，现场带你跑一遍。最后是 Production，回到真实项目怎么落地。

好，进入第一部分。

---

## 第一部分：Why — 为什么要测试 & 为何引入这个框架（8 分钟）

### 1.1 为什么需要做自动化测试？（4 分钟）

[📺 Slide: 痛点总览 — pain-points.jpg]

在坐的都是后端同学，我问一个问题：**你们有没有经历过这样的场景？**

改了一个字段名，主流程测了没问题，上线了。第二天报表导出挂了。两个看似无关的功能，藏着一条运行时依赖。这就是**蝴蝶效应**——没有测试兜底，每一次重构都是在赌运气。

再比如测一个权限功能，你需要建用户、配角色、绑权限、造数据，然后才到验证那一步。15 分钟准备，30 秒验证。**手工测试 90% 的时间花在了"准备条件"上，而不是"验证逻辑"**。

还有**漏测死局**："全量回归要 2 小时，我只跑了改动的部分。"上线后改动没问题，副作用把没人跑的模块炸了。漏测不是因为不认真，是因为手工全量回归不可持续。

[互动] 有没有同学遇到过类似的情况？举个手我看看……好，不少。

那我们来看看，Ginkgo + Gomega 是怎么破这些局的。

重构引起蝴蝶效应？全量自动化回归，改一行跑全量，5 分钟扼杀连锁反应。
前置基建繁重？造数据的逻辑写成可复用的代码，BeforeEach 每次自动执行，人手只做一次。
冒烟测试耗时 1h+？用例文档直接翻译成 `Entry(...)`，1 小时变 30 秒。

### 1.2 为什么选 Ginkgo 而不是其他？（2.5 分钟）

[📺 Slide: 三个关键优势 — three-reasons.jpg]

接下来你们可能会问：测试框架那么多，凭什么选 Ginkgo？

我们的选型逻辑其实很直接——**核心需求是"AI 能帮忙写"**。这不是技术问题，是生产力问题。

我们对比了四种方案：
- 标准 `go test` + 表驱动：AI 生成成功率两颗星，适合纯单测
- apitest + jsonpath：我们少量在用，三颗星
- **Ginkgo + Gomega：AI 生成成功率五颗星** ✅
- godog/Gherkin：学习成本高，但 PM 可读

Ginkgo 胜出有三个关键理由：

**第一，DescribeTable + Entry。** 别的框架写测试是写流程，Ginkgo 写测试是填表格。对 AI 来说，填表格比写流程靠谱得多。

什么叫写流程？创建请求 → 设置 header → 发请求 → 断言 code → 断言字段 → End。
什么叫填表格？`Entry("场景名", 输入参数, 期望结果)`。**一行就是一条用例。**

**第二，Describe / Context 嵌套。** 测试结构就是业务结构。用嵌套就能表达"在什么条件下、做什么事、期望什么结果"。写测试就像画业务流程图。

**第三，Label 标签机制。** 改权限代码？只跑 Label("permission") 的用例。不用陪跑无关测试。跑测试不再是一件需要心理建设的事。

### 1.3 人搭框架，AI 生成用例（1.5 分钟）

[📺 Slide: 人搭框架 AI 生成用例 — human-ai-flow.jpg]

最后一个观点：**AI 不是来取代测试的，是来消除重复劳动的。**

核心分工：**人用中文定义业务场景 → AI 生成 Entry 用例 → 编译器做类型兜底。** 人出思路，AI 出体力，编译器把关。

跑测试像格式化代码一样轻——敲一条命令，只跑你改过的部分，30 秒出结果，不打断思路。

[📺 过渡 Slide: "概念讲完了，我们来看代码"]

好，Why 部分就到这。接下来我们进入 What 部分，看看 Ginkgo 的核心骨架长什么样。

---

## 第二部分：What — Ginkgo 核心骨架 + 三件套（15 分钟）

### 2.1 一个案例看懂核心骨架（6 分钟）

[📺 Slide: Bank Account 示例代码]

直接看代码。这是一个银行存款的测试用例，我把它拆成四类块：

```go
var _ = Describe("Bank Account", func() {

    var account *Account

    BeforeEach(func() {
        account = NewAccount()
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
| `BeforeEach` / `AfterEach` | 每个 `It` 前后自动执行，确保互不干扰 |

[📺 Slide: 四类块执行顺序 — block-execution.jpg]

**执行顺序很重要**：BeforeEach 外层 → 内层 → It → AfterEach 内层 → 外层。外层搭环境，内层补细节。

还有一个细节：变量声明在 Describe 内、BeforeEach 中赋值。这样确保每个 It 拿到的数据互不干扰。

> 这里我快速提一下 test1 和 test5 两个配套案例，会后可以自己跑跑看。

### 2.2 数据驱动：DescribeTable + Entry（4 分钟）

[📺 Slide: DescribeTable 概念 — describe-table.jpg]

好，刚才我们看到的是"一条 It 测一个场景"。那如果我要测 10 个相似场景呢？写 10 个 It？不用。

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

**三件事值得注意：**

第一，每一行 Entry 就是一条业务场景。不需要写 for 循环、不需要 if 分支。新增用例=加一行，改参数=改一行。

第二，参数顺序即协议。Entry 的参数顺序必须匹配测试函数的形参——编译器直接检查，顺序错了就编译不过。

第三，零控制流。没有分支、没有循环。每条 Entry 纯数据，AI 只需要填参数，不需要理解控制逻辑。

> **核心价值**：写测试不是写代码，而是定义场景。新增场景就是加一行 `Entry(...)`，不改控制流，不改断言逻辑。

### 2.3 断言：Gomega — 会说话的错误信息（2.5 分钟）

[📺 Slide: 基本断言 + 复合断言]

接下来是断言。断言是测试的判官——Gomega 的判官开口说人话。

```go
Expect(resp.Code).To(Equal(0))
```

失败时告诉你：`Expected <26> to equal <0>`。直接说"期望是 0，实际是 26"，不用翻代码猜。

Gomega 还支持复合断言：

```go
Expect(resp.Code).To(SatisfyAny(
    Equal(0),       // 成功
    Equal(26),      // 参数错误
))

Expect(resp.Data.Items).To(ContainElement(
    HaveField("Name", "E2E测试渠道-内部"),
))
```

[📺 Slide: 匹配器速查表]

给大家一份常用匹配器速查表（指屏幕），你写测试时候 80% 的场景逃不出这张表。

### 2.4 标签机制：Label — 按需运行，不陪跑（2.5 分钟）

最后一个概念：Label。

Label 是 Ginkgo 的测试分类器——给每条用例贴标签，按标签精准运行。

```go
var _ = Describe("渠道管理", Label("suggestion", "p0"), func() {
    It("获取渠道详情", Label("smoke"), func() { ... })
    It("获取不存在的渠道", Label("error-path"), func() { ... })
})
```

**常用场景**：
```bash
# 只跑冒烟用例
ginkgo --label-filter="smoke" ./specs/...

# 只跑 P0 用例（CI 门禁）
ginkgo --label-filter="p0" --fail-fast ./specs/...

# 排除 flaky 测试
ginkgo --label-filter="!flaky" ./specs/...
```

标建议大家至少用起来 p0/p1/p2 和 smoke 这两个标签。优先级的标签决定 CI 门禁跑什么，smoke 决定提测前跑什么。

[📺 过渡 Slide: "概念说完了，跑起来看看"]

好，What 部分到此结束。到现在为止我们已经覆盖了 Ginkgo 80% 的日常用法。接下来进入第三部分——动手跑案例。

---

## 第三部分：How — 动手运行配套案例（15 分钟）🔥

[📺 Slide: 五個案例一覽表]

> 演讲注意：这个环节是实操，建议切到终端现场演示。提前开好终端，tab 准备好。

上面概念讲完了，现在直接跑起来感受一下。

打开终端，一条命令跑一个案例。这里我准备了 5 个案例，建议从 test1 开始按顺序跑：

[打开终端，依次演示]

**test1 — 四类块骨架**（3 分钟）
```bash
ginkgo -v ./test1/
```
> [演示时可以指向屏幕] 看，Describe 套 Context，Context 套 It。BeforeEach 在 It 前面自动执行。输出里的缩进层次就是代码里的嵌套层次。

**test2 — DescribeTable + 失败输出**（4 分钟）
```bash
ginkgo -v ./test2/
```
> [重点演示] 这里我故意写了一个错误的 Entry，看 Gomega 的失败输出——"Expected X to equal Y"，一目了然。这就是会说话的错误信息。

**test3 — 嵌套 Context**（3 分钟）
```bash
ginkgo -v ./test3/
```
> 演示内层 BeforeEach 只在对应 Context 下执行，外层 BeforeEach 不受影响。

**test4 — 异步等待**（2 分钟）
```bash
ginkgo -v ./test4/
```
> Eventually 的用法：异步场景下轮询等待，超时自动失败。

**test5 — 资源清理**（3 分钟）
```bash
ginkgo -v ./test5/
```
> AfterEach 自动清理临时文件，用例跑完不留痕迹。

[📺 Slide: 过渡页 — "跑完了，回到你的项目"]

**关键收获**：跑完这 5 个案例，你已经掌握了 Ginkgo 80% 的日常用法。剩下的就是根据业务场景灵活组合。

---

## 第四部分：Production — 落地方案（12 分钟）

好，demo 跑完了。回到你的项目，你可能会想：这东西在真实项目里怎么落地？数据库怎么办？CI 怎么配？

下面我直接回答后端同学最常问的几个问题，然后给出一套可复制的架构。

### 后端同学最常问的 4 个问题（4 分钟）

[📺 Slide: FAQ]

**Q1：数据库状态怎么管理？每次跑完数据不脏吗？**

A：我们是 **seed + cleanup** 方案。每个测试套件在 `seed.sql` 中定义共用的测试数据，写一次即可复用；单个用例的特定数据在 `BeforeEach` 中按需插入。跑完 `cleanup` 自动清理所有数据，互不污染。

[📺 Slide: 这套方案的目录结构]

实际项目里就是每个模块一个 seed.sql + 一个 cleanup.sql，放在 specs 目录下，和测试代码在一起。全局共享数据放在 data/global/ 下，一次加载。

**Q2：Ginkgo 比 go test 慢多少？**

Suite 启动多 ~40ms 开销，对集成测试来说可以忽略。而且 Ginkgo 内置 `ginkgo -p` 进程级并行，多包场景反而比串行 go test 快。

**Q3：我们是 gRPC 不是 HTTP，能用吗？**

更推荐用 HTTP 测。gRPC 每次接口变更都要更新 proto 依赖，成本高。通常 gRPC 服务会同时暴露 HTTP 网关，测试走 HTTP 即可覆盖业务逻辑。

**Q4：Ginkgo 和现有 go test 能共存吗？**

能。同一个包里混用，`go test ./...` 一条命令全跑。已有的 go test 不需要改，Ginkgo 只用在 API 集成测试等更适合的场景。纯函数单测继续用标准 go test，各取所长。

> **一句话**：Ginkgo 不要求你推翻现有测试体系。它是在 go test 之上的一层 DSL，用在它擅长的地方就行。

### 4.1 推荐分层架构（2 分钟）

[📺 Slide: 分层架构图 — test-architecture.jpg]

这是我们推荐的分层架构，三层的职责非常清晰：

```
test/
├── pkg/          # 框架层 — 放一次，到处用
│   ├── client/   #   HTTP 客户端封装
│   ├── fixture/  #   测试夹具/用户管理
│   └── matcher/  #   自定义匹配器
├── specs/        # 用例层 — 按模块分目录
│   └── suggestion/
└── data/         # 数据层 — SQL seed/cleanup
```

这个结构的好处是：**框架代码和测试代码分离**。pkg 下的东西一次封装，所有 specs 复用。新增模块只需要在 specs 下建个目录、写 seed.sql、写测试用例就行。

### 4.2 自定义匹配器（1.5 分钟）

[📺 Slide: 自定义匹配器代码]

测试写多了你会发现，有些断言反复出现——验证 code、验证 msg、验证某个字段。每次都拆响应太烦了。这时候可以封装自定义匹配器：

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

匹配器都基于 `client.Response` 做断言，底层 HTTP 细节被屏蔽了。你只需要关心业务字段，不用管状态码、header、JSON 解析。

### 4.3 CI 集成（1 分钟）

[📺 Slide: Makefile 片段]

CI 集成很简单。你只需要一个 Makefile：

```makefile
test-p0:
    ginkgo --label-filter="p0" --fail-fast ./specs/...

test-report:
    ginkgo -r --junit-report=report.xml ./specs/...
```

门禁用 `--label-filter="p0"`，全回归用 `ginkgo -r`，生成 JUnit 报告对接 CI 平台。

### 4.4 AI Prompt 模板（1.5 分钟）

最后，让 AI 帮你写测试，关键是给对 Prompt。这里准备了三套模板，已经收录在 `ai/prompts/` 目录下，会后直接复制使用：

- **模板 1：新功能生成测试用例** — 给 proto 接口定义，AI 生成 DescribeTable + Entry
- **模板 2：补充遗漏的测试用例** — 给 handler 代码，AI 分析未覆盖分支
- **模板 3：为改动生成回归测试** — 给 git diff，AI 找出受影响端点并生成回归用例

[互动] 会后大家可以找我拷这个目录，或者直接去 repo 里看。

### 4.5 终极愿景（1 分钟）

[📺 Slide: 终极愿景图 — ultimate-vision.jpg]

最后说说我们的愿景。四个目标，逐个落地：

1. **后端 + 测试共用一套契约**：proto 定义既是 API 文档也是测试输入
2. **测试场景即时更新**：场景清单是活的 Markdown 文件，PM 随时增删改
3. **自动化回炉测试用例**：proto 变更 → CI 自动触发 → AI 重新生成 Entry → 自动提交 PR
4. **解放双手**：精力放在定义场景上，枯燥的执行交给机器

> **自动化测试的最高形态不是"写代码测代码"，而是"人定场景，AI 写用例，机器跑全量"。写一次，跑无数次，每次更新都是自动的。**

---

## 第五部分：进阶 — 用 Claude Code 加速（快速带过，3 分钟）

> 如果时间紧张，这部分可以简略带过，或者放到 Q&A 环节。

如果你的团队在用 Claude Code，还有几个进阶技巧能进一步消除"写测试"这个动作本身。

**一键生成测试**：把 Prompt 模板注册为自定义 Skill，敲一行命令就能生成测试，不用粘贴 Prompt 不用切换窗口。

**并行回归验证**：改动涉及多个模块时，AI 自动拆解任务，为每个端点派一个 agent 并行生成回归测试。改了一个核心函数，10 分钟后收到 5 个端点的回归测试报告。

**日常提交流程闭环**：
```
改 handler → /gen-test 生成测试 → ginkgo 验证 → /commit 提交
```

> **核心理念**：写测试不应该是一个需要单独安排的任务。它应该是"改完代码 → 敲一条命令 → 测试就生成了"的自然环节。

---

## Q&A（10 分钟）

[📺 Slide: Q&A]

感谢大家，现在是 Q&A 时间。

> 预设问题（如现场无人提问可自问自答）：
> 1. "从零开始建测试难吗？" → 不难，今天就能搭好第一个 suite，下周就能覆盖一个模块
> 2. "CI 要改吗？" → 不改，`go test ./...` 照样跑
> 3. "团队没人写过 Ginkgo，怎么推广？" → 先写一个模块，跑通 CI 门禁，用数据说话

---

## 结束语（1 分钟）

最后送大家一句话：

**测试不是成本，是对信心的投资。Ginkgo 让写测试像填空一样简单，AI 让填空变成自动的。** 会后欢迎大家来拷资料、跑案例。谢谢大家！

---

## 附录：会后可拿走的资料

| 资料 | 位置 |
|------|------|
| 快速入门指南 | `QUICK_START.md` |
| Gomega 匹配器速查表 | README.md §2.3 |
| AI Prompt 模板 | `ai/prompts/` |
| 配套案例源码 | `test1/` ~ `test5/` |
| 本文演讲稿 | `SPEECH_SCRIPT.md` |
