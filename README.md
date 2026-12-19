# LXAgents Memory

An always-on agent skill that gives every repository a memory for AI agents. It tells agents
to create and keep up to date, in every task:

- `AGENTS.md`: the short entry point for agents at the repository root
- `.agents/`: detailed docs by domain, repository procedures (`skills/`), the current state
  (`state/`), an append-only change history (`history/`) and decision records (`decisions/`)

It works for any kind of repository, in any language or framework. It also carries two
standing rules: agents always update `AGENTS.md` and `.agents/` as they work, and agents
never write the content of MCP servers, plugins or skills into a repository.

## Install

In Claude Code:

```text
/plugin install lxagents-memory --marketplace LXAgents-Skills/memory
```

Or from a clone:

```bash
git clone https://github.com/LXAgents-Skills/memory
claude --plugin-dir ./memory
```

Once installed, the plugin applies its nine skills in every session without being named: a SessionStart hook prints the `auto` index of every skill with its trigger and untrigger, and a UserPromptSubmit hook repeats the short version before every message.
You do not need to call it.

Other agents that read Agent Skills folders can use the `skills/agents-memory*/` folders directly.

## What is in this repository

| Path | What it is |
|------|------------|
| `skills/agents-memory/` | The entry skill: standing and core rules, routing to the others, and test cases in `evals/` |
| `skills/{subject}/` | One skill per subject: scope, layout, frontmatter, writing-format, templates, maintenance, bootstrap, verification |
| `.claude-plugin/` | Plugin and marketplace manifests |
| `hooks/` | The SessionStart and UserPromptSubmit hooks that keep the skills always on |
| `scripts/validate.sh` | Checks the manifests, the skill and the agent docs |
| `wiki/logs/` | Release notes |

## Develop

```bash
./scripts/validate.sh
claude plugin validate .
```

To run the skill's test cases with Claude Code, from `skills/agents-memory/`: `claude plugin eval . --scaffold --allow-tools Write,Edit,Bash`.

## License

MIT. See `LICENSE`.
