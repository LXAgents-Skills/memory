---
name: agents-memory-bootstrap
description: The bootstrap or audit run that creates or refreshes a repository's AGENTS.md and .agents/ from evidence, with the content-discovery checklist. Use this skill when a repository in scope has no AGENTS.md or .agents/, when asked to create, refresh, or audit agent docs, or when you need evidence for a statement in them.
---

# Agents Memory: Bootstrap and Audit

Part of the `agents-memory` skill set: the `agents-memory` skill holds the standing rules and the core rules, and routes to this skill. "This repository" means the single repository whose `AGENTS.md` and `.agents/` you are writing; with several in scope, apply every rule to each one separately.

## 8. Content Discovery: What to Inspect

Build the docs from evidence: manifests and lockfiles, task runners, configuration, CI/CD, infrastructure, source layout, tests, existing docs, markers in code, and version control history. The full checklist is in **[references/content-discovery.md](references/content-discovery.md)**.

---

## 10. Execution Workflow (Bootstrap or Audit Run)

0. **Determine scope:** Identify the repositories in scope and classify the situation as single, multiple, or nested (Section 1.1 of the `agents-memory-scope` skill). Run steps 1 to 10 for **each** repository separately, from that repository's root. Finish one repository completely, including verification, before starting the next. Never mix content between repositories.
1. **Inspect:** Examine the repository structure and evidence sources (Section 8), the existing `AGENTS.md` if present, existing `.agents/` docs, existing `.agents/skills/` files, and existing `.agents/state/`, `.agents/history/`, and `.agents/decisions/` files.
2. **Map responsibilities:** Identify the distinct domains and modules, the repository-specific workflows, the current state facts, and the decisions with evidence. Assign each to exactly one target file (Section 7 of the `agents-memory-layout` skill), choosing folder and subfolder placement (Section 3 of the `agents-memory-layout` skill) and unique file names. Check the plan for overlap before writing anything.
3. **Domain docs:** For each `.agents/{folder}/.../{file-name}.md`, create it if missing, update it if it exists but does not comply or is inaccurate, or leave it untouched if it complies.
4. **Skills:** For each `.agents/skills/{skill-name}/SKILL.md`, apply the same create, update, or leave rule. Convert any `.agents/skills/{folder}/{file-name}.md` left from the older layout to `.agents/skills/{file-name}/SKILL.md`, updating every link. Always make sure `.agents/skills/maintain-agent-docs/SKILL.md` exists and is accurate (Section 6.7 of the `agents-memory-templates` skill).
5. **State:** Create or update `project-status.md`, `open-work.md`, and `known-issues.md` from current evidence. Run the repository's build or test commands if it is safe and practical to do so, and record the results with today's date. Otherwise record "not run".
6. **Decisions:** Create records only for decisions with clear evidence, plus `decisions-index.md`. If none are evidenced, create only the index with a line stating that no decisions are recorded yet.
7. **History:**
   - If `.agents/history/` does not exist and version control history is available, create one baseline entry, `{YYYY-MM-DD}-repository-baseline.md`, that summarizes major milestones taken only from the commit log and tags (no speculation), dated today.
   - Create an entry for this run, `{YYYY-MM-DD}-initialize-agent-docs.md` or `{YYYY-MM-DD}-update-agent-docs.md`, listing every agent file created or updated.
   - Create or update `history-index.md`.
8. **`AGENTS.md`:** Create it if missing, update it if it does not comply or is inaccurate, or leave it untouched if it complies. Make sure it stays a concise summary and index with working relative links to all relevant `.agents/` docs, skills, state files, and indexes.
9. **Verify:** Run the Verification Checklist (Section 11 of the `agents-memory-verification` skill) across all created or updated files and fix every failure before finishing.
10. **Report:** Briefly list the files you created, updated, and left unchanged, grouped by repository when there is more than one, plus any checklist items you could not satisfy and why.
