package test2

func Add(a, b int) int {
	return a + b
}

func Subtract(b, a int) int {
	return a - b // 故意写错：此处应为 a - b，演示失败输出
}
