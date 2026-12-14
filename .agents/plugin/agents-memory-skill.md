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

The product of this repository is the `agents-memory` skill set: one entry skill and eight subject skills, one folder each under `skills/`. The section numbers of the original single instruction are kept inside the skills.

## Structure

| Path | Sections | Role |
|------|----------|------|
| `skills/agents-memory/` | 0, 2 | Entry: standing rules, core rules, routing table to the others; `evals/` |
| `skills/scope/` | 1 | Repositories in scope and isolation |
| `skills/layout/` | 3, 7 | Directory layout, naming, what belongs where |
| `skills/frontmatter/` | 4 | Frontmatter |
| `skills/writing-format/` | 5 | Writing format; full text in `references/writing-format.md` |
| `skills/templates/` | 6 | File templates; full text in `references/file-templates.md` |
| `skills/maintenance/` | 9 | Maintenance during every task |
| `skills/bootstrap/` | 8, 10 | Bootstrap or audit run; `references/content-discovery.md` |
| `skills/verification/` | 11, 12 | Verification checklist and prohibited list |

## Rules and Invariants

- Each subject skill is named for its subject alone (`scope`, not `agents-memory-scope`): the plugin prefix `lxagents-memory:` is the namespace, as in `lxagents-shared-instruction`. The entry skill keeps the name `agents-memory`, because other plugins name it.
- One subject per skill. A new subject gets a new `{subject}` skill and a row in the entry skill's routing table and in the hooks.
- Section numbers are stable. A reference to a section in another skill names that skill: "Section 6.7 of the `templates` skill". ^section-numbers
- Every description carries an always-on trigger ("even when the user never mentions agent docs"), so each skill applies without being named. It stays under 1024 characters.
- The content stays language- and framework-agnostic. Examples may name languages, but no rule may depend on one.
- Sections 0.1 (always maintain agent docs) and 0.2 (never write MCP, plugin, or skill content into a repository) are standing rules in the entry skill. Do not weaken them.

## Related

- [[plugin-layout|Plugin Layout]]: how the skills are shipped
