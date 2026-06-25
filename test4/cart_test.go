package test4

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("购物车模块 (Cart)", func() {
	// 1. 定义作用域变量
	var cart *Cart

	// 2. 在每个 It 执行前初始化，保证测试隔离，不受相互干扰
	BeforeEach(func() {
		cart = &Cart{}
	})

	Context("当购物车异步结算", func() {
		// 这个 BeforeEach 只在当前 Context 块内生效
		BeforeEach(func() {
			cart.AddItem(Item{Name: "Go语言圣经", Price: 50.0})
			cart.AddItem(Item{Name: "鼠标", Price: 30.0})
		})

		It("应该在有限时间内完成异步结算", func() {
			orderStatus := "pending"
			AsyncCheckout(cart, &orderStatus)

			// 持续轮询，直到 orderStatus 变成 "success"，超时时间 1 秒
			Eventually(func() string {
				return orderStatus
			}).Within(2 * time.Second).Should(Equal("success"))
		})
	})
})
