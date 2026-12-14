# 0.1.3 (2026-12-14)

Skill names no longer repeat the plugin's name.

## Changed

- The eight subject skills drop the `agents-memory-` prefix: `scope`, `layout`, `frontmatter`,
  `writing-format`, `templates`, `maintenance`, `bootstrap`, and `verification`. They are
  invoked as `lxagents-memory:scope` and so on. `agents-memory` keeps its name.

**What a reader has to do:** update the plugin and start a new session. Anything that named
`lxagents-memory:agents-memory-{subject}` now names `lxagents-memory:{subject}`.
