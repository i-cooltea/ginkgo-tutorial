package test3_test

import (
	"ginkgo-tutorial/test3"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("购物车模块 (Cart)", func() {
	// 1. 定义作用域变量
	var cart *test3.Cart

	// 2. 在每个 It 执行前初始化，保证测试隔离，不受相互干扰
	BeforeEach(func() {
		cart = &test3.Cart{}
	})

	// Context 用于区分不同的“场景/状态”
	Context("当购物车是空的时候", func() {
		It("总金额应该为 0", func() {
			Expect(cart.TotalPrice()).To(BeNumerically("==", 0.0))
		})
	})

	Context("当购物车添加了商品后", func() {
		// 这个 BeforeEach 只在当前 Context 块内生效
		BeforeEach(func() {
			cart.AddItem(test3.Item{Name: "Go语言圣经", Price: 50.0})
			cart.AddItem(test3.Item{Name: "鼠标", Price: 30.0})
		})

		It("应该正确计算商品总价", func() {
			Expect(cart.TotalPrice()).To(BeNumerically("==", 80.0))
		})

		It("商品列表中应当包含鼠标", func() {
			// 体验 Gomega 丰富的匹配器 (Matchers)
			Expect(cart.Items).To(ContainElement(test3.Item{Name: "鼠标", Price: 30.0}))
		})
	})
})
