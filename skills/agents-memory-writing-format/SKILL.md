---
name: agents-memory-writing-format
description: The Markdown syntax for agent files - wikilinks, block IDs, embeds, callouts, tags, diagrams, tables - kept readable as raw text. Use this skill whenever you write or edit the body of an AGENTS.md or .agents/ file, even when the user never mentions agent docs.
---

# Agents Memory: Writing Format

Part of the `agents-memory` skill set: the `agents-memory` skill holds the standing rules and the core rules, and routes to this skill. "This repository" means the single repository whose `AGENTS.md` and `.agents/` you are writing; with several in scope, apply every rule to each one separately.

## 5. Writing Format: Markdown Syntax for Agent Files

Agent files use standard Markdown (CommonMark and GitHub Flavored Markdown) plus an extended syntax: wikilinks between `.agents/` files, block IDs, embeds, callouts, tags, comments, highlights, Mermaid diagrams, math, footnotes, task lists, and tables.

**Read [references/writing-format.md](references/writing-format.md) before writing or editing any agent file.** The rules most often needed are:

- Start the body with one `# H1` matching `name`, then a one- or two-sentence summary.
- Put every path, command, environment variable, and config key in inline code.
- Inside `.agents/`, link with wikilinks by file name only: `[[project-status]]`, never by path, `name`, or alias. A repository skill is linked by relative path instead, because every one is `SKILL.md`: `[Run Unit Tests](../skills/run-unit-tests/SKILL.md)`. `AGENTS.md` uses relative Markdown links.
- Escape wikilink pipes inside tables: `[[file-name\|Text]]`.
- Never put essential information only in a comment, embed, highlight, or diagram.
