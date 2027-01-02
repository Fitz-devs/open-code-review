// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

// Package acpclient talks to an ACP v1 agent over stdio.
package acpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const protocolVersion = 1

// Options configure one ACP agent process.
type Options struct {
	Command string
	Args    []string
	Dir     string
	Env     []string
	Stderr  io.Writer
	Name    string
	Version string
	// DenyPermissions rejects agent tool permission requests. Agent-as-LLM
	// mode uses this so the external agent cannot read the repository itself.
	DenyPermissions bool
}

// Client is a single ACP session against one agent process.
type Client struct {
	opts    Options
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	rpc     *rpcConn
	pending map[string]chan rpcMessage
	mu      sync.Mutex
	closed  bool
	session string
	text    strings.Builder
	readErr error
	done    chan struct{}
}

// Start launches the agent and completes initialize plus session/new.
func Start(ctx context.Context, opts Options) (*Client, error) {
	if strings.TrimSpace(opts.Command) == "" {
		return nil, fmt.Errorf("ACP agent command is empty")
	}
	if opts.Dir == "" {
		return nil, fmt.Errorf("ACP session cwd is empty")
	}
	if opts.Name == "" {
		opts.Name = "open-code-review"
	}
	cmd := exec.CommandContext(ctx, opts.Command, opts.Args...)
	cmd.Dir = opts.Dir
	if len(opts.Env) > 0 {
		cmd.Env = append(os.Environ(), opts.Env...)
	}
	if opts.Stderr != nil {
		cmd.Stderr = opts.Stderr
	} else {
		cmd.Stderr = io.Discard
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return nil, fmt.Errorf("start ACP agent %q: %w", opts.Command, err)
	}
	client := &Client{
		opts:    opts,
		cmd:     cmd,
		stdin:   stdin,
		rpc:     newRPCConn(stdout, stdin),
		pending: make(map[string]chan rpcMessage),
		done:    make(chan struct{}),
	}
	go client.readLoop()
	if err := client.initialize(ctx); err != nil {
		_ = client.Close()
		return nil, err
	}
	if err := client.newSession(ctx); err != nil {
		_ = client.Close()
		return nil, err
	}
	return client, nil
}

// Prompt sends one user turn and returns the concatenated agent text.
func (c *Client) Prompt(ctx context.Context, text string) (string, error) {
	c.mu.Lock()
	c.text.Reset()
	session := c.session
	c.mu.Unlock()
	if session == "" {
		return "", fmt.Errorf("ACP session is not ready")
	}
	_, err := c.call(ctx, "session/prompt", map[string]any{
		"sessionId": session,
		"prompt": []map[string]string{{
			"type": "text",
			"text": text,
		}},
	})
	c.mu.Lock()
	out := c.text.String()
	c.mu.Unlock()
	if err != nil {
		return out, err
	}
	return out, nil
}

// Close ends the session and stops the agent process.
func (c *Client) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	session := c.session
	c.mu.Unlock()

	if session != "" {
		_ = c.rpc.write(rpcMessage{
			Method: "session/cancel",
			Params: mustJSON(map[string]string{"sessionId": session}),
		})
	}
	_ = c.stdin.Close()
	done := make(chan error, 1)
	go func() { done <- c.cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		if c.cmd.Process != nil {
			_ = c.cmd.Process.Kill()
		}
		<-done
	}
	<-c.done
	return nil
}

func (c *Client) initialize(ctx context.Context) error {
	_, err := c.call(ctx, "initialize", map[string]any{
		"protocolVersion": protocolVersion,
		"clientCapabilities": map[string]any{
			"fs": map[string]bool{
				"readTextFile":  false,
				"writeTextFile": false,
			},
			"terminal": false,
		},
		"clientInfo": map[string]string{
			"name":    c.opts.Name,
			"version": c.opts.Version,
		},
	})
	return err
}

func (c *Client) newSession(ctx context.Context) error {
	result, err := c.call(ctx, "session/new", map[string]any{
		"cwd":        c.opts.Dir,
		"mcpServers": []any{},
	})
	if err != nil {
		return err
	}
	var resp struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return fmt.Errorf("decode session/new: %w", err)
	}
	if resp.SessionID == "" {
		return fmt.Errorf("ACP agent returned an empty session id")
	}
	c.mu.Lock()
	c.session = resp.SessionID
	c.mu.Unlock()
	return nil
}

