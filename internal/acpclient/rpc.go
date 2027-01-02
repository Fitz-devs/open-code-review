// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package acpclient

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

const maxRPCLine = 8 << 20

type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (e *rpcError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message == "" {
		return fmt.Sprintf("ACP error %d", e.Code)
	}
	return e.Message
}

type rpcConn struct {
	in     *bufio.Scanner
	out    io.Writer
	mu     sync.Mutex
	nextID int
}

func newRPCConn(r io.Reader, w io.Writer) *rpcConn {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), maxRPCLine)
	return &rpcConn{in: scanner, out: w}
}

func (c *rpcConn) write(msg rpcMessage) error {
	msg.JSONRPC = "2.0"
	payload, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, err := c.out.Write(append(payload, '\n')); err != nil {
		return err
	}
	return nil
}

func (c *rpcConn) read() (rpcMessage, error) {
	if !c.in.Scan() {
		if err := c.in.Err(); err != nil {
			return rpcMessage{}, err
		}
		return rpcMessage{}, io.EOF
	}
	line := c.in.Bytes()
	if len(line) == 0 {
		return c.read()
	}
	var msg rpcMessage
	if err := json.Unmarshal(line, &msg); err != nil {
		return rpcMessage{}, fmt.Errorf("decode ACP message: %w", err)
	}
	return msg, nil
}

func (c *rpcConn) allocID() json.RawMessage {
	c.nextID++
	return json.RawMessage(fmt.Sprintf("%d", c.nextID))
}
