---
title: Coding Agents
---

Open Code Review (OCR) integrates with coding agents through platform-specific plugins and portable Agent Skills.

Choose your platform, then decide which model will review the code. Both modes use Git 2.41+ and the `ocr` CLI.

## Choose your agent

| Agent | Integration | Setup |
| --- | --- | --- |
| Claude Code | Slash commands | [Claude Code guide](../claude-code/) |
| GitHub Copilot CLI | Agent Skills | [Copilot CLI guide](../copilot-cli/) |
| Codex | Agent Skills | [Codex setup](https://github.com/alibaba/open-code-review/blob/main/plugins/open-code-review/README.md#codex) |
| Cursor | Agent Skills | [Cursor setup](https://github.com/alibaba/open-code-review/blob/main/plugins/open-code-review/README.md#cursor) |
| Google Antigravity | Agent Skills | [Antigravity setup](../agent-skill/#google-antigravity) |
| Kimi Code | Slash commands and Agent Skills | [Kimi Code setup](https://github.com/alibaba/open-code-review/blob/main/plugins/open-code-review/README.md#kimi-code) |
| MiniMax Code | Agent Skills | [MiniMax Code setup](https://github.com/alibaba/open-code-review/blob/main/plugins/open-code-review/README.md#minimax-code) |
| OpenCode | Native tools | [OpenCode guide](https://github.com/alibaba/open-code-review/blob/main/plugins/open-code-review/opencode/README.md) |
| QCA Forward | Agent Skill and Forward template | [QCA Forward guide](https://github.com/alibaba/open-code-review/blob/main/plugins/open-code-review/qca/README.md) |

## Choose a review mode

- **OCR-managed review.** OCR performs the review using its [configured LLM](../../configuration/).
- **ACP agent as LLM.** `ocr review --agent grok` or `ocr review --agent antigravity` keeps the original OCR review loop. OCR still selects files, groups diffs, injects rules, executes `file_read` / `code_search`, and filters comments. The agent only returns the next model turn. This uses the agent's own login and subscription. It does not need an OCR API key.
- **Delegated review.** The host agent reviews with its own model. OCR selects files and supplies review rules. See [Delegation Mode](../delegate/).

```bash
# Grok Build must already be installed and signed in
ocr review --agent grok

# Antigravity CLI must already be installed and signed in
ocr review --agent antigravity

# Any other ACP v1 stdio agent
ocr review --agent custom --agent-command my-agent --agent-arg acp
```

Without `--agent`, `ocr review` is unchanged. `--agent` cannot be combined with `--provider` or `--model`. The agent is instructed not to read files itself; OCR tools still fetch context. Subscription terms still apply.

QCA Forward uses delegated review. Every other integration in the table supports both modes.

## Other coding agents

For coding agent integrations on other platforms, follow the [Agent Skill guide](../agent-skill/) if your agent can load Agent Skills and run local commands.
