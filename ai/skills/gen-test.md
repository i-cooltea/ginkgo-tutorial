---
name: gen-test
description: 基于「测试用例清单 + logic 接口实现」一键生成 Ginkgo DescribeTable 测试代码
---
当用户描述「帮我生成上述接口的测试用例」时触发本 Skill。

## 输入

用户会提供两份资料，按出现顺序识别：

1. **测试用例清单**：可能是
   - 远程 URL（飞书 / Confluence / Notion / GitLab Raw / 任意 http(s) 链接）
   - 本地文件路径（`.md` / `.csv` / `.xlsx` / `.txt` 等）
   - 直接粘贴的文本片段
   需要从中解析出：场景名、入参、预期 HTTP 状态码、预期业务 code/msg、断言要点。

2. **接口 logic 文件**：本地 Go 文件路径，通常形如
   `internal/logic/<module>/<action>_logic.go` 或 `service/<module>/<handler>.go`。
   从中解析出：请求结构体字段与 tag、必填项、路由路径、返回结构体、错误码常量。

任一项缺失时主动追问，不要凭空捏造接口签名。

## 输出位置（自动识别）

参考当前项目根目录的 `test/` 文件夹结构：

```
test/
├── pkg/
│   ├── client/        # API 客户端封装（POST/GET/PUT/DELETE）
│   ├── fixture/       # 测试夹具工厂方法
│   └── matcher/       # 业务自定义匹配器（BeSuccess / HaveCode / HaveMsg）
├── specs/
│   └── <module>/
│       ├── <module>_suite_test.go   # Ginkgo Suite 入口（seed + cleanup）
│       └── <action>_test.go         # 单接口测试
└── data/
    └── <module>.sql                 # 共享种子数据
```

落点规则：
- 模块名取自 logic 文件路径中的 `<module>` 段
- 新测试写入 `test/specs/<module>/<action>_test.go`，文件已存在则在末尾追加 Describe 块
- 若 `test/specs/<module>/` 目录不存在，先创建并补一个最小 `<module>_suite_test.go`（参考已有 suite）
- HTTP 调用统一走 `test/pkg/client`，断言优先用 `test/pkg/matcher` 里的业务匹配器
- 需要共享数据时写入 `test/data/<module>.sql`；单条用例的特定数据放 `BeforeEach`

## 工作流程

1. 拉取用户给出的测试用例清单
   - URL → `curl`/WebFetch 抓取；本地路径 → 直接读取
   - 解析为「场景 → 入参 → 期望」三列结构
2. 读取 logic 文件，提取请求/响应结构体与错误码
3. 校对清单字段与 logic 字段一致；不一致时列出差异让用户确认
4. 生成 `<action>_test.go`：
   - 顶部包名与 import 对齐同目录其它测试
   - 用 `Describe("<METHOD> <路径>", Label("<module>", "<action>"))`
   - 正常场景与异常场景各起一个 `Context` + `DescribeTable`
   - 每个 `Entry` 名称用中文场景描述
5. 运行 `go vet ./test/specs/<module>/...` 与 `ginkgo build ./test/specs/<module>` 自检编译
6. 输出文件路径列表 + 一行运行命令

## 用例覆盖要求

1. 正向用例 ≥ 3 个，异常用例 ≥ 1 个
2. 边界条件覆盖（空值、最大值、重复值、越权）
3. Entry 名称用中文描述场景
4. 严格参考 `test/specs/` 下已有 DescribeTable 的代码风格
