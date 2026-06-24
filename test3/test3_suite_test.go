package test3_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestCartAsync(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Cart Async Suite")
}
