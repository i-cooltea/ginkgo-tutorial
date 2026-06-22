package test1_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestGinkgoTutorial(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "GinkgoTutorial Suite")
}
