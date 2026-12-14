---
name: 0003 Always-On Through a SessionStart Hook
description: The skill is made always-on by a pushy description plus a SessionStart hook that injects a short reminder into every session.
tags:
  - agents/decision
date: 2026-12-04
status: accepted
related:
  - "[[plugin-layout]]"
  - "[[agents-memory-skill]]"
---

# 0003 Always-On Through a SessionStart Hook

## Context

A skill loads only when the model decides its description matches the task. Agent-doc upkeep is needed in every task, including tasks whose wording never mentions docs, so a description alone under-triggers.

## Decision

Use two mechanisms together:

1. The skill `description` says to use it in every session that touches a repository.
2. `hooks/hooks.json` runs a SessionStart hook that prints `hooks/session-start.md`, a short reminder to load the skill, keep agent docs current, and never store MCP, plugin, or skill content in a repository.

The `Working Rules` section that the skill puts into every repository's `AGENTS.md` covers agents that do not load plugins.

## Consequences

- The reminder costs a few lines of context in every session.
- The reminder must stay a pointer to the skill. It must not grow into a second copy of the instruction.

## Evidence

- `hooks/hooks.json`, `hooks/session-start.md`

## Update 2026-12-14

The skill became nine skills ([[agents-memory-skill]]). `hooks/session-start.md` now names each skill with its trigger, and a UserPromptSubmit hook prints `hooks/every-prompt.md` before every user message, so the reminder reaches each task, not only the start of the session. Both remain reminders the model reads; they do not load a skill by themselves.
