// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package agentllm

import (
	"context"
	"testing"
	"time"

	"github.com/alibaba/open-code-review/internal/acpclient"
	"github.com/alibaba/open-code-review/internal/agentbackend"
	"github.com/alibaba/open-code-review/internal/llm"
)

func TestParseTurnReadsToolCalls(t *testing.T) {
	resp, err := parseTurn("```json\n{\"content\":\"\",\"tool_calls\":[{\"id\":\"c1\",\"name\":\"file_read\",\"arguments\":{\"file_path\":\"a.go\"}}]}\n```", "agent")
	if err != nil {
		t.Fatal(err)
	}
	calls := resp.ToolCalls()
	if len(calls) != 1 || calls[0].Function.Name != "file_read" || calls[0].Function.Arguments != `{"file_path":"a.go"}` {
		t.Fatalf("calls = %#v", calls)
	}
}

func TestCompletionsWithFakeAgent(t *testing.T) {
	cmd, args := acpclient.FakeCommand()
	client := &Client{
		Spec:    agentbackend.Spec{Preset: agentbackend.PresetCustom, Command: cmd, Args: args},
		RepoDir: t.TempDir(),
		Env:     []string{acpclient.FakeAgentEnv + "=1"},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := client.CompletionsWithCtx(ctx, llm.ChatRequest{
		Model: "fake",
		Messages: []llm.Message{
			llm.NewTextMessage("user", `<file path="hello.go">+func Hello() {}</file>`),
		},
		Tools: []llm.ToolDef{{Type: "function", Function: llm.FunctionDef{Name: "code_comment"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.ToolCalls()) == 0 {
		t.Fatal("expected tool calls from fake agent")
	}
}
