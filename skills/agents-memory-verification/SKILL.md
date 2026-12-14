---
name: agents-memory-verification
description: The verification checklist and the prohibited list for agent docs. Use this skill before reporting complete any task that created or changed an AGENTS.md or .agents/ file, and at the end of every bootstrap or audit run, even when the user never mentions agent docs.
---

# Agents Memory: Verification

Part of the `agents-memory` skill set: the `agents-memory` skill holds the standing rules and the core rules, and routes to this skill. "This repository" means the single repository whose `AGENTS.md` and `.agents/` you are writing; with several in scope, apply every rule to each one separately.

## 11. Verification Checklist

Before finishing any task, confirm every item for each file you created or changed. Fix failures before reporting completion.

**Scope and audience**
- [ ] Every repository in scope was identified. Each repository that was written to has its own `AGENTS.md` and `.agents/` at its own root.
- [ ] No content, links, or history about one repository appear in another repository's agent docs. Integrations are described only at the contract level.
- [ ] No `AGENTS.md` or `.agents/` was created in a workspace folder that is not a repository, or inside a package of a monorepo.
- [ ] All content is written for AI agents: precise, instruction-oriented, with no human onboarding prose. `AGENTS.md` and the maintenance skill both state this audience.
- [ ] No content from an MCP server, plugin, or external skill was written into the repository (Section 0.2 of the `agents-memory` skill).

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
