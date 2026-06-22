# 《用 Ginkgo+Gomega 实现 AI 驱动的自动化测试》分享大纲

**时长**：60 分钟 | **目标**：听完就能上手，周一就能写第一条用例

---

## 第一部分：Why — 为什么选 Ginkgo+Gomega？（8 分钟）

### 1.1 为什么现在要做自动化测试？

**现状**：我们的 API 测试靠 Postman 手工点 + 改完代码"感觉没问题就上线"。

```
现在的问题                          →  自动化后
════════════════════════════════      ═══════════════════════
发版前手工回归 2 小时                   每次 push 自动跑，10 分钟出结果
"这个接口改了，会影响哪里？"——不知道      git diff → AI 定位影响面 → 跑相关用例
新人接手模块不敢改代码                   有测试兜底，改坏了当场红
bug 修完过两个月又出现                   回归用例常驻，不会忘
```

> 自动化测试不是"多写代码"，是**把知识固化成可执行的检查项**。你写在 Wiki 上的注意事项会过时，但测试用例天天跑，不会过时。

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
   CI 够快，才有人愿意跑。
```

### 1.3 为什么结合 AI？

**手工写测试的瓶颈不在"写"，在"想"。**

```
人脑擅长：定义场景（"如果用户名是空的会怎样？"）
人脑不擅长：枚举所有边界（"type 字段有 5 种取值，isFallback 有 3 种，组合起来 15 种情况..."）

AI 擅长：给定接口定义 → 穷举边界组合 → 生成 15 条 Entry
AI 不擅长：理解业务语义（"渠道"在系统里是什么意思）

所以分工是：人定场景 + AI 填用例 + 编译期兜底（struct 类型安全）
```

**Ginkgo 的 DescribeTable 恰好是这个分工的最佳载体**：

```
人告诉 AI：            这是个建议渠道创建接口
AI 生成：              Entry("名称为空-返回参数错误", ...)
                      Entry("类型非法-返回参数错误", ...)
                      Entry("兜底渠道 type=0-创建成功", ...)
                      Entry("同名渠道 type 下用户重复-返回冲突", ...)
编译器兜底：            字段名写错了？编译不过，当场发现。
```

### 核心论点

> **自动化测试的价值 = 写一次 + 跑 N 次。AI 让"写一次"的成本降到接近零，Ginkgo 让"跑 N 次"的速度快到有人愿意跑。**

---

## 第二部分：What — Ginkgo+Gomega 核心三件套（15 分钟）

### 2.1 结构：Describe / Context / It — BDD 三板斧

> 把 `feature-point-list.md` 的测试点直接映射为代码结构

```
测试点清单（Markdown）              Ginkgo 代码
══════════════════════════          ════════════════
## 一、渠道管理
  1.1 创建渠道                      Describe("渠道管理", func() {
    1.1.1 创建内部渠道 ✅            Context("创建渠道", func() {
    1.1.2 创建供应商渠道 ✅              It("创建内部渠道-成功", func() { })
    1.1.3 名称为空-报错 ✅               It("创建供应商渠道-成功", func() { })
                                        It("名称为空-返回参数错误", func() { })
                                    })
                                  })
```

**关键规则**（一分钟记住）：

| 关键字 | 用途 | 类比 |
|--------|------|------|
| `Describe` | 大功能模块 | 测试点清单里的 "## 一、xxx" |
| `Context` / `When` | 子功能/前置条件 | 测试点清单里的 "1.1 xxx" |
| `It` | 一条测试用例 | 测试点清单里的一行 `✅` |
| `Label` | 标签（可运行子集） | 优先级/模块分类 |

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

### 2.4 生命周期：BeforeEach / AfterEach / Label

> 用 `BeforeEach` 做细粒度数据隔离，每个测试独立管理数据

```go
// ✗ 标准 TestMain：全局 prepare/clean，所有测试共享数据
func TestMain(m *testing.M) {
    db.Exec(sqlPrepare)  // 100 行 SQL 全跑
    code := m.Run()
    db.Exec(sqlClean)    // 100 行 SQL 全删
    os.Exit(code)
}
// 问题：测试 A 改了数据，测试 B 受影响 → 随机失败，难排查

