# Prompt：为改动生成回归测试

## 适用场景

代码变更后，基于 git diff 找出受影响的 API 端点，为每个端点生成回归测试。

## 模板

> 复制以下内容，将 `<...>` 替换为实际 diff。

```
基于以下 git diff，找出受影响的 API 端点。
为每个受影响的功能点，生成一个 Ginkgo Context("xxx") 回归测试块，
用 Label("regression") 标记。

Diff：
<粘贴 git diff 输出>
```
