package test4_test

import (
	"time"

	"ginkgo-tutorial/test4"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("购物车模块 (Cart)", Label("async"), func() {
	// 1. 定义作用域变量
	var cart *test4.Cart

	// 2. 在每个 It 执行前初始化，保证测试隔离，不受相互干扰
	BeforeEach(func() {
		cart = &test4.Cart{}
	})

	Context("当购物车异步结算", func() {
		// 这个 BeforeEach 只在当前 Context 块内生效
		BeforeEach(func() {
			cart.AddItem(test4.Item{Name: "Go语言圣经", Price: 50.0})
			cart.AddItem(test4.Item{Name: "鼠标", Price: 30.0})
		})

		It("应该在有限时间内完成异步结算", func() {
			orderStatus := "pending"
			test4.AsyncCheckout(cart, &orderStatus)

			// Ginkgo v2 用 WithTimeout 替代旧版 Within
			Eventually(func() string {
				return orderStatus
			}).WithTimeout(2 * time.Second).Should(Equal("success"))
		})
	})
})
