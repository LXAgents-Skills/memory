---
name: agents-memory
description: Global agent memory for any software repository, in any language or framework. Creates, updates, and continuously maintains AGENTS.md and the repository's .agents/ docs, skills, state, history, and decisions. Use this skill in EVERY session that reads, plans, changes, reviews, or answers questions about a repository, even when the user never mentions AGENTS.md, docs, memory, or agents. Read the repository's agent docs before the work, and update them before reporting any task that changed the repository as complete. Also use it for bootstrap or audit runs of agent docs, and whenever a rule about where agent files go, how they are named, or how they link is needed. It holds the standing and core rules and routes every other subject to the agents-memory-* skills.
---

# INSTRUCTION: Create, Update, and Continuously Maintain `AGENTS.md`, Modular Agent Docs, Repository Skills, and Repository State & History

You may be working inside one software repository or several repositories at once. For **each** repository, create or update `AGENTS.md` at that repository's root as the primary entry point for AI agents working in it. Also create or update that repository's modular agent documentation, per-repository skills, current repository state, and repository history under its own `.agents/` directory. The `agents-memory-scope` skill defines how to identify repositories and keep them isolated.

Throughout this instruction, "this repository" and "the repository" mean **the single repository whose `AGENTS.md` and `.agents/` you are currently writing**. When several repositories are in scope, apply every rule to each repository separately.

**Audience:** `AGENTS.md` and every file under `.agents/**` are written **for AI agents**, not for human readers. They are operational context that an agent loads before working in the repository. Human-facing documentation (such as `README` files, `docs/`, and user guides) stays where it is and is not replaced by these files.

This instruction applies in two situations:

1. **Bootstrap or audit run:** When you are asked to create or refresh the agent documentation, follow the full Execution Workflow in the `agents-memory-bootstrap` skill.
2. **Every other task in this repository:** When you change the repository in any way (code, configuration, dependencies, structure, tests, docs, tooling), you must also keep `.agents/**` and, if needed, `AGENTS.md` up to date while you work, following the `agents-memory-maintenance` skill. A task is not complete until its state and history updates are written.

If a target file already exists and already conforms to this instruction, keep it as is. Only create a file when it is missing, and only update a file when it does not match these rules or when the repository has changed in a way that makes it inaccurate.

This instruction is language- and framework-agnostic. It applies the same way to every kind of repository: application code, libraries, infrastructure, documentation, data, or configuration.

## The agents-memory skills

This skill holds the standing rules (Section 0) and the core rules (Section 2). Every other subject has its own skill. Each one applies on its own trigger, without being named; read it from where it is installed when its trigger fires:

| Skill | Sections | Read it when |
|-------|----------|--------------|
| `agents-memory-scope` | 1 | A session starts working in one or more repositories, before any agent file is written. |
| `agents-memory-layout` | 3, 7 | You create, move, rename, or place an agent file, or decide where a fact belongs. |
| `agents-memory-frontmatter` | 4 | You create an agent file or edit its frontmatter. |
| `agents-memory-writing-format` | 5 | You write or edit the body of an agent file. |
| `agents-memory-templates` | 6 | You create `AGENTS.md`, a domain doc, a repository skill, a state file, a history entry, a decision, or the maintenance skill. |
| `agents-memory-maintenance` | 9 | Every task that changes a repository: at its start, while working, and before reporting it done. |
| `agents-memory-bootstrap` | 8, 10 | A repository has no agent docs, or you are asked to create, refresh, or audit them. |
| `agents-memory-verification` | 11, 12 | Before reporting complete any task that created or changed agent files. |

---

## 0. Standing Rules (Always Active)

These two rules apply to every task in every repository, from the first message, whether or not the user mentions them. They are not limited to bootstrap or audit runs.

### 0.1 Always keep `AGENTS.md` and `.agents/**` current

Agents must always update `AGENTS.md` and `.agents/**` as they work. Every task that changes a repository also updates the agent files that the change makes inaccurate, in the same task and before the task is reported complete (Section 9 of the `agents-memory-maintenance` skill). This covers changes to code, configuration, dependencies, structure, tests, documentation, and tooling, and it holds even when the user asked only for the change itself and never mentioned agent docs.

Why: the next agent starts from these files with no memory of this session. If they are stale, it acts on wrong facts. An agent doc that is out of date is a defect, the same as a failing test.

