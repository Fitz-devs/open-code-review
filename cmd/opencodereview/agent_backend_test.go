// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alibaba/open-code-review/internal/acpclient"
)

func TestValidateAgentBackendRejectsProviderOverride(t *testing.T) {
	_, err := parseReviewFlags([]string{"--agent", "custom", "--agent-command", "agy", "--provider", "openai"})
	if err == nil || !strings.Contains(err.Error(), "--provider") {
		t.Fatalf("got %v", err)
	}
}

func TestReviewWithACPAgentAsLLM(t *testing.T) {
	repo, _ := initRepoWithCommit(t, "base")
	if err := os.WriteFile(filepath.Join(repo, "hello.go"), []byte("package hello\nfunc Hello() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd, _ := acpclient.FakeCommand()
	t.Setenv(acpclient.FakeAgentEnv, "1")

	var stdout string
	var reviewErr error
	stderr := captureStderr(t, func() {
		stdout = captureStdout(t, func() {
			reviewErr = runReview([]string{
				"--repo", repo,
				"--format", "json",
				"--agent", "custom",
				"--agent-command", cmd,
			})
		})
	})
	if reviewErr != nil {
		t.Fatalf("review failed: %v\nstdout=%s\nstderr=%s", reviewErr, stdout, stderr)
	}
	if !strings.Contains(stdout, "agent llm finding") {
		t.Fatalf("missing finding in output:\n%s\nstderr:\n%s", stdout, stderr)
	}
}
