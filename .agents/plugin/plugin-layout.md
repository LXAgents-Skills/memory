---
name: Plugin Layout
description: How this repository is packaged as the Claude Code plugin lxagents-memory and its own one-plugin marketplace, and what must not be added.
tags:
  - agents/domain
  - area/plugin
related:
  - "[[agents-memory-skill]]"
  - "[[0002-plugin-and-marketplace-layout]]"
source-paths:
  - .claude-plugin/
  - hooks/
updated: 2026-12-04
---

# Plugin Layout

The repository root is a Claude Code plugin root and a marketplace root at the same time.

## Structure

| Path | Role |
|------|------|
| `.claude-plugin/plugin.json` | Plugin manifest: `name` `lxagents-memory`, `version`, `description`, `author`, `repository`, `license` |
| `.claude-plugin/marketplace.json` | Marketplace `lxagents-memory` with one entry whose `source` is `./` |
| `skills/` | Default skills folder; holds `agents-memory/` and the eight `agents-memory-{subject}/` skills |
| `hooks/hooks.json` | Hook configuration, loaded by default |
| `hooks/session-start.md` | Text the SessionStart hook prints into context: every skill with its trigger |
| `hooks/every-prompt.md` | One line the UserPromptSubmit hook prints before every user message |

## Rules and Invariants

- `version` lives only in `.claude-plugin/plugin.json`. The marketplace entry carries no version, so the two cannot disagree.
- There is no server, no build step, and no build output. Do not add `.mcp.json`, `bin/`, or compiled artifacts.
- `${CLAUDE_PLUGIN_ROOT}` in `hooks/hooks.json` is quoted so a path with spaces stays one argument.
- Install line, which `claude plugin validate` checks for in `README.md`: `/plugin install lxagents-memory --marketplace LXAgents-Skills/memory`.

## Related

- [[agents-memory-skill|Agents Memory Skill Structure]]
- [Validate the Plugin](../skills/validate-plugin/SKILL.md)
