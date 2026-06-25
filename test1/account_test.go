package test1_test

import (
	test1 "ginkgo-tutorial/test1"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Bank Account", func() {

	// ① 变量声明在 Describe 内，每条 It 互不干扰
	var account *test1.Account

	// ② 钩子块 BeforeEach：每个 It 前自动执行
	BeforeEach(func() {
		// 初始账户 100
		account = test1.NewAccount()
	})

	// ③ Context（when）嵌套表达业务条件
	Context("存款", func() {
		It("存款后余额增加", func() {
			account.Deposit(50)
			Expect(account.Balance).To(Equal(150.0))
		})
	})

	Context("取款", func() {
		It("取款成功余额减少", func() {
			err := account.Withdraw(30)
			Expect(err).NotTo(HaveOccurred())
			Expect(account.Balance).To(Equal(70.0))
		})

		It("余额不足时取款失败，余额不变", func() {
			err := account.Withdraw(200)
			Expect(err).To(HaveOccurred())
			Expect(account.Balance).To(Equal(100.0))
		})
	})
})
