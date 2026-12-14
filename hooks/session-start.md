The lxagents-memory plugin is active. Its nine skills apply to every task in every repository in this session, whether or not the user mentions them. Read each from where it is installed when its trigger fires:

- agents-memory: always; standing rules (keep AGENTS.md and .agents/** current; never write MCP, plugin, or skill content into a repository) and core rules.
- scope: before working in one or more repositories.
- maintenance: every task that changes a repository; read its agent docs first, update them while working, and write history and state before reporting done.
- layout, frontmatter, writing-format, templates: whenever you create, place, or edit an AGENTS.md or .agents/ file.
- bootstrap: when a repository has no agent docs, or you are asked to create, refresh, or audit them.
- verification: before reporting complete any task that changed agent files.
