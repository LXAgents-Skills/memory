---
name: 2026-12-04 Agents Memory Skill
description: Task record for turning this repository into the always-on agents-memory skill plugin and releasing 0.1.0.
tags:
  - agents/history
  - area/plugin
date: 2026-12-04
related:
  - "[[open-work]]"
---

# 2026-12-04 Agents Memory Skill

## Summary

Turns the empty repository into the `lxagents-memory` plugin, which ships the always-on, language-agnostic `agents-memory` skill. The skill is the organization's source of truth for `AGENTS.md` and `.agents/**`. This entry is the task record: task 1 creates it, and each later task appends its own section.

## Tasks

| # | Task | Branch | PR |
|---|------|--------|----|
| 1 | Record the plan and bootstrap the agent docs | `plan/agents-memory` | #1 |
| 2 | Add the skill, plugin manifests, SessionStart hook, evals, and validator | `feat/agents-memory-skill` | #2 |
| 3 | Release 0.1.0 | `release/0.1.0` | #3 |

## Task Entries

### Task 1 — plan/agents-memory

- Added `AGENTS.md`, the state files, the history and decisions indexes, [[0001-memory-is-source-of-truth]], and [Maintain Agent Docs](../../../skills/maintain-agent-docs/SKILL.md).
- Added `.gitignore` for `.agents/plans/` and eval workspaces.
- Next: task 2 adds the skill itself.

### Task 2 — feat/agents-memory-skill

- Added `skills/agents-memory/` (SKILL.md, three references, three eval cases), `.claude-plugin/`, `hooks/`, `scripts/validate.sh`, and `README.md`.
- Added [[agents-memory-skill]], [[plugin-layout]], [Validate the Plugin](../../../skills/validate-plugin/SKILL.md), [[0002-plugin-and-marketplace-layout]], and [[0003-always-on-session-start-hook]].
- Verification: `./scripts/validate.sh` passed; `claude plugin validate .` passed with the missing-icon warning only.
- The eval cases were written but not run in this task.
- Next: task 3 releases 0.1.0.

### Task 3 — release/0.1.0

- Added `wiki/logs/0/1/0/CHANGELOG.md` and [Cut a Release](../../../skills/cut-a-release/SKILL.md). Version `0.1.0` was already set in `.claude-plugin/plugin.json` by task 2.
- Filled the PR column, removed the item from [[open-work]], and updated [[project-status]].
- The record is closed.
