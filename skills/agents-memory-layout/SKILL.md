---
name: agents-memory-layout
description: Where every agent file goes: the .agents/ directory layout, reserved and domain folders, subfolder and file-naming rules, and which single file owns each kind of information. Use this skill whenever you create, move, rename, or place an AGENTS.md or .agents/ file, or decide where a fact belongs, even when the user never mentions agent docs.
---

# Agents Memory: Directory Layout

Part of the `agents-memory` skill set: the `agents-memory` skill holds the standing rules and the core rules, and routes to this skill. "This repository" means the single repository whose `AGENTS.md` and `.agents/` you are writing; with several in scope, apply every rule to each one separately.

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
- **File names must be unique across all of `.agents/`**, at every depth and in every folder, because internal links resolve by file name (Section 5.2 of the `agents-memory-writing-format` skill). `SKILL.md` is the one exception: a repository skill is identified by its folder name, which is unique in `.agents/skills/`, and is linked by relative path. If two files would share a name, make the names more specific (`api-error-handling.md` and `worker-error-handling.md`, not two `error-handling.md` files).
- Name files after their single responsibility, not after a vague category (`database-migrations.md`, not `misc.md` or `notes.md`).
- History entries: `{YYYY-MM-DD}-{slug}.md`, stored in `.agents/history/{YYYY}/{MM}/`.
- Decision records: `{NNNN}-{slug}.md` with a zero-padded sequence number (`0001-use-postgresql.md`), stored in `.agents/decisions/`.
- `AGENTS.md` is the only agent file at the repository root and keeps that exact name.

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
| Instructions from an MCP server, plugin, or external skill | Nowhere in the repository (Section 0.2 of the `agents-memory` skill) |

If information seems to belong in two places, put it in the more specific owner and link to it from the other.
