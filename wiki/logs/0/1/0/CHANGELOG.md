# 0.1.0 (2026-12-04)

First release of LXAgents Memory.

## Added

- `agents-memory` skill: the instruction for creating and maintaining `AGENTS.md` and
  `.agents/` (domain docs, repository skills, state, history and decisions) in any repository,
  in any language or framework.
- Two standing rules in the skill: agents always update `AGENTS.md` and `.agents/` as they
  work, and agents never write MCP, plugin or skill content into a repository.
- `lxagents-memory` plugin and marketplace manifests, so the skill installs with
  `/plugin install lxagents-memory --marketplace LXAgents-Skills/memory`.
- A SessionStart hook that keeps the skill always on.
- Three eval cases in `skills/agents-memory/evals/`.
- `scripts/validate.sh`.
