---
name: Validate the Plugin
description: Checks the plugin manifests, the skill frontmatter, and the agent docs. Use it before every commit that touches skills/, .claude-plugin/, hooks/, AGENTS.md, or .agents/.
tags:
  - agents/skill
  - area/plugin
related:
  - "[[plugin-layout]]"
updated: 2026-12-04
---

# Validate the Plugin

Confirms that the repository loads as a plugin and that its agent docs are well formed.

## Prerequisites

- `bash`, plus `python3` or `node` for the JSON check.
- The `claude` CLI for the second step.

## Steps

1. Run the repository's own validator from the repository root:
   ```bash
   ./scripts/validate.sh
   ```
2. Run the Claude Code plugin validator:
   ```bash
   claude plugin validate .
   ```

## Verification

- Step 1 prints `OK: 1 skill(s) valid` and exits 0.
- Step 2 prints `Validation passed` or `Validation passed with warnings`. The only accepted warning is the missing plugin icon, recorded in [[known-issues]].
