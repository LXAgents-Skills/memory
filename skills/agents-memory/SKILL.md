---
name: agents-memory
description: Global agent memory for any software repository, in any language or framework. Creates, updates, and continuously maintains AGENTS.md and the repository's .agents/ docs, skills, state, history, and decisions. Use this skill in EVERY session that reads, plans, changes, reviews, or answers questions about a repository, even when the user never mentions AGENTS.md, docs, memory, or agents. Read the repository's agent docs before the work, and update them before reporting any task that changed the repository as complete. Also use it for bootstrap or audit runs of agent docs, and whenever a rule about where agent files go, how they are named, or how they link is needed.
---

# INSTRUCTION: Create, Update, and Continuously Maintain `AGENTS.md`, Modular Agent Docs, Repository Skills, and Repository State & History

You may be working inside one software repository or several repositories at once. For **each** repository, create or update `AGENTS.md` at that repository's root as the primary entry point for AI agents working in it. Also create or update that repository's modular agent documentation, per-repository skills, current repository state, and repository history under its own `.agents/` directory. Section 1 defines how to identify repositories and keep them isolated.

Throughout this instruction, "this repository" and "the repository" mean **the single repository whose `AGENTS.md` and `.agents/` you are currently writing**. When several repositories are in scope, apply every rule to each repository separately.

**Audience:** `AGENTS.md` and every file under `.agents/**` are written **for AI agents**, not for human readers. They are operational context that an agent loads before working in the repository. Human-facing documentation (such as `README` files, `docs/`, and user guides) stays where it is and is not replaced by these files.

This instruction applies in two situations:

1. **Bootstrap or audit run:** When you are asked to create or refresh the agent documentation, follow the full Execution Workflow (Section 10).
2. **Every other task in this repository:** When you change the repository in any way (code, configuration, dependencies, structure, tests, docs, tooling), you must also keep `.agents/**` and, if needed, `AGENTS.md` up to date while you work, following Section 9. A task is not complete until its state and history updates are written.

If a target file already exists and already conforms to this instruction, keep it as is. Only create a file when it is missing, and only update a file when it does not match these rules or when the repository has changed in a way that makes it inaccurate.

This instruction is language- and framework-agnostic. It applies the same way to every kind of repository: application code, libraries, infrastructure, documentation, data, or configuration.

### Reference files

Three sections are kept in separate files so this one stays short. Read each when the step you are on needs it:

| Section | File | Read it when |
|---------|------|--------------|
| 5. Writing Format | [references/writing-format.md](references/writing-format.md) | You write or edit any agent file: links, block IDs, embeds, callouts, tags, diagrams, tables. |
| 6. File Templates | [references/file-templates.md](references/file-templates.md) | You create `AGENTS.md`, a domain doc, a skill, a state file, a history entry, a decision, or the maintenance skill. |
| 8. Content Discovery | [references/content-discovery.md](references/content-discovery.md) | You run a bootstrap or audit (Section 10), or need evidence for a statement. |

---

## 0. Standing Rules (Always Active)

These two rules apply to every task in every repository, from the first message, whether or not the user mentions them. They are not limited to bootstrap or audit runs.

### 0.1 Always keep `AGENTS.md` and `.agents/**` current

Agents must always update `AGENTS.md` and `.agents/**` as they work. Every task that changes a repository also updates the agent files that the change makes inaccurate, in the same task and before the task is reported complete (Section 9). This covers changes to code, configuration, dependencies, structure, tests, documentation, and tooling, and it holds even when the user asked only for the change itself and never mentioned agent docs.

Why: the next agent starts from these files with no memory of this session. If they are stale, it acts on wrong facts. An agent doc that is out of date is a defect, the same as a failing test.

If the repository has no `AGENTS.md` or `.agents/` yet, create them (Section 10), alongside the task when the task is small.

### 0.2 Never write MCP, plugin, or skill content into a repository (STRICT)

