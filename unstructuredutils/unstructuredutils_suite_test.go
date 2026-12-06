// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: Apache-2.0

package unstructuredutils_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestUnstructuredutils(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Unstructuredutils Suite")
}
