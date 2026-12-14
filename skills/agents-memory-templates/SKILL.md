---
name: agents-memory-templates
description: Starting structures for AGENTS.md, domain docs, repository skills, state files, history entries and indexes, decisions, and the maintenance skill. Use this skill whenever you create one of those files, including the state and history updates every repository-changing task writes, even when the user never mentions agent docs.
---

# Agents Memory: File Templates

Part of the `agents-memory` skill set: the `agents-memory` skill holds the standing rules and the core rules, and routes to this skill. "This repository" means the single repository whose `AGENTS.md` and `.agents/` you are writing; with several in scope, apply every rule to each one separately.

## 6. File Templates

Starting structures for `AGENTS.md` (6.1), domain docs (6.2), skills (6.3), state files (6.4), history entries and the history index (6.5), decisions and the decisions index (6.6), and the maintenance skill (6.7) are in **[references/file-templates.md](references/file-templates.md)**. Read it before creating any of those files. Omit sections that do not apply, and add sections only when they serve the file's single responsibility.

Always create `.agents/skills/maintain-agent-docs/SKILL.md` (Section 6.7). It states this repository's own conventions briefly, so future agents can maintain the docs. It must not copy this instruction (Section 0.2 of the `agents-memory` skill).
