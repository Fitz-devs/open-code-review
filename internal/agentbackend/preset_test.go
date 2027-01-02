// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package agentbackend

import (
	"testing"

	"github.com/alibaba/open-code-review/internal/acpclient"
)

func TestResolveCustomRequiresCommand(t *testing.T) {
	if _, err := Resolve("custom", "", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestResolveUnknownPreset(t *testing.T) {
	if _, err := Resolve("claude", "", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestResolveCustomUsesCommand(t *testing.T) {
	cmd, _ := acpclient.FakeCommand()
	got, err := Resolve("custom", cmd, []string{"acp"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Command != cmd || len(got.Args) != 1 || got.Args[0] != "acp" {
		t.Fatalf("got %#v", got)
	}
}
