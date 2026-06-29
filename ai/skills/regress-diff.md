---
name: regress-diff
description: 基于 git diff 自动派发 sub-agent，为每个受影响 API 端点并行生成 Ginkgo 回归测试
---
当用户描述「为这次改动生成回归测试」或直接调用 `/regress-diff` 时触发本 Skill。

## 输入

无需显式参数。Skill 默认读取以下信号：

1. 当前工作区的 `git diff`（`HEAD` vs 工作区 / 暂存区，或用户额外指定的 base commit）
2. 项目根目录的 `test/` 文件夹结构（与 `gen-test` skill 共享同一套约定）

用户可在调用时追加参数覆盖默认行为：

```
/regress-diff                      # 默认对未提交的改动跑
/regress-diff base=origin/master   # 对比指定 base 分支
/regress-diff scope=internal/logic # 只看指定子目录的 diff
```

## 工作流程

1. **拉 diff**：执行 `git diff <base> -- <scope>`，按文件名过滤出 handler / logic / proto。
2. **定位受影响端点**：
   - 解析改动文件，提取 HTTP 路由（注解 / 路由表）或 RPC 方法名
   - 对每个端点找到对应的 `test/specs/<module>/<action>_test.go`（若不存在则记为「新增」）
3. **派发 sub-agent**：每个受影响端点开一个 sub-agent，并行执行：
   - 输入：该端点的 logic 文件 + 已有 `_test.go`（若存在）+ git diff 片段
   - 任务：按 §5.1 模板 3 的回归测试要求，生成 `Context("regression: <commit-short>")` 块并写入 `Label("regression", "<module>")`
   - 落点：追加到现有 `<action>_test.go` 末尾；不存在则新建文件，复用同目录 suite
4. **汇总报告**：主 agent 等所有 sub-agent 完成后输出：
   - 已生成回归用例的端点清单
   - 未覆盖端点（diff 命中但无 logic / 无法识别路由）及原因
   - 编译自检结果（`go vet ./test/specs/... && ginkgo build ./test/specs/...`）

## 用例生成要求

1. 每个端点 ≥ 1 个正向回归 + ≥ 1 个异常回归
2. 异常分支聚焦在本次 diff 实际改动的代码路径上（不要凭空补无关边界）
3. 所有 Entry 用中文场景名，并在注释中标注对应的 git commit 短 hash
4. HTTP 调用走 `test/pkg/client`，断言走 `test/pkg/matcher`
5. 统一打 `Label("regression")` + 模块标签，方便 CI 单独跑：
   `ginkgo --label-filter="regression" ./test/specs/...`

## 约束

- 不修改非测试代码；只在 `test/specs/` 下追加或新建文件
- sub-agent 之间互不可见，避免对同一文件的并发写——主 agent 按端点分配文件，确保每个 sub-agent 独占一个 `_test.go`
- 编译失败时不要回滚，把失败信息汇总返回，让用户手工裁决
