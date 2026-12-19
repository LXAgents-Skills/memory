---
name: Agents Memory Skill Structure
description: How the agents-memory skill set is laid out, which skill owns which section, and the rules for editing it.
tags:
  - agents/domain
  - area/skill
related:
  - "[[plugin-layout]]"
  - "[[0001-memory-is-source-of-truth]]"
source-paths:
  - skills/
updated: 2026-12-14
---

# Agents Memory Skill Structure

The product of this repository is the `agents-memory` skill set: nine skills, one folder each under `skills/`, plus the `auto` index. The section numbers of the original single instruction are kept inside the skills.

## Structure

| Path | Sections | Role |
|------|----------|------|
| `skills/auto/` | none | Index of every skill: title, id, description, trigger, untrigger; printed at session start |
| `skills/agents-memory/` | 0, 2 | Standing rules and core rules; `evals/` |
| `skills/scope/` | 1 | Repositories in scope and isolation |
| `skills/layout/` | 3, 7 | Directory layout, naming, what belongs where |
| `skills/frontmatter/` | 4 | Frontmatter |
| `skills/writing-format/` | 5 | Writing format; full text in `references/writing-format.md` |
| `skills/templates/` | 6 | File templates; full text in `references/file-templates.md` |
| `skills/maintenance/` | 9 | Maintenance during every task |
| `skills/bootstrap/` | 8, 10 | Bootstrap or audit run; `references/content-discovery.md` |
| `skills/verification/` | 11, 12 | Verification checklist and prohibited list |

## Rules and Invariants

- Each subject skill is named for its subject alone (`scope`, not `agents-memory-scope`): the plugin prefix `lxagents-memory:` is the namespace, as in `lxagents-shared-instruction`.
- One subject per skill. A new subject gets a new `{subject}` skill and an entry in `skills/auto/SKILL.md`.
- Section numbers are stable inside a skill. A skill never names another skill or a section of one: it states the fact. ^section-numbers
- Only `skills/auto/SKILL.md` lists skills together; `scripts/validate.sh` fails when another skill names a skill.
- Every description carries an always-on trigger ("even when the user never mentions agent docs"), so each skill applies without being named. It stays under 1024 characters.
- The content stays language- and framework-agnostic. Examples may name languages, but no rule may depend on one.
- Sections 0.1 (always maintain agent docs) and 0.2 (never write MCP, plugin, or skill content into a repository) are standing rules in the entry skill. Do not weaken them.

## Related

- [[plugin-layout|Plugin Layout]]: how the skills are shipped
