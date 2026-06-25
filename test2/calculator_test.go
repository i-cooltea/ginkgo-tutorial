package test2_test

import (
	"ginkgo-tutorial/test2"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Calculator", Label("core"), func() {

	// Context 嵌套：表达"在什么条件下测什么"
	Context("Add", func() {

		// DescribeTable 数据驱动：填表格替代写流程
		DescribeTable("计算两数之和",
			func(a, b, expected int) {
				Expect(test2.Add(a, b)).To(Equal(expected))
			},
			Entry("正数相加", 2, 3, 5),
			Entry("含负数", -1, 1, 0),
			Entry("零加零", 0, 0, 0),
		)
	})

	Context("Subtract", func() {

		DescribeTable("计算两数之差",
			func(a, b, expected int) {
				Expect(test2.Subtract(a, b)).To(Equal(expected))
			},
			Entry("正数减正数", 5, 3, 2),
			Entry("减负数等于加正数", 5, -3, 8),
		)
	})
})
