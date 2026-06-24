# Skill：/gen-test — 一键生成测试用例

## 用途

读取当前项目的接口定义（proto / handler），自动生成 Ginkgo DescribeTable 测试套件。

## 注册方式

在 `.claude/skills/gen-test.md` 中写入以下内容：

```yaml
---
name: gen-test
description: 基于接口定义一键生成 Ginkgo DescribeTable 测试用例
---
读取项目中的 proto 文件或 handler 代码，分析接口定义，
用 Ginkgo DescribeTable + Entry 生成测试套件。

要求：
1. 正向用例 ≥ 3 个，异常用例 ≥ 1 个
2. 边界条件覆盖（空值、最大值、重复值）
3. 每个 Entry 的名称用中文描述场景
4. 参考已有 DescribeTable 的代码风格
```

注册后可在终端直接调用：

```bash
/gen-test 为用户注册接口生成测试，覆盖正常注册、邮箱格式错误、用户名重复
```

## 工作流程

```
输入：功能描述 + 接口定义
  ↓
AI 读取 handler/proto，分析参数和返回
  ↓
生成 DescribeTable + Entry（参考项目中已有风格）
  ↓
编译验证，确保 Entry 字段正确
  ↓
输出：可直接运行的 _test.go 文件
```
