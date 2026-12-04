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
| 1 | Record the plan and bootstrap the agent docs | `plan/agents-memory` | |
| 2 | Add the skill, plugin manifests, SessionStart hook, evals, and validator | `feat/agents-memory-skill` | |
| 3 | Release 0.1.0 | `release/0.1.0` | |

## Task Entries

### Task 1 — plan/agents-memory

- Added `AGENTS.md`, the state files, the history and decisions indexes, [[0001-memory-is-source-of-truth]], and [[maintain-agent-docs]].
- Added `.gitignore` for `.agents/plans/` and eval workspaces.
- Next: task 2 adds the skill itself.
