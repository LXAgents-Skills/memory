# 6. File Templates

Section 6 of the agents-memory instruction. Read it before creating `AGENTS.md` or any `.agents/**` file.

## Contents

- 6.1 `AGENTS.md` (repository root)
- 6.2 Domain doc
- 6.3 Skill
- 6.4 State files
- 6.5 History entry and history index
- 6.6 Decision record and decisions index
- 6.7 The maintenance skill

Use these as starting structures. Omit sections that do not apply. Add sections only when they serve the file's single responsibility. Placeholders are in `{braces}`.

## 6.1 `AGENTS.md` (repository root)

```markdown
---
name: Agent Entry File
description: Entry point for AI agents working in {repository name}. Summarizes the repository and links to detailed docs, skills, current state, and history.
tags:
  - agents/entry
updated: {YYYY-MM-DD}
---

# Agent Entry File

> [!info] Audience
> This file and everything under `.agents/` are written for AI agents working in this repository. Human-facing documentation lives in {e.g., `README.md` and `docs/`}.

{Two to four sentences: what this repository is, what it does, and who or what uses it.}

## Tech Stack

- {Language and version, e.g., TypeScript 5.x on Node 20, from `package.json` and `.nvmrc`}
- {Framework(s), database, key infrastructure, one line each}

## Repository Map

| Path | Purpose |
|------|---------|
| `{dir}/` | {one-line purpose} |

## Key Boundaries

- {One line per critical architectural boundary or invariant, linking to the doc that owns the detail.}

## External Integrations

- {Only if this repository integrates with other repositories or services: one line each, naming the other repository or service in plain text, and linking to the `.agents/` doc in this repository that owns the integration detail.}

## Documentation

- [{Doc Title}](.agents/{folder}/{file-name}.md): {one-line purpose}

## Skills

- [{Skill Title}](.agents/skills/{skill-name}/SKILL.md): {when to use it}

## State and History

- [Project Status](.agents/state/project-status.md): current state of the repository
- [Open Work](.agents/state/open-work.md): in-progress and planned work
- [Known Issues](.agents/state/known-issues.md): known bugs and limitations
- [History Index](.agents/history/history-index.md): chronological record of changes
- [Decisions Index](.agents/decisions/decisions-index.md): significant technical decisions

## Working Rules

- Before starting a task, read Project Status and Open Work.
- After changing the repository, update the affected `.agents/` files and add a history entry, as described in [Maintain Agent Docs](.agents/skills/maintain-agent-docs/SKILL.md).
- Never write the content of MCP servers, plugins, or external skills into this repository.
```

Keep `AGENTS.md` under about 150 lines. Group the Documentation and Skills lists with `###` subheadings by folder when they get long.

The Working Rules section is the hook that keeps agent docs current for every agent that reads `AGENTS.md`, including agents that never load this skill. Keep it in every `AGENTS.md`.

## 6.2 Domain doc: `.agents/{folder}/.../{file-name}.md`

```markdown
---
name: {Domain or Topic Title}
description: {What this area of the repository is and what this file covers.}
tags:
  - agents/domain
  - area/{area}
related:
  - "[[{related-file}]]"
source-paths:
  - {src/path/}
updated: {YYYY-MM-DD}
---

# {Domain or Topic Title}

{One or two sentences summarizing the area.}

## Responsibilities

{What this part of the repository owns and what it does not.}

## Structure

| Path | Role |
|------|------|
| `{path}` | {role} |

## Key Concepts

{Domain terms, main types, data shapes, with file references.}

## Flow

{Optional Mermaid diagram plus a one-sentence summary.}

## Rules and Invariants

- {Rule specific to this area.} ^{block-id}

> [!warning] {Common pitfall}
> {What breaks and why, with file references.}

## Related

- [[{other-file}|{Other Title}]]: {why it is related}
```

## 6.3 Skill: `.agents/skills/{skill-name}/SKILL.md`

The full shape is the `repository-skills` skill's (plugin `lxagents-shared-instruction`); read it when it is installed. This template is the minimum.

````markdown
---
name: {skill-name, the folder name, e.g., create-database-migration}
description: {What the procedure accomplishes in this repository}. Use it only when {who or what names it}.
metadata:
  tags: agents/skill area/{area}
  updated: "{YYYY-MM-DD}"
---

# {Skill Title}

{One sentence: the outcome of this procedure.}

## When to Use

- {Trigger or situation in this repository.}

## Prerequisites

- {Required tools, versions, env vars by name, services running. Each one taken from repository files.}

## Steps

1. {Action.}
   ```bash
   {exact command taken from package.json scripts, Makefile, CI config, or other repository files}
   ```
2. {Action, with the file to edit: `{path}`.}

## Verification

- {How to confirm success: command, expected output, test to run.}

## Troubleshooting

> [!failure] {Symptom}
> {Cause in this repository and the fix.}

## Related

- [[{doc}|{Title}]], or [{Skill Title}](../{other-skill}/SKILL.md) for another repository skill
````

Skill rules: every command must exist in the repository (scripts, Makefile targets, CI steps, documented CLI usage) or be the standard invocation of a tool the repository actually uses. Never invent flags or scripts. A skill describes one procedure, in one folder, and only a procedure that cannot run unchanged in another repository. Split multi-workflow skills. A repository skill is never a copy of an external skill, plugin command, or MCP tool (Section 0.2).

## 6.4 State files: `.agents/state/`

**`.agents/state/project-status.md`**: a snapshot of what the repository is right now.

