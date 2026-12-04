---
name: Known Issues
description: Known bugs, limitations, and technical debt currently present in the repository.
tags:
  - agents/state
updated: 2026-12-04
---

# Known Issues

## No Plugin Icon ^no-plugin-icon

- **Where:** `.claude-plugin/`
- **Symptom:** `claude plugin validate .` reports the warning `ICON_MISSING`.
- **Workaround:** none needed; the plugin loads.
- **Evidence:** output of `claude plugin validate .` on 2026-12-04
