// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package acpclient

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestStartPromptAndClose(t *testing.T) {
	dir := t.TempDir()
	cmd, args := FakeCommand()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := Start(ctx, Options{
		Command: cmd,
		Args:    args,
		Dir:     dir,
		Env:     []string{FakeAgentEnv + "=1", "OCR_ACP_FAKE_FINDING=hello from fake"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	got, err := client.Prompt(ctx, "review this")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "hello from fake") {
		t.Fatalf("prompt text = %q", got)
	}
}

func TestStartRejectsEmptyCommand(t *testing.T) {
	_, err := Start(context.Background(), Options{Dir: t.TempDir()})
	if err == nil {
		t.Fatal("expected empty command error")
	}
}

func TestPermissionAllowPrefersAllowKind(t *testing.T) {
	got := permissionAllow([]byte(`{"options":[{"optionId":"no","kind":"reject_once"},{"optionId":"yes","kind":"allow_once"}]}`))
	outcome, _ := got["outcome"].(map[string]string)
	if outcome["optionId"] != "yes" {
		t.Fatalf("got %#v", got)
	}
}