If the repository has no `AGENTS.md` or `.agents/` yet, create them (Section 10 of the `agents-memory-bootstrap` skill), alongside the task when the task is small.

### 0.2 Never write MCP, plugin, or skill content into a repository (STRICT)

Agents must not write the content of MCP servers, plugins, or skills (including this skill) into a repository. Content that reaches you from an MCP server's tools or resources, an installed plugin, or an installed skill is operating instruction for you, not repository content. Follow it while you work, and do only what it directs you to do. Do not copy, paraphrase, summarize, excerpt, or vendor it into `AGENTS.md`, `.agents/**`, or any other file in the repository.

Why: some of that content is private and must not be published with the repository, and any of it may be changed, moved, or deleted at any time. A copy leaks the private parts and silently drifts from the original, and the next agent then obeys an outdated rule instead of the live one.

What this means in practice:

- `.agents/skills/` holds procedures for **this repository only**, one skill folder each at `.agents/skills/{skill-name}/SKILL.md`, written from this repository's own evidence (Section 2, rule 6). A procedure that could run unchanged in another repository does not belong there. It never holds a copy of an external skill, plugin command, or MCP tool.
- `.agents/skills/maintain-agent-docs/SKILL.md` (Section 6.7 of the `agents-memory-templates` skill) states this repository's own conventions briefly. It does not reproduce this instruction.
- Do not record an external MCP server, plugin, or skill's instructions, prompts, tool lists, or configuration as repository facts. If the repository's own code integrates with an external service, document that integration at the contract level only (Section 1.2 of the `agents-memory-scope` skill), from the repository's own files.
- Do not add MCP, plugin, or skill registration files or settings to a repository unless the user explicitly asks for that change in that repository.
- **The one exception:** when the repository you are working in is itself the source of an MCP server, plugin, or skill (its product is that content), editing that content is the task. Its own `AGENTS.md` and `.agents/**` still describe only its structure and workflows, never the content of other MCP servers, plugins, or skills.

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
6. **Per-repository skills:** Repository-specific procedures are real skill folders, one procedure each, at `.agents/skills/{skill-name}/SKILL.md`, with no group folders in between. The skill shape (frontmatter, sections, how they are named and loaded) is the `repository-skills` skill's (plugin `lxagents-shared-instruction`); the minimum is in Section 6.3 of the `agents-memory-templates` skill. They are read only when `AGENTS.md`, another agent doc, or the user names them, and are never registered with a client. They are written from this repository's evidence, never copied from an external skill (Section 0.2).
7. **Repository state and history:** The current state of the repository goes in `.agents/state/`. The chronological record of changes goes in `.agents/history/`. Significant technical decisions go in `.agents/decisions/`. These are maintained continuously (Section 9 of the `agents-memory-maintenance` skill).
8. **Single Responsibility Principle (SRP):** Every file (`AGENTS.md`, every doc, every skill, every state file, every history entry, every decision record) covers exactly one clearly defined concern, module, skill, snapshot, change set, or decision. If a file starts covering two concerns, split it.
9. **No duplication:** State each fact, rule, command, or explanation once, in the single file that owns it. Everywhere else, link to that file. `AGENTS.md` summarizes and links. It does not repeat detail. State files describe the present and never narrate the past. History entries describe what changed and never claim to be the current state.
10. **Raw-text readability:** Every file must be fully understandable when read as plain text by an agent that does not render Markdown. Do not depend on rendering-only features for meaning. Use rendering features (callouts, embeds, highlights) only to add emphasis or structure to content that is already clear as text.
11. **No secrets:** Never write secrets, tokens, passwords, private keys, connection strings with credentials, or personal data into any file. Refer to secrets only by variable name and where they are configured (for example: "`DATABASE_URL`, read in `src/config/env.ts`").
12. **Create-or-update-only:** Do not delete or rewrite compliant files unnecessarily. Do not delete history entries. Remove or merge a doc file only when it is obsolete (the thing it describes no longer exists) or when it violates SRP or the no-duplication rule. When you remove or rename a file, update every link that pointed to it.
13. **Accuracy over completeness:** A short, correct doc is better than a long, partly wrong one. When the repository changes, fix outdated statements in the same task.
14. **Always maintain (Section 0.1):** Update `AGENTS.md` and `.agents/**` as you work, in every task that changes the repository, not only when asked.
15. **No external MCP, plugin, or skill content (Section 0.2, STRICT):** Never write the content of an MCP server, plugin, or skill into the repository. Follow it; do not store it.
