---
name: Project Status
description: Current state of the repository, including implemented capabilities, build and test health, and maturity, as last verified.
tags:
  - agents/state
updated: 2026-12-14
---

# Project Status

> [!abstract] Snapshot
> The `agents-memory` skill and the `lxagents-memory` plugin are released as `0.1.1`.

## Implemented Capabilities

- Agents-memory skill set, nine skills: complete, see [[agents-memory-skill]]
- Always-on SessionStart and UserPromptSubmit hooks: complete, see [[plugin-layout]]
- Validation script: complete, see [Validate the Plugin](../skills/validate-plugin/SKILL.md)

## Build and Test Health

| Check | Command | Last Result | Verified |
|-------|---------|-------------|----------|
| Repository validator | `./scripts/validate.sh` | pass | 2026-12-04 |
| Plugin validator | `claude plugin validate .` | pass, one warning (see [[known-issues]]) | 2026-12-04 |
| Skill evals | `claude plugin eval . --scaffold` in `skills/agents-memory/` | not run | 2026-12-04 |

## Versions and Environment

- Plugin version `0.1.1`, pinned in `.claude-plugin/plugin.json`.

## Last Change

- [[2026-12-14-repository-skill-folders|2026-12-14 Repository Skill Folders]]