```markdown
---
name: Project Status
description: Current state of the repository, including implemented capabilities, build and test health, and maturity, as last verified.
tags:
  - agents/state
updated: {YYYY-MM-DD}
---

# Project Status

> [!abstract] Snapshot
> {One to three sentences on where the repository stands today.}

## Implemented Capabilities

- {Capability}: {status, e.g., complete, partial, behind a flag}, see [[{doc}]]

## Build and Test Health

| Check | Command | Last Result | Verified |
|-------|---------|-------------|----------|
| {Tests} | `{command}` | {pass, fail, not run} | {YYYY-MM-DD} |

## Versions and Environment

- {Runtime and key dependency versions, with the file that pins each one.}

## Last Change

- [[{latest-history-entry}|{Title}]]
```

**`.agents/state/open-work.md`**: in-progress and planned work evidenced in the repository (TODO or FIXME markers, failing tests, incomplete features, issue references in code) or explicitly decided during a task.

```markdown
---
name: Open Work
description: Work that is in progress or planned for this repository, with the evidence for each item.
tags:
  - agents/state
updated: {YYYY-MM-DD}
---

# Open Work

## In Progress

- [ ] {Item}: {current status}, evidence: `{path}` or [[{history-entry}]]

## Planned

- [ ] {Item}: evidence: {where this is recorded in the repository}
```

When an item is finished, remove it from this file and record the completion in a history entry. Do not keep completed items here.

**`.agents/state/known-issues.md`**: current known bugs, limitations, and technical debt.

```markdown
---
name: Known Issues
description: Known bugs, limitations, and technical debt currently present in the repository.
tags:
  - agents/state
updated: {YYYY-MM-DD}
---

# Known Issues

## {Short Issue Title} ^{issue-id}

- **Where:** `{path}`
- **Symptom:** {what happens}
- **Workaround:** {if any}
- **Evidence:** {test, comment, or history entry}
```

When an issue is fixed, remove it here and record the fix in a history entry.

## 6.5 History: `.agents/history/`

**Entry: `.agents/history/{YYYY}/{MM}/{YYYY-MM-DD}-{slug}.md`**: one file per completed change set or task.

```markdown
---
name: {YYYY-MM-DD} {Short Title of the Change}
description: {One sentence describing what changed and why.}
tags:
  - agents/history
  - area/{area}
date: {YYYY-MM-DD}
related:
  - "[[{affected-doc}]]"
---

# {YYYY-MM-DD} {Short Title of the Change}

## Summary

{Two to four sentences: the goal and the outcome.}

## Changes

- `{path}`: {what changed}

## Verification

- `{command}`: {result}

## Agent Docs Updated

- [[{file}]]: {what was updated}

## Follow-ups

- [ ] {Remaining work at the time, also added to [[open-work]]}
```

**Index: `.agents/history/history-index.md`**: one line per entry, newest first, nothing else.

```markdown
---
name: History Index
description: Reverse-chronological index of all change records for this repository.
tags:
  - agents/history
updated: {YYYY-MM-DD}
---

# History Index

## {YYYY}

- {YYYY-MM-DD}: [[{YYYY-MM-DD}-{slug}|{Short Title}]]
```

History rules:

- History is **append-only**. Never delete or rewrite past entries, except to fix a factual error or a broken link.
- Write one entry per completed task that changed the repository. If the same date and topic come up again, use a different, more specific slug.
- Do not write entries for tasks that changed nothing (for example, answering a question without editing files).
- Record only what actually happened in this repository. No conversation transcripts, no personal data, no work from other repositories.
- If the year or month folder does not exist, create it.

## 6.6 Decisions: `.agents/decisions/`

**Record: `.agents/decisions/{NNNN}-{slug}.md`**

```markdown
---
name: {NNNN} {Decision Title}
description: {One sentence stating the decision.}
tags:
  - agents/decision
date: {YYYY-MM-DD}
status: accepted
related:
  - "[[{affected-doc}]]"
---

# {NNNN} {Decision Title}

## Context

{The problem or constraint in this repository.}

## Decision

{What was decided.}

## Consequences

{Effects on the codebase: what becomes easier, harder, or required.}

## Evidence

- `{path}` or [[{history-entry}]]
```

**Index: `.agents/decisions/decisions-index.md`**: one line per decision with its status, in numeric order.

Decision rules: record a decision only when it is evidenced in the repository (an existing architecture document, a commit, a code comment, a clear structural choice) or made during the current task. To change a decision, write a new record and set the old one's `status` to `superseded`, with a link to the new record. Number records sequentially and never reuse a number.

## 6.7 The maintenance skill: `.agents/skills/maintain-agent-docs/SKILL.md`

Always create this skill. It is the single authoritative place inside the repository that tells future agents how this repository's agent docs are organized and kept current, so they can maintain them without this instruction. It must contain only this repository's conventions, stated briefly:

- a statement that `AGENTS.md` and all of `.agents/**` are written for AI agents, and where human-facing documentation lives in this repository;
- a statement that these docs cover only this repository, and that integrations with other repositories are documented only at the contract level, without links into those repositories;
- a statement that agents update `AGENTS.md` and `.agents/**` in every task that changes the repository, and never write MCP, plugin, or external skill content into it;
- the folder map actually used in this repository (domain folders, reserved folders);
- the naming rules (kebab-case, unique file names, history and decision naming);
- the link rule (wikilinks by file name inside `.agents/`, relative Markdown links in `AGENTS.md`);
- the required frontmatter keys and type tags;
- the per-task update procedure from Section 9, written as numbered steps.

Do not copy the full syntax reference from Section 5 into it, or any other part of this instruction (Section 0.2). Do not add generic advice.
