package test2_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestTest2(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Test2 Suite")
}
