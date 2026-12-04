---
name: 0002 Plugin and Marketplace Layout
description: The repository ships its skill as the Claude Code plugin lxagents-memory and is its own one-plugin marketplace.
tags:
  - agents/decision
date: 2026-12-04
status: accepted
related:
  - "[[plugin-layout]]"
---

# 0002 Plugin and Marketplace Layout

## Context

The skill must be installable in one step and must load in every session without being called.

## Decision

Package the repository as a Claude Code plugin (`.claude-plugin/plugin.json`) and list that plugin in a marketplace at the same root (`.claude-plugin/marketplace.json`, `source: "./"`). The skill lives in the default `skills/` folder in the open Agent Skills format.

## Consequences

- Installing takes one command: `/plugin install lxagents-memory --marketplace LXAgents-Skills/memory`.
- A clone also works with `claude --plugin-dir <clone>`.
- Other agents that read `SKILL.md` folders can use `skills/agents-memory/` directly.

## Evidence

- `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`
