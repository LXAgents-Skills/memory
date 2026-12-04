The lxagents-memory plugin is active. Its agents-memory skill applies to every task in every repository in this session, whether or not the user mentions it.

- Before working in a repository, load the agents-memory skill, then read that repository's AGENTS.md and .agents/state/ files. If they do not exist, create them as the skill describes.
- While working, keep AGENTS.md and .agents/** accurate. Before reporting a task that changed the repository as complete, update the affected agent files, add a history entry, and update project status.
- Never write the content of MCP servers, plugins, or skills into a repository. Follow those instructions; do not store them.
