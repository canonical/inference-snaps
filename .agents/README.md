# Inference snap skills and agents

## Content

This directory provides reusable instructions for creating and validating
inference snaps. **Skills** describe how to perform a task and include any
supporting files. **Agents** define the specialized roles that execute the
pipeline stages and return reports to the orchebstrator.
Skills and Agents included here are not meant to be used to develop `modelctl` or write `docs` for it.

The five directories in [`skills/`](./skills/) provide:

| Skill | Purpose |
| --- | --- |
| `inference-snap-pipeline` | Validate inputs and orchestrate the four stages sequentially. |
| `inference-snap-structure` | Scaffold packaging, engines, hooks, scripts, and components using its bundled `references/RULESET.md`. |
| `github-workflows` | Adapt the target repository's GitHub Actions workflow templates. |
| `inference-snap-static-checks` | Validate packaging consistency, components, engines, and model provenance before building. |
| `inference-snap-build-and-test` | Build and install the snap, select engines, and run smoke tests. |

The four files in [`agents/`](./agents/) define the corresponding stage agents:
`inference-snap-structure-stage`, `inference-snap-github-workflows-stage`,
`inference-snap-static-checks-stage`, and
`inference-snap-build-and-test-stage`.

## Harness setup

In a terminal, set `TOOLKIT` to the absolute path of this repository's
`.agents` directory and change to the target inference snap repository.
Replace both example paths below with your own:

```bash
TOOLKIT="/absolute/path/to/inference-snaps/.agents"
cd "/absolute/path/to/target-snap"
```

Run the commands for your chosen harness in the same terminal.

### OpenCode

Copy the skills and agents into OpenCode's project directories:

```bash
mkdir -p .opencode/skills .opencode/agents
cp -Ri "$TOOLKIT/skills/." .opencode/skills/
cp -i "$TOOLKIT/agents/"*.md .opencode/agents/
```

Edit **each of the four copied agent files** in `.opencode/agents/` and add
`mode: subagent` inside the existing YAML frontmatter. Preserve its `name`
and `description`. For example:

```yaml
---
name: inference-snap-structure-stage
description: Scaffold an inference snap using the structure skill.
mode: subagent
---
```

No separate agent entries in `opencode.json` or `opencode.jsonc` are needed.
If you already registered these stage agents there, remove the duplicate
entries after reviewing the configuration.

Start or restart `opencode` from the target repository root. Ask it to list
the available inference snap skills and agents, then send:

```text
Use the inference-snap-pipeline skill to package this snap.
```

See the OpenCode [skills](https://opencode.ai/docs/skills/) and
[agents](https://opencode.ai/docs/agents/) documentation.

### Claude Code

Copy the skills and agents into Claude Code's project directories:

```bash
mkdir -p .claude/skills .claude/agents
cp -Ri "$TOOLKIT/skills/." .claude/skills/
cp -i "$TOOLKIT/agents/"*.md .claude/agents/
```

Keep the agent filenames and frontmatter unchanged.
Start or restart `claude` from the target repository root. Confirm that
`/inference-snap-pipeline` appears in the slash-command menu and ask Claude
to confirm that the four stage agents are available. Run:

```text
/inference-snap-pipeline
```

See the Claude Code [skills](https://code.claude.com/docs/en/skills) and
[subagents](https://code.claude.com/docs/en/sub-agents) documentation.

### GitHub Copilot

Copy the skills into `.github/skills/`. Copy the agent files into
`.github/agents/`, renaming them to use the `.agent.md` extension:

```bash
mkdir -p .github/skills .github/agents
cp -Ri "$TOOLKIT/skills/." .github/skills/
for agent in "$TOOLKIT/agents/"*.md; do
    name=$(basename "$agent" .md)
    cp -i "$agent" ".github/agents/$name.agent.md"
done
```

Keep the agent frontmatter unchanged.
For VS Code, open the target repository as the workspace and select the
Copilot harness. Check the Skills and Agents pages in **Chat: Open
Customizations**, then start a new chat. For Copilot CLI, start a new
`copilot` session from the target repository root.

Confirm that the five skills and four stage agents are available, then send:

```text
Use the inference-snap-pipeline skill to package this snap.
```

See the Copilot [skills](https://code.visualstudio.com/docs/agents/reference/agent-skills-reference)
and [agents](https://code.visualstudio.com/docs/agents/reference/custom-agent-file-reference)
documentation.

For all three harnesses, confirm the target and inputs at pipeline pre-flight.
The pipeline loads skills and delegates to stage agents by name. If discovery
or delegation is unavailable, it stops and reports the missing capability.
