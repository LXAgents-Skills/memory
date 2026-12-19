---
name: Agent Entry File
description: Entry point for AI agents working in LXAgents-Skills/memory. Summarizes the repository and links to detailed docs, skills, current state, and history.
tags:
  - agents/entry
updated: 2026-12-04
---

# Agent Entry File

> [!info] Audience
> This file and everything under `.agents/` are written for AI agents working in this repository. Human-facing documentation lives in `README.md` and `wiki/`.

This repository is `LXAgents-Skills/memory`. Its product is the `agents-memory` skill set (nine skills, one subject each, plus the `auto` index), shipped as the Claude Code plugin `lxagents-memory`, which is also its own marketplace. The skills are language- and framework-agnostic and tells agents how to keep `AGENTS.md` and `.agents/**` current in any repository.

The content of `skills/agents-memory*/` is the source of truth for agent-doc conventions across the LXAgents-Skills organization. When another repository disagrees with it, the other repository changes.

## Tech Stack

- Markdown skill (`SKILL.md` with YAML frontmatter) and Claude Code plugin manifests in JSON.
- Bash for `scripts/`; `scripts/validate.sh` uses `python3` or `node` for its JSON check.

## Repository Map

| Path | Purpose |
|------|---------|
| `skills/agents-memory/` | Standing and core rules; `evals/` |
| `skills/auto/` | Index of every skill: title, id, description, trigger, untrigger; printed at session start |
| `skills/{subject}/` | One skill per subject; some carry `references/` |
| `.claude-plugin/` | `plugin.json` and `marketplace.json` |
| `hooks/` | SessionStart hook printing `skills/auto/SKILL.md`; UserPromptSubmit hook |
| `scripts/validate.sh` | Validates manifests, skills, and agent docs |
| `wiki/logs/` | Human-facing release notes |

## Documentation

- [Agents Memory Skill Structure](.agents/plugin/agents-memory-skill.md): the nine skills and `auto`, which sections each owns, and the rules for editing them
- [Plugin Layout](.agents/plugin/plugin-layout.md): manifests, hooks, and what must not be added

## Working Rules

- Before starting a task, read Project Status and Open Work.
- After changing the repository, update the affected `.agents/` files and add a history entry, as described in [Maintain Agent Docs](.agents/skills/maintain-agent-docs/SKILL.md).
- Never write the content of MCP servers, plugins, or external skills into this repository. This repository's own skill is the only exception, because it is the product.

## Skills

- [Validate the Plugin](.agents/skills/validate-plugin/SKILL.md): check manifests, skills, and agent docs before committing
- [Cut a Release](.agents/skills/cut-a-release/SKILL.md): ship a new plugin version as the last task of a chain
- [Maintain Agent Docs](.agents/skills/maintain-agent-docs/SKILL.md): how this repository's agent docs are organized and kept current

## State and History

- [Project Status](.agents/state/project-status.md): current state of the repository
- [Open Work](.agents/state/open-work.md): in-progress and planned work
- [Known Issues](.agents/state/known-issues.md): known bugs and limitations
- [History Index](.agents/history/history-index.md): chronological record of changes
- [Decisions Index](.agents/decisions/decisions-index.md): significant technical decisions
