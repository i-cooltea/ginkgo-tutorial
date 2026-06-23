package test4

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("优惠券折扣系统", func() {

	// DescribeTable 接收两个核心部分：
	// 1. 一个定义了测试逻辑的匿名函数
	// 2. 若干个 Entry（测试数据集）
	DescribeTable("优惠券折扣计算验证",

		// 【测试函数】定义了每一条测试数据的接收变量和断言逻辑
		func(originalPrice float64, couponType string, expectedPrice float64) {
			// 调用业务逻辑
			actualPrice := CalculateDiscount(originalPrice, couponType)

			// Gomega 浮点数断言
			Expect(actualPrice).To(BeNumerically("==", expectedPrice))
		},

		// 【测试数据集】每一行 Entry 的参数会按顺序传给上面的测试函数
		// 对应关系：Entry("用例名称", originalPrice, couponType, expectedPrice)
		Entry("满足满减条件：满 100 减 10", 100.0, "MONEY_OFF", 90.0),
		Entry("不满足满减条件：未满 100 不减", 50.0, "MONEY_OFF", 50.0),
		Entry("打折优惠：100 元打 9 折", 100.0, "DISCOUNT_9折", 90.0),
		Entry("打折优惠：50 元打 9 折", 50.0, "DISCOUNT_9折", 45.0),
		Entry("无优惠券：保持原价", 100.0, "NONE", 100.0),
	)

})