Agents must not write the content of MCP servers, plugins, or skills (including this skill) into a repository. Content that reaches you from an MCP server's tools or resources, an installed plugin, or an installed skill is operating instruction for you, not repository content. Follow it while you work, and do only what it directs you to do. Do not copy, paraphrase, summarize, excerpt, or vendor it into `AGENTS.md`, `.agents/**`, or any other file in the repository.

Why: some of that content is private and must not be published with the repository, and any of it may be changed, moved, or deleted at any time. A copy leaks the private parts and silently drifts from the original, and the next agent then obeys an outdated rule instead of the live one.

What this means in practice:

- `.agents/skills/` holds procedures for **this repository only**, one skill folder each at `.agents/skills/{skill-name}/SKILL.md`, written from this repository's own evidence (Section 2, rule 6). A procedure that could run unchanged in another repository does not belong there. It never holds a copy of an external skill, plugin command, or MCP tool.
- `.agents/skills/maintain-agent-docs/SKILL.md` (Section 6.7) states this repository's own conventions briefly. It does not reproduce this instruction.
- Do not record an external MCP server, plugin, or skill's instructions, prompts, tool lists, or configuration as repository facts. If the repository's own code integrates with an external service, document that integration at the contract level only (Section 1.2), from the repository's own files.
- Do not add MCP, plugin, or skill registration files or settings to a repository unless the user explicitly asks for that change in that repository.
- **The one exception:** when the repository you are working in is itself the source of an MCP server, plugin, or skill (its product is that content), editing that content is the task. Its own `AGENTS.md` and `.agents/**` still describe only its structure and workflows, never the content of other MCP servers, plugins, or skills.

---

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
- File name uniqueness (Section 3.5) applies within one repository's `.agents/`. Different repositories may use the same file names.

### 1.3 Tasks that span multiple repositories

When one task changes several repositories:

1. Treat each repository as a separate unit of documentation work. Apply Sections 9.1 to 9.3 in **each** affected repository.
2. Write a separate history entry in each repository that changed. Each entry lists only that repository's changes. It may name the other repositories involved as plain text (for example, "Part of a coordinated change with `web-client`"), without links and without describing their changes.
3. Update each repository's state, docs, and skills independently. Do not create a shared or combined `AGENTS.md` or `.agents/`.
4. If a cross-repository decision affects several repositories, record a decision in each affected repository, written from that repository's point of view.
5. When reporting completion, list the agent files created or updated, grouped by repository.

---

## 2. Core Rules

1. **Written for agents:** All content in `AGENTS.md` and `.agents/**` is written for AI agents to read and act on. Optimize for agent use:
   - Be precise, explicit, and unambiguous. Prefer exact paths, exact commands, and exact names over descriptions.
   - Write rules as direct instructions ("Do X", "Never do Y"). Write facts as short statements.
   - State constraints, invariants, and failure modes clearly, because an agent will act on them literally.
   - Leave out marketing text, onboarding prose, motivational content, and explanations aimed at human newcomers.
   - Do not move or duplicate human-facing documentation into `.agents/`. Where it holds relevant facts, reference it by path (for example, "Release policy: `docs/releasing.md`") rather than copying it.
2. **Repository scope only (STRICT):** `AGENTS.md` and every file under `.agents/` must describe only this repository: its contents, structure, architecture, conventions, workflows, commands, current state, and progress history. Never include:
   - generic programming advice, general tutorials, or best practices that are not specific to this codebase;
   - instructions about other repositories, other projects, or external systems except where this repository directly integrates with them (and then only what this repository does with them);
   - personal information about users, chat transcripts, or conversation summaries;
   - anything about the tools used to view or edit these docs;
   - the content of MCP servers, plugins, or skills that are not this repository's own product (Section 0.2);
   - speculation, guesses, or planned features that are not evidenced in the repository or explicitly decided during the current task.
