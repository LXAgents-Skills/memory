---
name: 2026-12-14 Repository Skill Folders
description: Task record for moving repository skills to .agents/skills/{skill-name}/SKILL.md in the agents-memory skill and in this repository, and releasing 0.1.1.
tags:
  - agents/history
  - area/plugin
date: 2026-12-14
related:
  - "[[open-work]]"
---

# 2026-12-14 Repository Skill Folders

## Summary

The owner asked that every repository's `.agents/skills/` hold real skill folders, specific to that repository and read only when named, defined in the `lxagents-shared-instruction` plugin as its `repository-skills` skill (6.0.9). The `agents-memory` skill described `.agents/skills/{folder}/{file-name}.md`, so it changes to the new layout and points to `repository-skills` for the skill shape. Part of a coordinated change with `shared-instruction`, `agentic`, `security`, `template`, and `local`.

## Tasks

| # | Task | Branch | PR |
|---|------|--------|----|
| 1 | Task record | `plan/skill-order-and-repo-skills` | #4 |
| 2 | Update agents-memory and convert this repository's skills | `refactor/agents-skills` | #5 |
| 3 | Release | `release/0.1.1` | #6 |

### Task 1 — plan/skill-order-and-repo-skills

Record written; open-work item added.

### Task 2 — refactor/agents-skills

- `agents-memory`: repository skills are `.agents/skills/{skill-name}/SKILL.md`, one procedure each, flat, only for procedures that cannot run in another repository, read only when named; the skill shape points to the `repository-skills` skill. `SKILL.md` is exempt from unique file names and uses skill frontmatter; repository skills are linked by relative path. Templates 6.1, 6.3, 6.7 and the verification checklist updated; one eval grader path updated.
- This repository: `.agents/skills/{group}/{name}.md` moved to `.agents/skills/{name}/SKILL.md` for `maintain-agent-docs`, `validate-plugin`, `cut-a-release`; links updated; `scripts/validate.sh` exempts `SKILL.md`.

### Task 3 — release/0.1.1

- `version` 0.1.1; `wiki/logs/0/1/1/CHANGELOG.md`; open-work item removed; [[project-status]] updated.
