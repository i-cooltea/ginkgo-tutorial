package test4

import (
	"os"
)

// SaveTempFile 写入内容到临时文件，返回文件路径
func SaveTempFile(content string) (string, error) {
	f, err := os.CreateTemp("", "ginkgo-demo-*")
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = f.WriteString(content)
	return f.Name(), err
}

// ReadTempFile 读取临时文件内容
func ReadTempFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	return string(data), err
}

// CleanupTempFile 删除临时文件
func CleanupTempFile(path string) error {
	return os.Remove(path)
}
