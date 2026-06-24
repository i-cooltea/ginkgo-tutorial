package test4

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestTempStore(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "TempStore Suite")
}
