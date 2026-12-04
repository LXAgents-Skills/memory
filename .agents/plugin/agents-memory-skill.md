---
name: Agents Memory Skill Structure
description: How skills/agents-memory/ is laid out, which file owns which part of the instruction, and the rules for editing it.
tags:
  - agents/domain
  - area/skill
related:
  - "[[plugin-layout]]"
  - "[[0001-memory-is-source-of-truth]]"
source-paths:
  - skills/agents-memory/
updated: 2026-12-04
---

# Agents Memory Skill Structure

The product of this repository is one Agent Skill, `agents-memory`, in `skills/agents-memory/`.

## Structure

| Path | Role |
|------|------|
| `skills/agents-memory/SKILL.md` | Frontmatter (`name`, `description`) and the instruction body: Sections 0 to 4, 7, and 9 to 12, plus short pointers for Sections 5, 6, and 8 |
| `skills/agents-memory/references/writing-format.md` | Section 5 in full |
| `skills/agents-memory/references/file-templates.md` | Section 6 in full |
| `skills/agents-memory/references/content-discovery.md` | Section 8 in full |
| `skills/agents-memory/evals/{case}/` | Test cases in the `claude plugin eval` layout: `prompt.md`, `case.yaml`, `graders/`, `files/`, `place-files.sh` |

## Rules and Invariants

- Section numbers are stable. Cross-references in the body use them, so keep a section's number when moving it between `SKILL.md` and `references/`. ^section-numbers
- Keep `SKILL.md` under about 500 lines; move a long section into `references/` with a pointer.
- The `description` is the always-on trigger. It must say to use the skill in every repository session, not only when agent docs are mentioned. It stays under 1024 characters.
- The content stays language- and framework-agnostic. Examples may name languages, but no rule may depend on one.
- Sections 0.1 (always maintain agent docs) and 0.2 (never write MCP, plugin, or skill content into a repository) are standing rules. Do not weaken them.

## Related

- [[plugin-layout|Plugin Layout]]: how the skill is shipped