3. **Evidence-based content only:** Every statement must be verifiable from the repository itself (source files, configuration, manifests, scripts, lockfiles, CI definitions, existing docs, version control history) or from work you actually performed in the current task. Never invent commands, file paths, environment variables, versions, owners, or dates. If something cannot be determined, leave it out rather than guessing.
4. **Summary-only entry point:** `AGENTS.md` is a concise overview and index: what the repository is, its key architectural boundaries, a short repository map, and navigation links to detailed docs, skills, state, and history. Do not put deep implementation details, long examples, or full procedures in `AGENTS.md`.
5. **Detailed sub-docs:** All detailed instructions, rules, and domain specifics go in `.agents/{folder}/{file-name}.md`, nested in subfolders where useful (`.agents/{folder}/{folder}/{file-name}.md`, and deeper if needed). Folders mirror the repository's structure or its logical domains.
6. **Per-repository skills:** Repository-specific procedures are real skill folders, one procedure each, at `.agents/skills/{skill-name}/SKILL.md`, with no group folders in between. The skill shape (frontmatter, sections, how they are named and loaded) is the `repository-skills` skill's (plugin `lxagents-shared-instruction`); the minimum is in Section 6.3. They are read only when `AGENTS.md`, another agent doc, or the user names them, and are never registered with a client. They are written from this repository's evidence, never copied from an external skill (Section 0.2).
7. **Repository state and history:** The current state of the repository goes in `.agents/state/`. The chronological record of changes goes in `.agents/history/`. Significant technical decisions go in `.agents/decisions/`. These are maintained continuously (Section 9).
8. **Single Responsibility Principle (SRP):** Every file (`AGENTS.md`, every doc, every skill, every state file, every history entry, every decision record) covers exactly one clearly defined concern, module, skill, snapshot, change set, or decision. If a file starts covering two concerns, split it.
9. **No duplication:** State each fact, rule, command, or explanation once, in the single file that owns it. Everywhere else, link to that file. `AGENTS.md` summarizes and links. It does not repeat detail. State files describe the present and never narrate the past. History entries describe what changed and never claim to be the current state.
10. **Raw-text readability:** Every file must be fully understandable when read as plain text by an agent that does not render Markdown. Do not depend on rendering-only features for meaning. Use rendering features (callouts, embeds, highlights) only to add emphasis or structure to content that is already clear as text.
11. **No secrets:** Never write secrets, tokens, passwords, private keys, connection strings with credentials, or personal data into any file. Refer to secrets only by variable name and where they are configured (for example: "`DATABASE_URL`, read in `src/config/env.ts`").
12. **Create-or-update-only:** Do not delete or rewrite compliant files unnecessarily. Do not delete history entries. Remove or merge a doc file only when it is obsolete (the thing it describes no longer exists) or when it violates SRP or the no-duplication rule. When you remove or rename a file, update every link that pointed to it.
13. **Accuracy over completeness:** A short, correct doc is better than a long, partly wrong one. When the repository changes, fix outdated statements in the same task.
14. **Always maintain (Section 0.1):** Update `AGENTS.md` and `.agents/**` as you work, in every task that changes the repository, not only when asked.
15. **No external MCP, plugin, or skill content (Section 0.2, STRICT):** Never write the content of an MCP server, plugin, or skill into the repository. Follow it; do not store it.

---

## 3. Directory Layout

### 3.1 Overall shape

```text
AGENTS.md                                  # Entry point: summary and index only
.agents/
├── {domain-folder}/                       # Detailed docs, one folder per domain or area
│   ├── {file-name}.md
│   └── {sub-folder}/                      # Optional nesting, any depth when justified
│       └── {file-name}.md
├── skills/                                # Repository-specific procedures, one folder each
│   └── {skill-name}/
│       ├── SKILL.md
│       └── references/                    # Optional: long material SKILL.md points to
├── state/                                 # Current snapshot of the repository
│   ├── project-status.md
│   ├── open-work.md
│   └── known-issues.md
├── history/                               # Append-only change log
│   ├── history-index.md
│   └── {YYYY}/
│       └── {MM}/
│           └── {YYYY-MM-DD}-{slug}.md
├── decisions/                             # One file per significant decision
│   ├── decisions-index.md
│   └── {NNNN}-{slug}.md
└── assets/                                # Optional: diagrams and images used by docs
    └── {folder}/
        └── {file-name}.{ext}
```

### 3.2 Reserved folders

These folder names have fixed meanings directly under `.agents/`. Do not use them for anything else:

