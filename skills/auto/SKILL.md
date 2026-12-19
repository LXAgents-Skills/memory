---
name: auto
description: The index of every skill in the lxagents-memory plugin - title, id, description, trigger and untrigger - read at the start of every session so each skill is read only when its trigger is true and its untrigger is false. Use this skill at the start of every session, before choosing which skill to read, and whenever a skill in this plugin is added, renamed, redescribed or removed.
---

# Auto

This plugin keeps `AGENTS.md` and `.agents/` current in every repository. It is active in every session that reads, plans, changes, reviews, or answers questions about a repository.

Every skill in this plugin stands alone and never names another. This index is the one place
that lists them together. Read a skill from where it is installed when its trigger is true
and its untrigger is false, and never copy its content anywhere.

## Standing rules

- Always keep `AGENTS.md` and `.agents/**` current: update them in the same task as any change to code, configuration, dependencies, structure, tests, docs, or tooling, before reporting it done.
- Never write the content of an MCP server, plugin, or skill into a repository.
- Order: scope when a session starts in one or more repositories; maintenance for every task that changes a repository; verification before reporting a task that changed agent files.

## Skills

### Agents Memory

- **Id:** `lxagents-memory:agents-memory`
- **Description:** Global agent memory for any software repository, in any language or framework. Creates, updates, and continuously maintains AGENTS.md and the repository's .agents/ docs, skills, state, history, and decisions. Use this skill in EVERY session that reads, plans, changes, reviews, or answers questions about a repository, even when the user never mentions AGENTS.md, docs, memory, or agents. Read the repository's agent docs before the work, and update them before reporting any task that changed the repository as complete. Also use it for bootstrap or audit runs of agent docs, and whenever a rule about where agent files go, how they are named, or how they link is needed. It holds the standing and core rules.
- **Trigger:** Every session that reads, plans, changes, reviews, or answers questions about a repository, and bootstrap or audit runs of agent docs.
- **Untrigger:** The session touches no repository.

### Bootstrap

- **Id:** `lxagents-memory:bootstrap`
- **Description:** The bootstrap or audit run that creates or refreshes a repository's AGENTS.md and .agents/ from evidence, with the content-discovery checklist. Use this skill when a repository in scope has no AGENTS.md or .agents/, when asked to create, refresh, or audit agent docs, or when you need evidence for a statement in them.
- **Trigger:** A repository in scope has no `AGENTS.md` or `.agents/`, or you are asked to create, refresh, or audit them, or you need evidence for a statement in them.
- **Untrigger:** The repository already has compliant agent docs and the task is not to refresh or audit them.

### Frontmatter

- **Id:** `lxagents-memory:frontmatter`
- **Description:** The YAML frontmatter every AGENTS.md and .agents/ file starts with: required and optional keys, type tags, and YAML rules. Use this skill whenever you create an AGENTS.md or .agents/ file or edit its frontmatter, even when the user never mentions agent docs.
- **Trigger:** You create an `AGENTS.md` or `.agents/` file, or edit its frontmatter.
- **Untrigger:** You do not create or edit an agent file's frontmatter.

### Layout

- **Id:** `lxagents-memory:layout`
- **Description:** Where every agent file goes: the .agents/ directory layout, reserved and domain folders, subfolder and file-naming rules, and which single file owns each kind of information. Use this skill whenever you create, move, rename, or place an AGENTS.md or .agents/ file, or decide where a fact belongs, even when the user never mentions agent docs.
- **Trigger:** You create, move, rename, or place an `AGENTS.md` or `.agents/` file, or decide where a fact belongs.
- **Untrigger:** No agent file is created, moved, renamed, or placed.

### Maintenance

- **Id:** `lxagents-memory:maintenance`
- **Description:** What every task that changes a repository does to its agent docs: read them at the start, update the affected files while working, and write the history entry and state before reporting done. Use this skill in EVERY session that changes a repository's code, configuration, dependencies, structure, tests, docs, or tooling, even when the user never mentions agent docs.
- **Trigger:** Every task that changes a repository's code, configuration, dependencies, structure, tests, docs, or tooling.
- **Untrigger:** The task changes nothing in the repository.

### Scope

- **Id:** `lxagents-memory:scope`
- **Description:** Which repositories an agent-docs task covers and how they stay isolated: finding repository roots; single, multiple, nested and monorepo cases; and tasks that span repositories. Use this skill at the start of every session that reads, plans, changes, or reviews one or more repositories, before writing any AGENTS.md or .agents/ file, even when the user never mentions agent docs.
- **Trigger:** A session starts working in one or more repositories, before any agent file is written.
- **Untrigger:** The repositories in scope are already identified and isolated for this task.

### Templates

- **Id:** `lxagents-memory:templates`
- **Description:** Starting structures for AGENTS.md, domain docs, repository skills, state files, history entries and indexes, decisions, and the maintenance skill. Use this skill whenever you create one of those files, including the state and history updates every repository-changing task writes, even when the user never mentions agent docs.
- **Trigger:** You create `AGENTS.md`, a domain doc, a repository skill, a state file, a history entry, a decision, or the maintenance skill.
- **Untrigger:** You edit an existing agent file without creating one of those files.

### Verification

- **Id:** `lxagents-memory:verification`
- **Description:** The verification checklist and the prohibited list for agent docs. Use this skill before reporting complete any task that created or changed an AGENTS.md or .agents/ file, and at the end of every bootstrap or audit run, even when the user never mentions agent docs.
- **Trigger:** Before reporting complete any task that created or changed an `AGENTS.md` or `.agents/` file, and at the end of every bootstrap or audit run.
- **Untrigger:** No agent file was created or changed.

### Writing Format

- **Id:** `lxagents-memory:writing-format`
- **Description:** The Markdown syntax for agent files - wikilinks, block IDs, embeds, callouts, tags, diagrams, tables - kept readable as raw text. Use this skill whenever you write or edit the body of an AGENTS.md or .agents/ file, even when the user never mentions agent docs.
- **Trigger:** You write or edit the body of an `AGENTS.md` or `.agents/` file.
- **Untrigger:** You only edit frontmatter or move files, without changing a body.
