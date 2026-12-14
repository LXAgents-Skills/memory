---
name: agents-memory-frontmatter
description: The YAML frontmatter every AGENTS.md and .agents/ file starts with: required and optional keys, type tags, and YAML rules. Use this skill whenever you create an AGENTS.md or .agents/ file or edit its frontmatter, even when the user never mentions agent docs.
---

# Agents Memory: Frontmatter

Part of the `agents-memory` skill set: the `agents-memory` skill holds the standing rules and the core rules, and routes to this skill. "This repository" means the single repository whose `AGENTS.md` and `.agents/` you are writing; with several in scope, apply every rule to each one separately.

## 4. Required Frontmatter

### 4.1 Required keys

Every agent file (`AGENTS.md`, every `.agents/**/*.md`) **must** begin with YAML frontmatter. A repository skill's `SKILL.md` uses skill frontmatter instead (Section 6.3 of the `agents-memory-templates` skill): `name` is its folder name, and `tags` and `updated` go under `metadata`. Every other file's first two keys are required, in this order and format:

```yaml
---
name: {Human-readable title, not a file name, e.g., Agent Entry File}
description: {Clear, human-readable summary of this file's single responsibility or skill, not a file name}
---
```

- `name`: a human-readable title in Title Case, such as `Payment Webhook Handling`. Never a file name or slug (`payment-webhooks.md` is wrong).
- `description`: one or two plain sentences stating the file's single responsibility, and for skills, when to use it. Never a file name.

### 4.2 Optional keys

After `name` and `description`, you may add these optional keys when they add value. Use only these keys, with these meanings, for consistency:

| Key | Type | Purpose | Example |
|-----|------|---------|---------|
| `tags` | List | Classify the file (see 4.3). | `tags: [agents/domain, area/payments]` |
| `aliases` | List | Other names this topic goes by, to help search. Links still use the file name. | `aliases: [Webhooks, Stripe Events]` |
| `related` | List | Wikilinks to closely related agent files. Always quoted. | `related: ["[[payment-retries]]"]` |
| `updated` | Date | Last date the content was verified against the repository. | `updated: 2026-01-15` |
| `date` | Date | History entries and decisions only: the date of the change or decision. | `date: 2026-01-15` |
| `status` | Text | Decisions: `proposed`, `accepted`, `superseded`, or `deprecated`. Open work items do not use this key. | `status: accepted` |
| `source-paths` | List | Repository paths this file documents, so you can find affected docs when those paths change. | `source-paths: [src/payments/, config/stripe.ts]` |

### 4.3 Type tags

Give every file exactly one type tag in `tags`:

| Tag | Used for |
|-----|----------|
| `agents/entry` | `AGENTS.md` |
| `agents/overview` | Folder overview files |
| `agents/domain` | Domain docs |
| `agents/skill` | Skills |
| `agents/state` | Files in `.agents/state/` |
| `agents/history` | History entries and the history index |
| `agents/decision` | Decision records and the decisions index |

You may add area tags with nesting, such as `area/payments` or `area/backend/api`, so files about one area can be found together.

### 4.4 YAML rules

- Frontmatter starts on line 1 with `---` and ends with `---`. There must be nothing before it.
- It must be valid YAML. Quote any value that contains `:`, `#`, `[`, `]`, `{`, `}`, or starts with a special character.
- **Always quote wikilinks in YAML:** `related: ["[[other-file]]"]`. An unquoted `[[other-file]]` is read as a nested list, not a link.
- Dates use ISO format: `YYYY-MM-DD`, or `YYYY-MM-DDTHH:MM:SS` when a time is needed. Get the current date from the system (for example, `date +%F`). Never guess it.
- Lists can be inline (`[a, b]`) or block style:
  ```yaml
  tags:
    - agents/domain
    - area/payments
  ```
- Booleans are `true` or `false`. Numbers are unquoted (`rating: 4.5`).