| Folder | Responsibility |
|--------|----------------|
| `skills/` | Step-by-step repository procedures (how to do a task here), one `{skill-name}/SKILL.md` folder each. |
| `state/` | The current state of the repository, overwritten as it changes. |
| `history/` | Append-only record of change sets, grouped by year and month. |
| `decisions/` | One record per significant technical decision. |
| `assets/` | Images or diagram files that docs embed. Create only when needed. |

### 3.3 Domain folders

All other folders under `.agents/` are domain folders. Name them after the repository's real structure or logical domains, for example `architecture`, `setup`, `testing`, `deployment`, `data`, `api`, `frontend`, `backend`, `auth`, `payments`, or the names of actual packages or services in a monorepo. Only create a domain folder for something that exists in this repository. Choose the folder set that fits this repository. There is no fixed list.

### 3.4 Subfolder rules

Subfolders are allowed at any depth in domain folders (`.agents/{folder}/{folder}/.../{file-name}.md`) so files can be grouped and no folder gets crowded. `.agents/skills/` is the exception: it holds skill folders only, one level deep. Apply these rules:

- **When to create a subfolder:** when a folder would hold more than about 7–10 files, or when three or more files in a folder share a clear sub-domain (for example, `.agents/backend/api/`, `.agents/backend/jobs/`).
- **When not to:** do not create a subfolder for a single file unless the sub-domain clearly exists in the repository and will grow. Do not nest just for symmetry.
- **Depth:** prefer the shallowest structure that keeps folders readable. Going beyond 3–4 levels must be justified by the repository's own structure (for example, a deep monorepo).
- **Mirror the repository:** when a subfolder corresponds to a real directory or package, use the same name.
- **Moving files:** when reorganizing into subfolders, keep file names unchanged where possible so links keep resolving, and update any links that break.
- **Folder overview files (optional):** a folder with many files or subfolders may have one overview file named `{folder-name}-overview.md` (for example, `.agents/backend/backend-overview.md`) that briefly explains the area and links to its files. It must not repeat their content.

### 3.5 File naming rules

- Use lowercase kebab-case: `request-lifecycle.md`, `run-unit-tests.md`.
- Use the `.md` extension.
- **File names must be unique across all of `.agents/`**, at every depth and in every folder, because internal links resolve by file name (Section 5.2). `SKILL.md` is the one exception: a repository skill is identified by its folder name, which is unique in `.agents/skills/`, and is linked by relative path. If two files would share a name, make the names more specific (`api-error-handling.md` and `worker-error-handling.md`, not two `error-handling.md` files).
- Name files after their single responsibility, not after a vague category (`database-migrations.md`, not `misc.md` or `notes.md`).
- History entries: `{YYYY-MM-DD}-{slug}.md`, stored in `.agents/history/{YYYY}/{MM}/`.
- Decision records: `{NNNN}-{slug}.md` with a zero-padded sequence number (`0001-use-postgresql.md`), stored in `.agents/decisions/`.
- `AGENTS.md` is the only agent file at the repository root and keeps that exact name.

---

## 4. Required Frontmatter

### 4.1 Required keys

Every agent file (`AGENTS.md`, every `.agents/**/*.md`) **must** begin with YAML frontmatter. A repository skill's `SKILL.md` uses skill frontmatter instead (Section 6.3): `name` is its folder name, and `tags` and `updated` go under `metadata`. Every other file's first two keys are required, in this order and format:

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

---

## 5. Writing Format: Markdown Syntax for Agent Files

Agent files use standard Markdown (CommonMark and GitHub Flavored Markdown) plus an extended syntax: wikilinks between `.agents/` files, block IDs, embeds, callouts, tags, comments, highlights, Mermaid diagrams, math, footnotes, task lists, and tables.

**Read [references/writing-format.md](references/writing-format.md) before writing or editing any agent file.** The rules most often needed are:

