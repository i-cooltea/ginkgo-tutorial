# 《用 Ginkgo+Gomega 实现 AI 驱动的自动化测试》分享大纲

**时长**：60 分钟 | **目标**：听完就能上手，周一就能写第一条用例

---

## 第一部分：Why — 为什么换掉 apitest？（8 分钟）

### 要解决的问题（用团队现在的代码举例）

```go
// ❌ 问题 1：map[string]interface{} — 类型不安全，AI 补全不了字段
body: map[string]interface{}{"name": "测试", "isFallback": 2, "type": 1}

// ❌ 问题 2：float64() 转换 — 新人踩坑率 100%
jsonpath.Equal(`$.code`, float64(0))

// ❌ 问题 3：jsonpath 字符串路径 — 重构时改不了，IDE 无法跳转
jsonpath.Equal(`$.data.list[0].user_names`, float64(0))

// ❌ 问题 4：SQL embed + 固定ID — 测试互相污染，数据冲突难排查
var (
    //go:embed 1_prepare_data.sql
    sqlPrepare string
)

// ❌ 问题 5：链式 API 断链 — AI 生成的代码容易编译不过
global.PostApiClient(Api+"/dc/v2/user/suggestion/channel/create", true).
    JSON(tc.body).
    Expect(t)
// 忘记调 .End() → 请求不发出去
```

### 核心论点

> **AI 写测试最怕"隐式约定"——当前框架到处是隐式约定。Ginkgo 让一切显式化。**

| 隐式约定 | 导致的问题 |
|----------|-----------|
| 字段名是 string key | 拼写错误编译期不报，运行期查半天 |
| 数字类型是 float64 | 新人 100% 踩坑，AI 也经常忘 |
| 断言路径是 jsonpath 字符串 | 字段改名后测试照跑不报错（路径仍然存在） |
| 数据 ID 靠人工维护 | 两个测试用了同一个 ID，随机失败 |
| 链式调用必须 `.End()` | 忘了调，请求没发出，测试还绿 |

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

**改造前**（当前代码）：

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
        req := global.PostApiClient(Api+"/xxx", true).JSON(tc.body).Expect(t)
        if tc.httpStatusCode != 0 {
            req = req.Status(tc.httpStatusCode)
        } else {
            req = req.Status(http.StatusOK)
        }
        req.Assert(jsonpath.Equal(`$.code`, float64(tc.expectedCode)))
        req.End()
    })
}
```

**改造后**（Ginkgo）：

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
// ❌ 旧方式：失败信息定位慢
jsonpath.Equal(`$.code`, float64(0))
// → expected value at `$.code` to be 0, but got 26  (不告诉你业务含义)

// ✅ Gomega：失败信息直白
Expect(resp.Code).To(Equal(0))
// → Expected <26> to equal <0>

// ❌ 旧方式：数组断言笨重
jsonpath.GreaterThan(`$.data.list`, 0)  // 只能用在数组字段！

// ✅ Gomega：语义清晰
Expect(resp.Data.Items).NotTo(BeEmpty())
Expect(resp.Data.Items).To(HaveLen(3))
Expect(resp.Data.Total).To(BeNumerically(">", 0))

// ❌ 旧方式：复杂断言写不出来
// ...

// ✅ Gomega：组合匹配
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

> 用 `BeforeEach` 做细粒度数据隔离，告别全局 prepare/clean

```go
// ❌ 旧方式：全局 prepare/clean，所有测试共享数据
func TestMain(m *testing.M) {
    global.ExecRawContent(sqlPrepare)  // 100 行 SQL 全跑
    code := m.Run()
    global.ExecRawContent(sqlClean)    // 100 行 SQL 全删
    os.Exit(code)
}

// ✅ 新方式：按需准备，自动清理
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

## 第三部分：How — 实战改造（15 分钟）

### 现场改造 `TestCreateChannel`

**Step 1**：把 `map[string]interface{}` 改成 struct（3 分钟）

```go
// 改造前
body: map[string]interface{}{"name": "测试", "isFallback": 2, "type": 1}

// 改造后
type CreateChannelReq struct {
    Name       string   `json:"name"`
    IsFallback int32    `json:"isFallback"`
    Type       int32    `json:"type"`
    UserIDs    []uint64 `json:"userIds,omitempty"`
}
// 使用：CreateChannelReq{Name: "测试", IsFallback: 2, Type: 1}
```

**Step 2**：把表驱动改成 `DescribeTable` + `Entry`（5 分钟）

```go
// 改造前：60 行，7 个用例
// 改造后：30 行，7 个 Entry
```

**Step 3**：把 jsonpath 断言改成 Gomega（2 分钟）

```go
// 改造前
jsonpath.Equal(`$.code`, float64(0))
jsonpath.Present(`$.data.id`)

// 改造后
Expect(resp.Code).To(Equal(0))
Expect(resp.Data.ID).NotTo(BeZero())
```

**Step 4**：运行对比，展示失败信息差异（2 分钟）

```go
// 改造前失败信息：
//   JSON path "$.code" expected to be 0, but got 26
//   需要翻日志找是哪个测试用例

// 改造后失败信息：
//   [FAIL] 渠道管理 创建渠道 名称为空-返回参数错误
//   Expected <26> to equal <0>
//   一眼知道哪个功能、哪个场景、哪个值不对
```

**Step 5**：展示 AI（Claude Code）生成新用例（2 分钟）

> 现场演示：给 AI 一个 proto 接口定义 + 一个已有的 DescribeTable 示例，让它自动生成 10 个 Entry

| | 改造前（apitest） | 改造后（Ginkgo） |
|---|---|---|
| 代码行数 | ~60 行 | ~40 行 |
| AI 生成成功率 | ~70% | ~95% |
| 失败定位时间 | 读日志 >30s | 读错误信息 <5s |
| 新增用例 | 需要手写 for 循环逻辑 | 加一行 Entry 即可 |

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

### 4.7 渐进式迁移策略

```
阶段 1（本周）         阶段 2（下周）            阶段 3（后续）
═════════════════      ═════════════════        ═════════════════
新测试直接写 Ginkgo    挑 1 个高频模块全量迁移   按需迁移其余模块
老测试不动              选 suggestion（最多）     不强制，不着急
go test 不变            验证稳定性               老代码稳着跑就行
```

**关键点**：Ginkgo 和 apitest 可以在同一个包里共存，`go test` 命令不变。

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
| **之前写的 apitest 代码要重写吗？** | 不用。两个框架可以共存，新功能用 Ginkgo，老代码继续跑 |
| **Ginkgo 学习曲线陡吗？** | 三个概念就够了：`DescribeTable` + `Entry` + `Expect`，15 分钟上手 |
| **CI 要改吗？** | 不改。Ginkgo 本质是 `go test` 的 wrapper，所有现有 CI 脚本原样工作 |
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
