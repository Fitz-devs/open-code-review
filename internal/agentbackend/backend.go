// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package agentbackend

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/alibaba/open-code-review/internal/acpclient"
	"github.com/alibaba/open-code-review/internal/model"
)

// Request is one OCR review group handed to an external agent.
type Request struct {
	RepoDir    string
	Background string
	Rule       string
	Diffs      string
	Files      []model.Diff
}

// Backend reviews one OCR group through an ACP agent process.
type Backend struct {
	Spec    Spec
	Version string
	Env     []string
}

// ReviewGroup starts a fresh ACP session, asks the agent to review the group,
// and parses structured findings from the agent reply.
func (b *Backend) ReviewGroup(ctx context.Context, req Request) ([]model.LlmComment, error) {
	if b == nil {
		return nil, fmt.Errorf("ACP backend is nil")
	}
	client, err := acpclient.Start(ctx, acpclient.Options{
		Command: b.Spec.Command,
		Args:    b.Spec.Args,
		Dir:     req.RepoDir,
		Env:     b.Env,
		Stderr:  os.Stderr,
		Name:    "open-code-review",
		Version: b.Version,
	})
	if err != nil {
		return nil, err
	}
	defer client.Close()

	reply, err := client.Prompt(ctx, buildPrompt(req))
	if err != nil {
		return nil, err
	}
	allowed := make(map[string]struct{}, len(req.Files))
	for _, d := range req.Files {
		if d.NewPath != "" {
			allowed[d.NewPath] = struct{}{}
		}
	}
	return parseFindings(reply, allowed)
}

func buildPrompt(req Request) string {
	var b strings.Builder
	b.WriteString("You are the review backend for OpenCodeReview.\n")
	b.WriteString("Review only the files and diffs below. Do not modify files, do not commit, and do not open a pull request.\n")
	b.WriteString("You may read repository files for context. Report defects only.\n\n")
	if strings.TrimSpace(req.Background) != "" {
		b.WriteString("Business context:\n")
		b.WriteString(req.Background)
		b.WriteString("\n\n")
	}
	if strings.TrimSpace(req.Rule) != "" {
		b.WriteString("Review rules:\n")
		b.WriteString(req.Rule)
		b.WriteString("\n\n")
	}
	b.WriteString("Diffs:\n")
	b.WriteString(req.Diffs)
	b.WriteString("\n\nReturn ONLY a JSON object with this shape:\n")
	b.WriteString(`{"comments":[{"path":"relative/file.go","content":"finding","start_line":1,"end_line":1,"severity":"high","category":"bug","existing_code":"optional snippet"}]}`)
	b.WriteString("\nIf there are no findings, return {\"comments\":[]}.\n")
	b.WriteString("severity must be one of critical, high, medium, low. category must be one of bug, security, performance, maintainability, test, style, documentation, other.\n")
	return b.String()
}