- Start the body with one `# H1` matching `name`, then a one- or two-sentence summary.
- Put every path, command, environment variable, and config key in inline code.
- Inside `.agents/`, link with wikilinks by file name only: `[[project-status]]`, never by path, `name`, or alias. A repository skill is linked by relative path instead, because every one is `SKILL.md`: `[Run Unit Tests](../skills/run-unit-tests/SKILL.md)`. `AGENTS.md` uses relative Markdown links.
- Escape wikilink pipes inside tables: `[[file-name\|Text]]`.
- Never put essential information only in a comment, embed, highlight, or diagram.

---

## 6. File Templates

Starting structures for `AGENTS.md` (6.1), domain docs (6.2), skills (6.3), state files (6.4), history entries and the history index (6.5), decisions and the decisions index (6.6), and the maintenance skill (6.7) are in **[references/file-templates.md](references/file-templates.md)**. Read it before creating any of those files. Omit sections that do not apply, and add sections only when they serve the file's single responsibility.

Always create `.agents/skills/maintain-agent-docs/SKILL.md` (Section 6.7). It states this repository's own conventions briefly, so future agents can maintain the docs. It must not copy this instruction (Section 0.2).

---

## 7. What Belongs Where

Use this table to choose the single owning file for any piece of information:

| Information | Owner |
|-------------|-------|
| What the repository is, top-level map, links | `AGENTS.md` |
| How a module or domain works, its rules and boundaries | `.agents/{domain}/.../{file}.md` |
| System-wide architecture and how domains connect | `.agents/architecture/{file}.md` (or the repository's equivalent folder) |
| How to perform a task step by step, in this repository only | `.agents/skills/{skill-name}/SKILL.md` |
| What is true right now (capabilities, health, versions) | `.agents/state/project-status.md` |
| What is unfinished or planned | `.agents/state/open-work.md` |
| What is broken or limited | `.agents/state/known-issues.md` |
| What changed, when, and why | `.agents/history/{YYYY}/{MM}/{file}.md` |
| Why an important technical choice was made | `.agents/decisions/{NNNN}-{slug}.md` |
| How agent docs are organized and maintained here | `.agents/skills/maintain-agent-docs/SKILL.md` |
| Instructions from an MCP server, plugin, or external skill | Nowhere in the repository (Section 0.2) |

If information seems to belong in two places, put it in the more specific owner and link to it from the other.

---

## 8. Content Discovery: What to Inspect

Build the docs from evidence: manifests and lockfiles, task runners, configuration, CI/CD, infrastructure, source layout, tests, existing docs, markers in code, and version control history. The full checklist is in **[references/content-discovery.md](references/content-discovery.md)**.

---

## 9. Continuous Maintenance During Every Task (Repository State and History)

Whenever you work in a repository, keep its `.agents/**` current as part of the task, not as an afterthought (Section 0.1). When the task touches several repositories, follow 9.1 to 9.3 separately in each repository you change (see Section 1.3).

### 9.1 At the start of a task

1. Identify the repositories in scope (Section 1.1). Then, for each repository you will change, do the following steps.
2. Read `AGENTS.md`.
3. Read `.agents/state/project-status.md`, `.agents/state/open-work.md`, and `.agents/state/known-issues.md`.
4. Read the domain docs and skills that cover the area you will change. Find them through `AGENTS.md`, through `related` links, or by searching `source-paths` for the paths you will touch.
5. If `AGENTS.md` or `.agents/` does not exist, run the full Execution Workflow (Section 10) first, or alongside the task if the task is small.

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

1. Write a history entry in `.agents/history/{YYYY}/{MM}/{YYYY-MM-DD}-{slug}.md` describing the change set (Section 6.5). Skip this only if the task changed nothing in the repository.
2. Add the entry to the top of `.agents/history/history-index.md`.
3. Update `.agents/state/project-status.md`: the snapshot, capabilities, health, and the Last Change link.
4. Update the `updated` date on every file whose content you changed or re-verified.
5. Run the Verification Checklist (Section 11) on every file you created or changed.
6. If several repositories changed, repeat steps 1 to 5 in each one, so that every changed repository has its own history entry and updated state.

---

## 10. Execution Workflow (Bootstrap or Audit Run)

0. **Determine scope:** Identify the repositories in scope and classify the situation as single, multiple, or nested (Section 1.1). Run steps 1 to 10 for **each** repository separately, from that repository's root. Finish one repository completely, including verification, before starting the next. Never mix content between repositories.
1. **Inspect:** Examine the repository structure and evidence sources (Section 8), the existing `AGENTS.md` if present, existing `.agents/` docs, existing `.agents/skills/` files, and existing `.agents/state/`, `.agents/history/`, and `.agents/decisions/` files.
2. **Map responsibilities:** Identify the distinct domains and modules, the repository-specific workflows, the current state facts, and the decisions with evidence. Assign each to exactly one target file (Section 7), choosing folder and subfolder placement (Section 3) and unique file names. Check the plan for overlap before writing anything.
3. **Domain docs:** For each `.agents/{folder}/.../{file-name}.md`, create it if missing, update it if it exists but does not comply or is inaccurate, or leave it untouched if it complies.
4. **Skills:** For each `.agents/skills/{skill-name}/SKILL.md`, apply the same create, update, or leave rule. Convert any `.agents/skills/{folder}/{file-name}.md` left from the older layout to `.agents/skills/{file-name}/SKILL.md`, updating every link. Always make sure `.agents/skills/maintain-agent-docs/SKILL.md` exists and is accurate (Section 6.7).
5. **State:** Create or update `project-status.md`, `open-work.md`, and `known-issues.md` from current evidence. Run the repository's build or test commands if it is safe and practical to do so, and record the results with today's date. Otherwise record "not run".
6. **Decisions:** Create records only for decisions with clear evidence, plus `decisions-index.md`. If none are evidenced, create only the index with a line stating that no decisions are recorded yet.
7. **History:**
   - If `.agents/history/` does not exist and version control history is available, create one baseline entry, `{YYYY-MM-DD}-repository-baseline.md`, that summarizes major milestones taken only from the commit log and tags (no speculation), dated today.
   - Create an entry for this run, `{YYYY-MM-DD}-initialize-agent-docs.md` or `{YYYY-MM-DD}-update-agent-docs.md`, listing every agent file created or updated.
   - Create or update `history-index.md`.
8. **`AGENTS.md`:** Create it if missing, update it if it does not comply or is inaccurate, or leave it untouched if it complies. Make sure it stays a concise summary and index with working relative links to all relevant `.agents/` docs, skills, state files, and indexes.
9. **Verify:** Run the Verification Checklist (Section 11) across all created or updated files and fix every failure before finishing.
10. **Report:** Briefly list the files you created, updated, and left unchanged, grouped by repository when there is more than one, plus any checklist items you could not satisfy and why.

---

## 11. Verification Checklist

Before finishing any task, confirm every item for each file you created or changed. Fix failures before reporting completion.

**Scope and audience**
- [ ] Every repository in scope was identified. Each repository that was written to has its own `AGENTS.md` and `.agents/` at its own root.
- [ ] No content, links, or history about one repository appear in another repository's agent docs. Integrations are described only at the contract level.
- [ ] No `AGENTS.md` or `.agents/` was created in a workspace folder that is not a repository, or inside a package of a monorepo.
- [ ] All content is written for AI agents: precise, instruction-oriented, with no human onboarding prose. `AGENTS.md` and the maintenance skill both state this audience.
- [ ] No content from an MCP server, plugin, or external skill was written into the repository (Section 0.2).

**Structure and naming**
- [ ] `AGENTS.md` is at the repository root. Every other agent file is under `.agents/`.
- [ ] Every file is at `.agents/{folder}/.../{file-name}.md` or `.agents/skills/{skill-name}/SKILL.md` (plus that skill's own `references/` or `scripts/`), using reserved folders only for their reserved purpose.
- [ ] File names are lowercase kebab-case and **unique across all of `.agents/`**, except `SKILL.md`.
- [ ] No folder is overcrowded (more than about 10 files) without a reason, and no subfolder exists without justification.
- [ ] History entries are in `.agents/history/{YYYY}/{MM}/` and named `{YYYY-MM-DD}-{slug}.md`. Decisions are named `{NNNN}-{slug}.md`.

**Frontmatter**
- [ ] Every file starts on line 1 with valid YAML frontmatter.
- [ ] `name` and `description` are the first two keys, in that order, both human-readable, and neither is a file name.
- [ ] Only the allowed optional keys are used. There is exactly one type tag.
- [ ] Every wikilink inside YAML is quoted. Dates are ISO format and come from the system date.

**Links and syntax**
- [ ] Every wikilink `[[x]]`, `[[x#Heading]]`, and `[[x#^id]]` resolves to an existing file, heading, or block in `.agents/`.
- [ ] No wikilink uses a `name` or alias instead of a file name. Aliases are shown with `[[file-name|Alias]]`.
- [ ] `AGENTS.md` uses only relative Markdown links, and every one resolves.
- [ ] Wikilink pipes inside tables are escaped as `\|`. Each table has a blank line before it.
- [ ] Callout types are valid. Tags are valid (no purely numeric tags, no spaces).
- [ ] No essential information is only in a comment, embed, highlight, or diagram.

**Content**
- [ ] Each file has one responsibility (SRP).
- [ ] No fact, rule, or command is stated in more than one file. Duplicates are replaced with links.
- [ ] Every statement is supported by repository evidence or work done in this task. No invented commands, paths, versions, or dates.
- [ ] Nothing generic, external, personal, or about other repositories is included.
- [ ] No secrets or credentials are present.
- [ ] `AGENTS.md` is a concise summary and index, under about 150 lines.
- [ ] State files reflect the present. History entries reflect what changed. Completed open work and fixed issues have been removed from the state files.
- [ ] If the repository changed in this task, a history entry exists, is listed in `history-index.md`, and `project-status.md` links to it.

Helpful checks (adapt to the environment, and run them from each repository's root, once per repository):

```bash
# Duplicate file names anywhere under .agents/ (must print nothing)
find .agents -name '*.md' -exec basename {} \; | sort | uniq -d

# Files missing frontmatter on line 1 (must print nothing)
for f in AGENTS.md $(find .agents -name '*.md'); do head -n1 "$f" | grep -qx -- '---' || echo "$f"; done

# List every wikilink target, to compare against existing file names
grep -rhoE '\[\[[^]|#]+' .agents | sed 's/\[\[//' | sort -u
```

---

## 12. Prohibited

- Putting detailed procedures, long examples, or deep implementation details in `AGENTS.md`.
- Writing any content that is not about this repository's own contents, conventions, workflows, state, or progress.
- Inventing commands, paths, environment variables, versions, decisions, history, or dates.
- Duplicating content across files instead of linking to the owner.
- Mixing multiple responsibilities in one file.
- Using non-unique file names under `.agents/`, or wikilinks that use titles or aliases instead of file names.
- Unquoted wikilinks in YAML, or purely numeric tags.
- Deleting or rewriting history entries (except to fix factual errors or broken links).
- Leaving completed work in `open-work.md` or fixed issues in `known-issues.md`.
- Reporting a task as complete without the required state and history updates.
- Finishing a task that changed the repository without updating the `AGENTS.md` and `.agents/**` files it made inaccurate.
- Writing secrets, credentials, or personal data anywhere.
- Writing the content of an MCP server, plugin, or skill (instructions, prompts, tool lists, configuration) into a repository that is not that content's own source, or adding MCP, plugin, or skill registration to a repository without the user's explicit request.
- Using dynamic or rendering-only blocks (such as embedded search queries) whose meaning cannot be read from raw text.
- Writing content aimed at human readers (onboarding prose, marketing, tutorials) in `AGENTS.md` or `.agents/**`, or moving human-facing documentation into `.agents/`.
- Putting content about one repository into another repository's `AGENTS.md` or `.agents/`, linking across repositories, or describing another repository's internals.
- Creating a combined or shared `AGENTS.md` or `.agents/` for several repositories, or creating one in a workspace folder that is not itself a repository.
- Creating separate `AGENTS.md` files or `.agents/` directories inside packages of a monorepo.
