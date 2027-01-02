// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package acpclient

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"strings"
)

const FakeAgentEnv = "OCR_ACP_FAKE_AGENT"

// ServeFake speaks a minimal ACP agent on r/w. Tests re-exec the current
// binary with FakeAgentEnv=1 so Review can launch a real subprocess.
func ServeFake(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), maxRPCLine)
	sessionID := "sess-fake"
	for scanner.Scan() {
		var msg rpcMessage
		if err := json.Unmarshal(scanner.Bytes(), &msg); err != nil {
			return err
		}
		switch msg.Method {
		case "initialize":
			if err := writeRPC(w, rpcMessage{ID: msg.ID, Result: mustJSON(map[string]any{
				"protocolVersion": protocolVersion,
				"agentInfo":       map[string]string{"name": "ocr-fake-acp"},
			})}); err != nil {
				return err
			}
		case "session/new":
			if err := writeRPC(w, rpcMessage{ID: msg.ID, Result: mustJSON(map[string]string{
				"sessionId": sessionID,
			})}); err != nil {
				return err
			}
		case "session/prompt":
			finding := os.Getenv("OCR_ACP_FAKE_FINDING")
			if finding == "" {
				finding = fakeModelTurn(msg.Params)
			}
			if err := writeRPC(w, rpcMessage{
				Method: "session/update",
				Params: mustJSON(map[string]any{
					"sessionId": sessionID,
					"update": map[string]any{
						"sessionUpdate": "agent_message_chunk",
						"content":       map[string]string{"type": "text", "text": finding},
					},
				}),
			}); err != nil {
				return err
			}
			if err := writeRPC(w, rpcMessage{ID: msg.ID, Result: mustJSON(map[string]string{
				"stopReason": "end_turn",
			})}); err != nil {
				return err
			}
		case "session/cancel":
			return nil
		default:
			if len(msg.ID) > 0 && msg.Method != "" {
				if err := writeRPC(w, rpcMessage{ID: msg.ID, Result: mustJSON(map[string]any{})}); err != nil {
					return err
				}
			}
		}
	}
	return scanner.Err()
}

// MaybeServeFake exits the process after serving a fake agent when requested.
func MaybeServeFake() {
	if os.Getenv(FakeAgentEnv) != "1" {
		return
	}
	_ = ServeFake(os.Stdin, os.Stdout)
	os.Exit(0)
}

func fakeModelTurn(params json.RawMessage) string {
	text := string(params)
	switch {
	case strings.Contains(text, "approve_all_comments"):
		return `{"content":"","tool_calls":[{"id":"filter_1","name":"approve_all_comments","arguments":{}}]}`
	case strings.Contains(text, "submit_review_groups"):
		return `{"content":"","tool_calls":[{"id":"group_1","name":"submit_review_groups","arguments":{"groups":[]}}]}`
	case strings.Contains(text, `"role":"tool"`) || strings.Contains(text, "tool_call_id="):
		return `{"content":"","tool_calls":[{"id":"done_1","name":"task_done","arguments":{}}]}`
	default:
		path := "hello.go"
		if i := strings.Index(text, `<file path=\"`); i >= 0 {
			rest := text[i+len(`<file path=\"`):]
			if j := strings.Index(rest, `\"`); j > 0 {
				path = rest[:j]
			}
		} else if i := strings.Index(text, `<file path="`); i >= 0 {
			rest := text[i+len(`<file path="`):]
			if j := strings.Index(rest, `"`); j > 0 {
				path = rest[:j]
			}
		}
		return `{"content":"","tool_calls":[{"id":"comment_1","name":"code_comment","arguments":{"comments":[{"path":"` + path + `","content":"agent llm finding","existing_code":"func Hello() {}","start_line":2,"end_line":2,"severity":"medium","category":"bug"}]}},{"id":"done_1","name":"task_done","arguments":{}}]}`
	}
}

func writeRPC(w io.Writer, msg rpcMessage) error {
	msg.JSONRPC = "2.0"
	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = w.Write(append(payload, '\n'))
	return err
}

// FakeCommand returns a command that re-execs this test binary as a fake agent.
// The child must set FakeAgentEnv=1 so TestMain serves ACP instead of running tests.
func FakeCommand() (string, []string) {
	return os.Args[0], nil
}
