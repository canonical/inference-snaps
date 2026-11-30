# Inference snap skills and agents

This directory contains the inference snap skills and stage agents. Copy them
into the separate snap repository where you want to use them; no user-level
or system-wide installation is needed.

## Set up a snap repository

Use a checkout of this repository at a reviewed commit or release as the
source. In your target snap repository, choose the project locations for your
harness:

| Harness | Project skills | Project agents |
| --- | --- | --- |
| OpenCode | `.opencode/skills/` | `.opencode/agents/*.md` |
| Claude Code | `.claude/skills/` | `.claude/agents/*.md` |
| GitHub Copilot | `.github/skills/` | `.github/agents/*.agent.md` |

1. Copy each directory from [`skills/`](./skills/) into the chosen project
   skills directory. Copy the complete directories, not just `SKILL.md`:
   `inference-snap-structure` also needs its sibling `RULESET.md`.
2. Copy the four Markdown files from [`agents/`](./agents/) into the chosen
   project agents directory. For Copilot, rename each copied file from
   `<name>.md` to `<name>.agent.md`.
3. For OpenCode, add `mode: subagent` inside the YAML frontmatter of each
   copied agent file so the pipeline can delegate to it.
4. Open the target repository in the harness, or restart the harness there.
   Check that the five skills and four agents are available.

See the [OpenCode skills](https://opencode.ai/docs/skills/) and
[agents](https://opencode.ai/docs/agents/),
[Claude Code skills](https://code.claude.com/docs/en/skills) and
[subagents](https://code.claude.com/docs/en/sub-agents), and
[Copilot skills](https://code.visualstudio.com/docs/agents/reference/agent-skills-reference)
and [agents](https://code.visualstudio.com/docs/agents/reference/custom-agent-file-reference)
documentation for details.

## Use in a new snap repository

1. Prepare the target snap repository with a `Makefile` and a `README.md`
   containing the required snap metadata. The
   [agentic creation tutorial](../docs/tutorial/agentic-inference-snap-creation.md)
   describes the expected template inputs.
2. Copy the skills and agents into that repository as described above, and
   open it in the harness or start the harness from its root.
3. Invoke `inference-snap-pipeline` by name or ask the harness to run the
   inference snap pipeline. Confirm the target and inputs at pre-flight.

The pipeline loads the skills and delegates to the registered stage agents by
name. If a harness cannot load skills or invoke those agents, the pipeline
stops and reports the missing capability.
