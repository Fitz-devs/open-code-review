// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package agentllm

import (
	"os"
	"testing"

	"github.com/alibaba/open-code-review/internal/acpclient"
)

func TestMain(m *testing.M) {
	acpclient.MaybeServeFake()
	os.Exit(m.Run())
}
