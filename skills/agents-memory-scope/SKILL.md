---
name: agents-memory-scope
description: Which repositories an agent-docs task covers and how they stay isolated: finding repository roots; single, multiple, nested and monorepo cases; and tasks that span repositories. Use this skill at the start of every session that reads, plans, changes, or reviews one or more repositories, before writing any AGENTS.md or .agents/ file, even when the user never mentions agent docs.
---

# Agents Memory: Repository Scope

Part of the `agents-memory` skill set: the `agents-memory` skill holds the standing rules and the core rules, and routes to this skill. "This repository" means the single repository whose `AGENTS.md` and `.agents/` you are writing; with several in scope, apply every rule to each one separately.

## 1. Working Scope: Single Repository or Multiple Repositories

### 1.1 Identify the repositories in scope

Before doing anything else, determine which repositories you are working with:

1. **Find repository roots.** A repository root is a directory that contains a `.git` directory or a `.git` file (a worktree or submodule). If there is no version control, treat the top-level project directory you were given as one repository.
   ```bash
   # From the working directory: the current repository root, if any
   git rev-parse --show-toplevel 2>/dev/null

   # Repository roots below the working directory (adjust depth as needed)
   find . -maxdepth 4 -name .git -prune -print | sed 's#/\.git$##'
   ```
2. **Classify the situation:**
   - **Single repository:** the working directory is one repository (including a monorepo with many packages). There is one `AGENTS.md` and one `.agents/`.
   - **Multiple repositories:** the working directory is a workspace folder holding several separate repositories, or you were asked to work on several repositories. Each repository gets its own `AGENTS.md` and its own `.agents/`.
   - **Nested repositories:** a repository contains other repositories (git submodules or nested clones). Each nested repository is a separate repository with its own `AGENTS.md` and `.agents/`. The parent repository documents only that the nested repository exists, its path, and how the parent uses it.
3. **Decide which repositories to write to.** Write agent docs only for repositories you were asked to work on or that the current task changes. Do not touch other repositories that happen to be present.
4. **A monorepo is one repository.** Packages, apps, and services inside one repository are domains of that repository. Document them as domain folders inside its single `.agents/` (for example, `.agents/packages/{package}/`). Do not create separate `AGENTS.md` files or `.agents/` directories inside packages.
5. **A workspace folder that is not a repository** (it only contains repositories) gets no `AGENTS.md` and no `.agents/`.

### 1.2 Isolation between repositories (STRICT)

- Each repository's `AGENTS.md` and `.agents/**` describe **only that repository**. Never copy content about one repository into another repository's agent docs.
- **No cross-repository links.** Wikilinks and Markdown links resolve only within the same repository's `.agents/` (and, for `AGENTS.md`, within that repository). Never link to a file in another repository's `.agents/` or source tree.
- **Integration points are allowed, at the contract level only.** When this repository depends on, calls, or is called by another repository, document only what this repository does with it: the other repository's name, how this repository connects to it (package name and version, API endpoint paths, message topics, shared schema paths in this repository, environment variable names), and where in this repository that integration lives. Write it as plain text with inline code, for example: "Consumes the `billing-service` REST API through the client in `src/clients/billing.ts`, base URL from `BILLING_URL`." Do not describe the other repository's internals.
- **History and state are per repository.** A history entry records only the changes made in its own repository. State files describe only their own repository.
- File name uniqueness (Section 3.5 of the `agents-memory-layout` skill) applies within one repository's `.agents/`. Different repositories may use the same file names.

### 1.3 Tasks that span multiple repositories

When one task changes several repositories:

1. Treat each repository as a separate unit of documentation work. Apply Sections 9.1 to 9.3 of the `agents-memory-maintenance` skill in **each** affected repository.
2. Write a separate history entry in each repository that changed. Each entry lists only that repository's changes. It may name the other repositories involved as plain text (for example, "Part of a coordinated change with `web-client`"), without links and without describing their changes.
3. Update each repository's state, docs, and skills independently. Do not create a shared or combined `AGENTS.md` or `.agents/`.
4. If a cross-repository decision affects several repositories, record a decision in each affected repository, written from that repository's point of view.
5. When reporting completion, list the agent files created or updated, grouped by repository.
