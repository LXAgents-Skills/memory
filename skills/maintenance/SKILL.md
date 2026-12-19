---
name: maintenance
description: What every task that changes a repository does to its agent docs: read them at the start, update the affected files while working, and write the history entry and state before reporting done. Use this skill in EVERY session that changes a repository's code, configuration, dependencies, structure, tests, docs, or tooling, even when the user never mentions agent docs.
---

# Agents Memory: Maintenance During Every Task

"This repository" means the single repository whose `AGENTS.md` and `.agents/` you are writing; with several in scope, apply every rule to each one separately.

## 9. Continuous Maintenance During Every Task (Repository State and History)

Whenever you work in a repository, keep its `.agents/**` current as part of the task, not as an afterthought. When the task touches several repositories, follow 9.1 to 9.3 separately in each repository you change.

### 9.1 At the start of a task

1. Identify the repositories in scope. Then, for each repository you will change, do the following steps.
2. Read `AGENTS.md`.
3. Read `.agents/state/project-status.md`, `.agents/state/open-work.md`, and `.agents/state/known-issues.md`.
4. Read the domain docs and skills that cover the area you will change. Find them through `AGENTS.md`, through `related` links, or by searching `source-paths` for the paths you will touch.
5. If `AGENTS.md` or `.agents/` does not exist, create them from the repository's evidence first (`AGENTS.md`, then `.agents/` state, history, decisions, and the maintenance skill), or alongside the task if the task is small.

### 9.2 While working

Update the affected files as soon as a change makes them inaccurate:

| If you... | Then update... |
|-----------|----------------|
| Add, move, rename, or delete a directory or module | The relevant domain docs, the Repository Map in `AGENTS.md`, and `source-paths` |
| Change behavior, rules, or interfaces of a module | That module's domain doc |
| Add or change a command, script, or workflow | The owning skill (create one if the workflow is new and repeatable) |
| Add, upgrade, or remove a dependency or runtime | Versions and Environment in `project-status.md`, and the tech stack line in `AGENTS.md` if it is a major one |
| Start something you will not finish in this task | `open-work.md` |
| Finish an open work item | Remove it from `open-work.md` |
| Discover or introduce a bug or limitation | `known-issues.md` |
| Fix a known issue | Remove it from `known-issues.md` |
| Make a significant technical choice | A new decision record and `decisions-index.md` |
| Run builds or tests | Build and Test Health in `project-status.md` |
| Create, rename, or remove any `.agents/` file | `AGENTS.md` links, the relevant overview file, and every wikilink to it |

### 9.3 At the end of a task (required before reporting completion)

1. Write a history entry in `.agents/history/{YYYY}/{MM}/{YYYY-MM-DD}-{slug}.md` describing the change set. Skip this only if the task changed nothing in the repository.
2. Add the entry to the top of `.agents/history/history-index.md`.
3. Update `.agents/state/project-status.md`: the snapshot, capabilities, health, and the Last Change link.
4. Update the `updated` date on every file whose content you changed or re-verified.
5. Check every file you created or changed: frontmatter valid, links resolve, no secrets, no external MCP, plugin, or skill content, and every statement evidenced in the repository.
6. If several repositories changed, repeat steps 1 to 5 in each one, so that every changed repository has its own history entry and updated state.
