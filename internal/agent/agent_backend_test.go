// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package agent

import (
	"context"
	"testing"

	"github.com/alibaba/open-code-review/internal/config/template"
	"github.com/alibaba/open-code-review/internal/model"
	"github.com/alibaba/open-code-review/internal/tool"
)

type stubGroupBackend struct {
	comments []model.LlmComment
	calls    int
}

func (s *stubGroupBackend) ReviewGroup(_ context.Context, _, _, _, _ string, _ []model.Diff) ([]model.LlmComment, error) {
	s.calls++
	return s.comments, nil
}

func TestExecuteGroupAgentBackendCollectsFindings(t *testing.T) {
	backend := &stubGroupBackend{comments: []model.LlmComment{{
		Path: "a.go", Content: "agent finding", StartLine: 2, EndLine: 2,
	}}}
	collector := tool.NewCommentCollector()
	a := New(Args{
		RepoDir:          t.TempDir(),
		AgentBackend:     backend,
		CommentCollector: collector,
		Template:         template.Template{MaxTokens: 1000, MaxToolRequestTimes: 4},
	})
	ok, stop, err := a.executeGroupSubtask(context.Background(), FileGroup{
		Label: "a.go",
		Diffs: []model.Diff{{NewPath: "a.go", Diff: "+x"}},
	})
	if err != nil || !ok || stop != nil {
		t.Fatalf("execute = %v %v %v", ok, stop, err)
	}
	if backend.calls != 1 {
		t.Fatalf("backend calls = %d", backend.calls)
	}
	got := collector.Comments()
	if len(got) != 1 || got[0].Content != "agent finding" {
		t.Fatalf("comments = %#v", got)
	}
}
