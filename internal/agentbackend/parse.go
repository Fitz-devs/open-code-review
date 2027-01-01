// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 alibaba/open-code-review Contributors

package agentbackend

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/alibaba/open-code-review/internal/model"
)

type findingsDoc struct {
	Comments []model.LlmComment `json:"comments"`
}

func parseFindings(text string, allowed map[string]struct{}) ([]model.LlmComment, error) {
	raw := extractJSONObject(text)
	if raw == "" {
		return nil, fmt.Errorf("ACP agent did not return a JSON findings object")
	}
	var doc findingsDoc
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, fmt.Errorf("decode ACP findings: %w", err)
	}
	out := make([]model.LlmComment, 0, len(doc.Comments))
	for _, cm := range doc.Comments {
		cm.Path = strings.TrimSpace(cm.Path)
		cm.Content = strings.TrimSpace(cm.Content)
		if cm.Path == "" || cm.Content == "" {
			continue
		}
		if len(allowed) > 0 {
			if _, ok := allowed[cm.Path]; !ok {
				continue
			}
		}
		cm.Thinking = ""
		out = append(out, cm)
	}
	return out, nil
}

func extractJSONObject(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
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
