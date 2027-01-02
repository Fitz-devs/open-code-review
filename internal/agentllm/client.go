// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

// Package agentllm adapts an external ACP agent into OCR's LLMClient.
// OCR keeps its own prompts, tool loop, and comment pipeline. The agent only
// returns the next model turn.
package agentllm

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/alibaba/open-code-review/internal/acpclient"
	"github.com/alibaba/open-code-review/internal/agentbackend"
	"github.com/alibaba/open-code-review/internal/llm"
)

// Client sends each OCR completion through a fresh ACP agent session.
type Client struct {
	Spec    agentbackend.Spec
	RepoDir string
	Version string
	Env     []string
}

func (c *Client) CompletionsWithCtx(ctx context.Context, req llm.ChatRequest) (*llm.ChatResponse, error) {
	if c == nil {
		return nil, fmt.Errorf("agent LLM client is nil")
	}
	dir := c.RepoDir
	if dir == "" {
		dir = "."
	}
	agent, err := acpclient.Start(ctx, acpclient.Options{
		Command:         c.Spec.Command,
		Args:            c.Spec.Args,
		Dir:             dir,
		Env:             c.Env,
		Stderr:          os.Stderr,
		Name:            "open-code-review",
		Version:         c.Version,
		DenyPermissions: true,
	})
	if err != nil {
		return nil, err
	}
	defer agent.Close()

	reply, err := agent.Prompt(ctx, buildPrompt(req))
	if err != nil {
		return nil, err
	}
	return parseTurn(reply, req.Model)
}

func buildPrompt(req llm.ChatRequest) string {
	var b strings.Builder
	b.WriteString("You are the model backend for OpenCodeReview.\n")
	b.WriteString("Do not use your own tools. Do not read files, search the repository, or run commands.\n")
	b.WriteString("OpenCodeReview already knows the file paths and will execute tools for you.\n")
	b.WriteString("If you need more context, return an OpenCodeReview tool call and wait for the tool result in the next turn.\n")
	b.WriteString("Reply with ONLY a JSON object of this shape:\n")
	b.WriteString(`{"content":"","tool_calls":[{"id":"call_1","name":"file_read","arguments":{"file_path":"path.go"}}]}`)
	b.WriteString("\nIf no tool is needed, return {\"content\":\"...\",\"tool_calls\":[]}.\n\n")
	if len(req.Tools) > 0 {
		tools, _ := json.Marshal(req.Tools)
		b.WriteString("Available OpenCodeReview tools:\n")
		b.Write(tools)
		b.WriteString("\n\n")
	}
	b.WriteString("Conversation:\n")
	for _, msg := range req.Messages {
		b.WriteString("role=")
		b.WriteString(msg.Role)
		if msg.ToolCallID != "" {
			b.WriteString(" tool_call_id=")
			b.WriteString(msg.ToolCallID)
		}
		b.WriteByte('\n')
		if len(msg.ToolCalls) > 0 {
			raw, _ := json.Marshal(msg.ToolCalls)
			b.Write(raw)
			b.WriteByte('\n')
		}
		b.WriteString(messageText(msg.Content))
		b.WriteString("\n\n")
	}
	return b.String()
}

func messageText(content any) string {
	switch v := content.(type) {
	case string:
		return v
	case nil:
		return ""
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		return string(raw)
	}
}

type turnDoc struct {
	Content   string         `json:"content"`
	ToolCalls []turnToolCall `json:"tool_calls"`
}

type turnToolCall struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func parseTurn(text, model string) (*llm.ChatResponse, error) {
	raw := extractJSONObject(text)
	if raw == "" {
		return nil, fmt.Errorf("ACP agent did not return a JSON model turn")
	}
	var doc turnDoc
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, fmt.Errorf("decode ACP model turn: %w", err)
	}
	calls := make([]llm.ToolCall, 0, len(doc.ToolCalls))
	for i, call := range doc.ToolCalls {
		name := strings.TrimSpace(call.Name)
		if name == "" {
			continue
		}
		id := strings.TrimSpace(call.ID)
		if id == "" {
			id = fmt.Sprintf("call_%d", i+1)
		}
		calls = append(calls, llm.ToolCall{
			ID:   id,
			Type: "function",
			Function: llm.FunctionCall{
				Name:      name,
				Arguments: argumentString(call.Arguments),
			},
		})
	}
	content := doc.Content
	return &llm.ChatResponse{
		Model: model,
		Choices: []llm.Choice{{
			Message: llm.ResponseMessage{
				Content:   &content,
				ToolCalls: calls,
			},
		}},
	}, nil
}

func argumentString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "{}"
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return s
		}
	}
	return string(raw)
}

func extractJSONObject(text string) string {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "```") {
		text = strings.TrimPrefix(text, "```json")
		text = strings.TrimPrefix(text, "```JSON")
		text = strings.TrimPrefix(text, "```")
		if i := strings.LastIndex(text, "```"); i >= 0 {
			text = text[:i]
		}
		text = strings.TrimSpace(text)
	}
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return ""
	}
	return text[start : end+1]
}
