---
name: 0001 Memory Is the Source of Truth
description: The agents-memory skill in this repository decides agent-doc conventions; other LXAgents-Skills repositories change to match it, never the reverse.
tags:
  - agents/decision
date: 2026-12-04
status: accepted
related:
  - "[[2026-12-04-agents-memory-skill]]"
---

# 0001 Memory Is the Source of Truth

## Context

Other repositories in the organization (`shared-instruction`, `security`, `template`, `agentic`) carried their own, conflicting rules for `AGENTS.md`, `.agents/` layout, indexes, and memory.

## Decision

`skills/agents-memory/` is authoritative. A conflict is resolved by changing the other repository. The skill is not edited to fit another repository.

## Consequences

- Changes to the skill can force changes in the other repositories, so each change here is reviewed for that blast radius.
- The skill stays language- and framework-agnostic, because it applies to every repository.

## Evidence

- [[2026-12-04-agents-memory-skill]]
