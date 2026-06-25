package test5_test

import (
	"os"

	"ginkgo-tutorial/test5"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("临时文件管理", Label("cleanup"), func() {

	// ① 变量声明在整个 Describe 的作用域
	var filePath string

	// ② BeforeEach：每个 It 前创建临时文件
	BeforeEach(func() {
		var err error
		filePath, err = test5.SaveTempFile("Hello Ginkgo!")
		Expect(err).NotTo(HaveOccurred())
	})

	// ③ AfterEach：每个 It 后删除临时文件
	AfterEach(func() {
		os.Remove(filePath) // 清理资源，失败也不阻塞后续用例
	})

	It("写入的内容可以正确读取", func() {
		content, err := test5.ReadTempFile(filePath)
		Expect(err).NotTo(HaveOccurred())
		Expect(content).To(Equal("Hello Ginkgo!"))
	})

	It("临时文件存在且不为空", func() {
		stat, err := os.Stat(filePath)
		Expect(err).NotTo(HaveOccurred())
		Expect(stat.Size()).To(BeNumerically(">", 0))
	})
})
