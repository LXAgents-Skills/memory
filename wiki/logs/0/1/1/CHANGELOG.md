# 0.1.1 (2026-12-14)

Repository skills become real skill folders.

## Changed

- `agents-memory`: each repository procedure lives at `.agents/skills/{skill-name}/SKILL.md`,
  one procedure per folder, with skill frontmatter, and only when it cannot run unchanged in
  another repository. The skill shape is the `repository-skills` skill's, in
  `lxagents-shared-instruction` 6.0.9. `SKILL.md` is exempt from the unique-file-name rule, and
  repository skills are linked by relative path.

**What a reader has to do:** update the plugin and start a new session. Repositories with
`.agents/skills/{folder}/{file}.md` convert them to `.agents/skills/{file}/SKILL.md`.
