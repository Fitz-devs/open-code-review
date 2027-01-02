// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package acpclient

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	MaybeServeFake()
	os.Exit(m.Run())
}
