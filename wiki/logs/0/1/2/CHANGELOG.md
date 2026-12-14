# 0.1.2 (2026-12-14)

The `agents-memory` skill is split into nine single-subject skills, and every one of them
applies without being named.

## Changed

- `agents-memory` keeps the standing and core rules and routes every other subject to one of
  eight new skills: `agents-memory-scope`, `agents-memory-layout`,
  `agents-memory-frontmatter`, `agents-memory-writing-format`, `agents-memory-templates`,
  `agents-memory-maintenance`, `agents-memory-bootstrap`, and `agents-memory-verification`.
  The rules move as written; a reference to a section in another skill now names that skill.
- The SessionStart hook names all nine skills and when each applies.

## Added

- A UserPromptSubmit hook prints `hooks/every-prompt.md` before every user message, so the
  skills a message needs are applied even when the user never mentions them.

**What a reader has to do:** update the plugin and start a new session.
