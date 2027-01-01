// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package agentbackend

import (
	"context"
	"testing"
	"time"

	"github.com/alibaba/open-code-review/internal/acpclient"
	"github.com/alibaba/open-code-review/internal/model"
)

func TestParseFindingsFiltersUnknownPaths(t *testing.T) {
	got, err := parseFindings("Here is the result:\n```json\n{\"comments\":[{\"path\":\"a.go\",\"content\":\"bug\",\"start_line\":3,\"end_line\":3},{\"path\":\"other.go\",\"content\":\"skip\"}]}\n```", map[string]struct{}{"a.go": {}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Path != "a.go" || got[0].StartLine != 3 {
		t.Fatalf("got %#v", got)
	}
}

func TestParseFindingsRejectsMissingJSON(t *testing.T) {
	if _, err := parseFindings("no findings object", nil); err == nil {
		t.Fatal("expected parse error")
	}
}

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

func TestReviewGroupWithFakeAgent(t *testing.T) {
	cmd, args := acpclient.FakeCommand()
	backend := &Backend{
		Spec: Spec{Preset: PresetCustom, Command: cmd, Args: args},
		Env:  []string{acpclient.FakeAgentEnv + "=1"},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	got, err := backend.ReviewGroup(ctx, Request{
		RepoDir: t.TempDir(),
		Diffs:   "+hello",
		Files:   []model.Diff{{NewPath: "hello.go"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Path != "hello.go" {
		t.Fatalf("got %#v", got)
	}
}
