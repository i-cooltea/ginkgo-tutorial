# Prompt：新功能生成测试用例

## 适用场景

新接口开发完成后，基于 proto 或 handler 代码生成 DescribeTable 测试套件。

## 模板

> 复制以下内容，将 `<...>` 替换为实际代码。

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

## 示例输出

```go
DescribeTable("创建渠道",
    func(req CreateChannelReq, expectedCode int) {
        resp := apiClient.CreateChannel(req)
        Expect(resp.Code).To(Equal(expectedCode))
    },
    Entry("创建内部渠道-成功", CreateChannelReq{Name: "内部渠道", ...}, 0),
    Entry("名称为空-返回参数错误", CreateChannelReq{Name: "", ...}, 26),
)
```
