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

func TestValidateAgentBackendRejectsAnalysis(t *testing.T) {
	_, err := parseReviewFlags([]string{"--agent", "custom", "--agent-command", "agy", "--analysis"})
	if err == nil || !strings.Contains(err.Error(), "--analysis") {
		t.Fatalf("got %v", err)
	}
}

func TestReviewWithACPAgentBackend(t *testing.T) {
	repo, _ := initRepoWithCommit(t, "base")
	if err := os.WriteFile(filepath.Join(repo, "hello.go"), []byte("package hello\nfunc Hello() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd, _ := acpclient.FakeCommand()
	t.Setenv(acpclient.FakeAgentEnv, "1")
	t.Setenv("OCR_ACP_FAKE_FINDING", `{"comments":[{"path":"hello.go","content":"agent backend finding","start_line":2,"end_line":2,"severity":"medium","category":"bug"}]}`)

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
	if !strings.Contains(stdout, "agent backend finding") {
		t.Fatalf("missing finding in output:\n%s\nstderr:\n%s", stdout, stderr)
	}
}
