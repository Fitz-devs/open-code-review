---
title: 编程 Agent
---

Open Code Review（OCR）支持通过平台插件和通用 Agent Skills 实现编程 Agent 集成。

先选择编程 Agent，再选择由谁执行审查。两种模式都需要 Git 2.41+ 和 `ocr` CLI。

## 选择编程 Agent {#choose-your-agent}

| 编程 Agent | 集成方式 | 安装说明 |
| --- | --- | --- |
| Claude Code | 斜杠命令 | [Claude Code 指南](../claude-code/) |
| GitHub Copilot CLI | Agent Skills | [GitHub Copilot CLI 指南](../copilot-cli/) |
| Codex | Agent Skills | [Codex 插件说明](https://github.com/alibaba/open-code-review/blob/main/plugins/open-code-review/README.md#codex) |
| Cursor | Agent Skills | [Cursor 插件说明](https://github.com/alibaba/open-code-review/blob/main/plugins/open-code-review/README.md#cursor) |
| Google Antigravity | Agent Skills | [Google Antigravity 安装说明](../agent-skill/#google-antigravity) |
| Kimi Code | 斜杠命令和 Agent Skills | [Kimi Code 插件说明](https://github.com/alibaba/open-code-review/blob/main/plugins/open-code-review/README.md#kimi-code) |
| MiniMax Code | Agent Skills | [MiniMax Code 安装说明](https://github.com/alibaba/open-code-review/blob/main/plugins/open-code-review/README.md#minimax-code) |
| OpenCode | 原生工具 | [OpenCode 集成指南](https://github.com/alibaba/open-code-review/blob/main/plugins/open-code-review/opencode/README.md) |
| QCA Forward | Agent Skill 和 Forward 模板 | [QCA Forward 集成指南](https://github.com/alibaba/open-code-review/blob/main/plugins/open-code-review/qca/README.md) |

## 选择审查模式 {#choose-a-review-mode}

- **由 OCR 审查。** OCR 使用[已配置的 LLM](../../configuration/)完成审查。
- **ACP Agent 当作 LLM。** `ocr review --agent grok` 或 `ocr review --agent antigravity` 仍走原来的 OCR 审查循环。OCR 继续选文件、分组、注入规则、执行 `file_read` / `code_search`，并过滤评论。Agent 只返回下一轮模型输出。这条路径使用 Agent 自己的登录和订阅，不需要 OCR 的 API key。
- **委托审查。** 宿主 Agent 使用自己的模型完成审查。OCR 筛选文件并提供审查规则。参见[委托模式](../delegate/)。

```bash
# 需已安装并登录 Grok Build
ocr review --agent grok

# 需已安装并登录 Antigravity CLI
ocr review --agent antigravity

# 其他 ACP v1 stdio Agent
ocr review --agent custom --agent-command my-agent --agent-arg acp
```

不传 `--agent` 时，`ocr review` 与原来完全一致。`--agent` 不能与 `--provider` 或 `--model` 同时使用。Agent 被要求不要自己读文件，更多上下文仍由 OCR 工具获取。订阅条款仍然适用。

QCA Forward 使用委托模式。表中的其他集成均支持两种模式。

## 其他编程 Agent {#other-coding-agents}

如果你使用的 Agent 支持 Agent Skills 且能运行本地命令，可以按照 [Agent Skill 指南](../agent-skill/)安装通用审查 Skill。
