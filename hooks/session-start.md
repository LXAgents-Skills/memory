The lxagents-memory plugin is active. Its nine agents-memory skills apply to every task in every repository in this session, whether or not the user mentions them. Read each from where it is installed when its trigger fires:

- agents-memory: always; standing rules (keep AGENTS.md and .agents/** current; never write MCP, plugin, or skill content into a repository) and core rules.
- agents-memory-scope: before working in one or more repositories.
- agents-memory-maintenance: every task that changes a repository; read its agent docs first, update them while working, and write history and state before reporting done.
- agents-memory-layout, agents-memory-frontmatter, agents-memory-writing-format, agents-memory-templates: whenever you create, place, or edit an AGENTS.md or .agents/ file.
- agents-memory-bootstrap: when a repository has no agent docs, or you are asked to create, refresh, or audit them.
- agents-memory-verification: before reporting complete any task that changed agent files.
