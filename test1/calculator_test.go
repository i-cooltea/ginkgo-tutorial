package test1

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Calculator", func() {
	It("应该能正确计算两个正数相加", func() {
		result := Add(2, 3)
		// Gomega 断言语法
		Expect(result).To(Equal(5))
	})
})