func (c *Client) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := c.rpc.allocID()
	ch := make(chan rpcMessage, 1)
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil, fmt.Errorf("ACP client is closed")
	}
	c.pending[string(id)] = ch
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.pending, string(id))
		c.mu.Unlock()
	}()

	if err := c.rpc.write(rpcMessage{ID: id, Method: method, Params: mustJSON(params)}); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		_ = c.rpc.write(rpcMessage{
			Method: "session/cancel",
			Params: mustJSON(map[string]string{"sessionId": c.sessionID()}),
		})
		return nil, ctx.Err()
	case <-c.done:
		c.mu.Lock()
		err := c.readErr
		c.mu.Unlock()
		if err == nil {
			err = io.EOF
		}
		return nil, fmt.Errorf("ACP agent exited during %s: %w", method, err)
	case msg := <-ch:
		if msg.Error != nil {
			return nil, fmt.Errorf("ACP %s: %w", method, msg.Error)
		}
		return msg.Result, nil
	}
}

func (c *Client) sessionID() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.session
}

func (c *Client) readLoop() {
	defer close(c.done)
	for {
		msg, err := c.rpc.read()
		if err != nil {
			c.mu.Lock()
			c.readErr = err
			c.mu.Unlock()
			c.failPending(err)
			return
		}
		if msg.Method != "" && len(msg.ID) > 0 && string(msg.ID) != "null" {
			c.handleRequest(msg)
			continue
		}
		if msg.Method == "session/update" {
			c.handleUpdate(msg.Params)
			continue
		}
		if len(msg.ID) > 0 && string(msg.ID) != "null" {
			c.mu.Lock()
			ch := c.pending[string(msg.ID)]
			c.mu.Unlock()
			if ch != nil {
				ch <- msg
			}
		}
	}
}

func (c *Client) failPending(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, ch := range c.pending {
		ch <- rpcMessage{ID: json.RawMessage(id), Error: &rpcError{Message: err.Error()}}
	}
}

func (c *Client) handleUpdate(params json.RawMessage) {
	var note struct {
		Update struct {
			SessionUpdate string `json:"sessionUpdate"`
			Content       struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			Text string `json:"text"`
		} `json:"update"`
	}
	if err := json.Unmarshal(params, &note); err != nil {
		return
	}
	text := note.Update.Content.Text
	if text == "" {
		text = note.Update.Text
	}
	if text == "" {
		return
	}
	switch note.Update.SessionUpdate {
	case "agent_message_chunk", "agent_message", "":
		c.mu.Lock()
		c.text.WriteString(text)
		c.mu.Unlock()
	}
}

func (c *Client) handleRequest(msg rpcMessage) {
	switch msg.Method {
	case "session/request_permission":
		if c.opts.DenyPermissions {
			_ = c.rpc.write(rpcMessage{ID: msg.ID, Result: mustJSON(permissionDeny(msg.Params))})
			return
		}
		_ = c.rpc.write(rpcMessage{ID: msg.ID, Result: mustJSON(permissionAllow(msg.Params))})
	default:
		_ = c.rpc.write(rpcMessage{
			ID: msg.ID,
			Error: &rpcError{
				Code:    -32601,
				Message: "OCR ACP client does not implement " + msg.Method,
			},
		})
	}
}

func permissionDeny(params json.RawMessage) map[string]any {
	var req struct {
		Options []struct {
			OptionID string `json:"optionId"`
			Kind     string `json:"kind"`
		} `json:"options"`
	}
	_ = json.Unmarshal(params, &req)
	chosen := ""
	for _, opt := range req.Options {
		if strings.HasPrefix(opt.Kind, "reject") {
			chosen = opt.OptionID
			break
		}
	}
	if chosen == "" {
		chosen = "reject"
	}
	return map[string]any{
		"outcome": map[string]string{
			"outcome":  "selected",
			"optionId": chosen,
		},
	}
}

func permissionAllow(params json.RawMessage) map[string]any {
	var req struct {
		Options []struct {
			OptionID string `json:"optionId"`
			Kind     string `json:"kind"`
		} `json:"options"`
	}
	_ = json.Unmarshal(params, &req)
	chosen := ""
	for _, opt := range req.Options {
		if strings.HasPrefix(opt.Kind, "allow") {
			chosen = opt.OptionID
			break
		}
	}
	if chosen == "" && len(req.Options) > 0 {
		chosen = req.Options[0].OptionID
	}
	if chosen == "" {
		chosen = "allow"
	}
	return map[string]any{
		"outcome": map[string]string{
			"outcome":  "selected",
			"optionId": chosen,
		},
	}
}

func mustJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage(`{}`)
	}
	return b
}