// ✓ Ginkgo BeforeEach/AfterEach：按需准备，自动清理
var _ = Describe("渠道管理", Label("suggestion", "p0"), func() {

    BeforeEach(func() {
        // 每个测试前：只准备本测试需要的数据
        db.Exec(`INSERT INTO channel (id, name, type) VALUES (90001, '测试渠道', 1)`)
    })

    AfterEach(func() {
        // 每个测试后：自动清理，不留痕迹
        db.Exec(`DELETE FROM channel WHERE id = 90001`)
    })

    It("获取已存在的渠道详情", func() { ... })
    It("获取不存在的渠道-返回30", func() { ... })
})
```

**Label 标签过滤** — 按场景运行：

```bash
# 只跑 P0 用例
ginkgo --label-filter="p0" ./specs/...

# 只跑数据权限相关
ginkgo --label-filter="data-permission" ./specs/...

# 跑 P0 且 suggestion 模块，排除 flaky
ginkgo --label-filter="p0 && suggestion && !flaky" ./specs/...

# CI 中使用 go test（兼容）
go test ./specs/... -ginkgo.label-filter="p0"
```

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

```
标准 go test + jsonpath 失败时：
  --- FAIL: TestCreateChannel/创建渠道-名称为空 (0.02s)
      JSON path "$.code" expected to be 0, but got 26
  ← 只能看到哪个 test 函数失败，子测试名不显眼

Ginkgo 失败时：
  [FAIL] 渠道管理 创建渠道 名称为空-返回参数错误 [It]  ← 精确到场景
  Expected <26> to equal <0>                            ← 一眼看到值
  /path/to/channel_test.go:45
  ← 所见即所得，不需要查代码
```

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

```
阶段 1（本周）                 阶段 2（下周）                    阶段 3（一个月内）
═════════════════              ═════════════════                ═══════════════════════
先在一个模块建 Ginkgo suite    挑一个改动频繁的模块全量覆盖      其他模块逐步跟进
选 suggestion（接口最多）      每天 CI 跑，验证稳定性            不强制，靠"写一次跑 N 次"
给团队一个可复制的样板         收集反馈，补充匹配器/夹具层      的价值感自然扩散
```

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

## 第五部分：Q&A + 现场动手（10 分钟）

### 动手环节：搭一个 Ginkgo Suite

```bash
# 安装 Ginkgo CLI
go install github.com/onsi/ginkgo/v2/ginkgo@latest

# 初始化一个测试套件
mkdir -p specs/demo
cd specs/demo
ginkgo bootstrap   # 生成 demo_suite_test.go
ginkgo generate demo    # 生成 demo_test.go

# 写第一条测试
# 编辑 demo_test.go → 粘贴一个 DescribeTable

# 运行
ginkgo -v ./specs/demo/
```

### 常见问题预答

| 问题 | 回答 |
|------|------|
| **现在还没有自动化测试，从零开始难吗？** | 不难。今天就能搭好第一个 suite，下周就能覆盖一个模块 |
| **Ginkgo 学习曲线陡吗？** | 三个概念就够了：`DescribeTable` + `Entry` + `Expect`，15 分钟上手 |
| **和标准 go test 冲突吗？** | 零冲突。Ginkgo 就是 `go test` 的 wrapper，同一包里可以混用 |
| **CI 要改吗？** | 不改。`go test ./...` 照样跑，CI 脚本一行不动 |
| **运行速度怎样？** | Ginkgo 内置并行执行（`ginkgo -p`），比串行 go test 快 N 倍 |
| **公司内网的包能下到吗？** | ginkgo / gomega 是 GitHub 开源，不需要内网 |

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

```
 8 min  ████░░░░░░░░░░░░░░░  Why — 痛点共鸣
15 min  ███████░░░░░░░░░░░░  What — 核心概念
15 min  ███████░░░░░░░░░░░░  How — 现场改造（最干货）
12 min  ██████░░░░░░░░░░░░  Production — 落地 + Prompt
10 min  █████░░░░░░░░░░░░░  Q&A + 动手
─────────────────────────
60 min  总时长
```
