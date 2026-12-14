---
name: 2026-12-14 Agents Memory Split
description: Task record for splitting the agents-memory skill into single-subject skills, making all of them apply without being named, and releasing 0.1.2.
tags:
  - agents/history
  - area/skill
date: 2026-12-14
related:
  - "[[open-work]]"
---

# 2026-12-14 Agents Memory Split

## Summary

The owner found `skills/agents-memory/SKILL.md` (455 lines, plus 650 lines of references) covered too many subjects and asked for it to follow SRP, split into several skills, all used without being named. Text moves as written; section numbers stay, and a cross-reference to a section in another skill names that skill.

## Tasks

| # | Task | Branch | PR |
|---|------|--------|----|
| 1 | Task record | `plan/agents-memory-split` | #7 |
| 2 | Split agents-memory into nine skills | `refactor/agents-memory-split` | #8 |
| 3 | Hooks name every skill, every session and every message | `feat/memory-hooks` | #9 |
| 4 | Release | `release/0.1.2` | #10 |

### Task 1 — plan/agents-memory-split

Record written; open-work item added.

### Task 2 — refactor/agents-memory-split

- `agents-memory` keeps Sections 0 and 2 and the evals, and gains a routing table. Sections move as written to `agents-memory-scope` (1), `agents-memory-layout` (3, 7), `agents-memory-frontmatter` (4), `agents-memory-writing-format` (5, with `references/writing-format.md`), `agents-memory-templates` (6, with `references/file-templates.md`), `agents-memory-maintenance` (9), `agents-memory-bootstrap` (8, 10, with `references/content-discovery.md`), and `agents-memory-verification` (11, 12).
- A reference to a section in another skill now names that skill. Each description carries its own always-on trigger.
- [[agents-memory-skill]], [[plugin-layout]], `AGENTS.md`, `README.md`, and [[project-status]] describe nine skills.

### Task 3 — feat/memory-hooks

- `hooks/session-start.md` names all nine skills with their triggers.
- New UserPromptSubmit hook printing `hooks/every-prompt.md` before every user message.
- `README.md`, [[plugin-layout]], [[project-status]], and decision 0003 updated.

### Task 4 — release/0.1.2

- `plugin.json` version `0.1.2`; release notes in `wiki/logs/0/1/2/CHANGELOG.md`.
- PR column filled; open-work item removed; [[project-status]] updated.
