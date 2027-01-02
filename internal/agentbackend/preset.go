// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

// Package agentbackend resolves ACP agent launch commands used as OCR LLM backends.
package agentbackend

import (
	"fmt"
	"os/exec"
	"strings"
)

const (
	PresetGrok        = "grok"
	PresetAntigravity = "antigravity"
	PresetCustom      = "custom"
)

// Spec is a resolved ACP agent launch command.
type Spec struct {
	Preset  string
	Command string
	Args    []string
}

// Resolve turns CLI flags into an ACP launch spec.
func Resolve(preset, command string, args []string) (Spec, error) {
	preset = strings.ToLower(strings.TrimSpace(preset))
	command = strings.TrimSpace(command)
	switch preset {
	case "":
		if command == "" {
			return Spec{}, fmt.Errorf("agent backend requires --agent or --agent-command")
		}
		preset = PresetCustom
	case PresetGrok:
		if command == "" {
			command = "grok"
		}
		if len(args) == 0 {
			args = []string{"agent", "--always-approve", "stdio"}
		}
	case PresetAntigravity:
		if command == "" {
			command = "agy"
		}
		if len(args) == 0 {
			args = []string{"acp", "--dangerously-skip-permissions"}
		}
	case PresetCustom:
		if command == "" {
			return Spec{}, fmt.Errorf("--agent custom requires --agent-command")
		}
	default:
		return Spec{}, fmt.Errorf("unknown --agent %q (want grok, antigravity, or custom)", preset)
	}
	if _, err := exec.LookPath(command); err != nil {
		return Spec{}, fmt.Errorf("ACP agent command %q not found on PATH: %w", command, err)
	}
	return Spec{Preset: preset, Command: command, Args: append([]string(nil), args...)}, nil
}

// Label is the non-secret provider name recorded on the review session.
func (s Spec) Label() string {
	if s.Preset == "" {
		return "acp"
	}
	return "acp:" + s.Preset
}
