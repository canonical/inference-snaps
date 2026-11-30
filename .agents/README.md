# Inference Snap Agent Skills and Agents

This directory holds harness-agnostic **skills** (`skills/`) and **custom agents** (`agents/`) for scaffolding, validating, and testing inference snaps.

## Layout

```text
.agents/
├── agents/
│   ├── inference-snap-structure-stage.md
│   ├── inference-snap-github-workflows-stage.md
│   ├── inference-snap-static-checks-stage.md
│   └── inference-snap-build-and-test-stage.md
└── skills/
    ├── inference-snap-pipeline/SKILL.md
    ├── inference-snap-structure/SKILL.md (+ RULESET.md)
    ├── github-workflows/SKILL.md
    ├── inference-snap-static-checks/SKILL.md
    └── inference-snap-build-and-test/SKILL.md
```

## Using with your AI harness

Skills in `.agents/skills/` follow the open Agent Skills specification and are discovered automatically by some harnesses, while custom agents require harness-specific directories or file extensions. Copy or symlink them according to your harness:

| Harness | Skills | Agents |
| --- | --- | --- |
| **OpenCode** | Auto-discovered from `.agents/skills/` (or copy to `.opencode/skills/` / `~/.config/opencode/skills/`) | Copy or symlink `.agents/agents/*.md` to `.opencode/agents/` (project) or `~/.config/opencode/agents/` (user) |
| **Claude Code** | Copy or symlink `.agents/skills/<skill-name>` to `.claude/skills/<skill-name>` (project) or `~/.claude/skills/<skill-name>` (user) | Copy or symlink `.agents/agents/*.md` to `.claude/agents/` (project) or `~/.claude/agents/` (user) |
| **GitHub Copilot** (VS Code & CLI) | Auto-discovered from `.agents/skills/` (or copy to `.github/skills/` / `~/.copilot/skills/`) | Copy `.agents/agents/<name>.md` to `.github/agents/<name>.agent.md` (project) or `~/.copilot/agents/<name>.agent.md` (user) — note the `.agent.md` extension |

### Quick setup commands

Run from the repository root (for project-level setup):

#### OpenCode

```bash
mkdir -p .opencode/agents
ln -s ../../.agents/agents/*.md .opencode/agents/
```

#### Claude Code

```bash
mkdir -p .claude/skills .claude/agents
ln -s ../../.agents/skills/* .claude/skills/
ln -s ../../.agents/agents/*.md .claude/agents/
```

#### GitHub Copilot

Skills in `.agents/skills/` are already auto-discovered. To enable the custom stage agents:

```bash
mkdir -p .github/agents
for f in .agents/agents/*.md; do
  name=$(basename "$f" .md)
  ln -s "../../$f" ".github/agents/${name}.agent.md"
done
```
