## 🛠️ 第一步：环境搭建与 “Hello World” （基础篇）

首先，我们初始化一个 Go 模块并安装最新版的 Ginkgo 和 Gomega。

### 1. 环境初始化与脚手架搭建

杜绝异构环境，全栈纯 Go 环境驱动。

```Bash
mkdir ginkgo-tutorial
cd ginkgo-tutorial
go mod init ginkgo-tutorial

# 安装 Ginkgo CLI 和核心库
go get -u github.com/onsi/ginkgo/v2
go get -u github.com/onsi/gomega

# 安装 ginkgo 命令行工具
go install github.com/onsi/ginkgo/v2/ginkgo@latest
```

你好！欢迎来到 Go 语言自动化测试的世界。作为你的教学技术专家，我将采用“由浅入深、项目驱动”的教学方式，带你从零开始搭建一个基于 **Ginkgo + Gomega** 的测试框架。

我们今天不聊枯燥的概念，而是直接动手实现一个“在线购物车 (Shopping Cart)”系统的测试。

### 2. 初始化测试套件 (Suite)

在根目录下运行以下命令，这会生成一个名为 `ginkgo_tutorial_suite_test.go` 的文件。它是整个测试的**入口点**。

```Bash
ginkgo bootstrap
```


### 3. 创建你的第一个测试文件

我们创建一个简单的业务代码 `calculator.go`：

```Go
package main

func Add(a, b int) int {
    return a + b
}
```


然后通过命令生成对应的测试文件结构：

```Bash
ginkgo generate calculator
```


这会生成 `calculator_test.go`。我们来编写第一个简单的 BDD 测试：

```Go
package main_test

import (
    . "github.com/onsi/ginkgo/v2"
    . "github.com/onsi/gomega"
    . "ginkgo-tutorial" // 引入你的包
)

var _ = Describe("Calculator", func() {
    It("应该能正确计算两个正数相加", func() {
        result := Add(2, 3)
        // Gomega 断言语法
        Expect(result).To(Equal(5)) 
    })
})
```

**运行测试：** 在终端输入 `ginkgo`，你将看到漂亮的绿色通行标志！

![image.png](http://res.i-cooltea.top/image/20260622182033.png)

