---
name: 2026-12-14 Skill Names
description: Task record for dropping the repeated agents-memory- prefix from eight skill names and releasing 0.1.3.
tags:
  - agents/history
  - area/skill
date: 2026-12-14
related:
  - "[[open-work]]"
  - "[[2026-12-14-agents-memory-split]]"
---

# 2026-12-14 Skill Names

## Summary

The owner saw the skills listed as `lxagents-memory:agents-memory-scope` and so on, which repeats the plugin's name. `lxagents-shared-instruction` names its skills by subject alone (`pdf`, `repository`), because the plugin prefix is the namespace. The eight subject skills drop `agents-memory-`; `agents-memory` keeps its name, because other plugins name it. The owner asked for one branch.

## Tasks

| # | Task | Branch | PR |
|---|------|--------|----|
| 1 | Task record | `release/0.1.3` | #11 |
| 2 | Rename the eight subject skills | `release/0.1.3` | #11 |
| 3 | Release | `release/0.1.3` | #11 |

### Task 1 — record

Record written; open-work item added.

### Task 2 — rename

- `skills/agents-memory-{subject}/` moved to `skills/{subject}/` for scope, layout, frontmatter, writing-format, templates, maintenance, bootstrap, and verification; each `name` matches.
- Every reference outside history and release notes uses the new names: skills, hooks, `AGENTS.md`, `README.md`, [[agents-memory-skill]] (which now states the naming rule), and [[plugin-layout]].

### Task 3 — release

- `plugin.json` version `0.1.3`; release notes in `wiki/logs/0/1/3/CHANGELOG.md`.
- Open-work item removed; [[project-status]] updated.
