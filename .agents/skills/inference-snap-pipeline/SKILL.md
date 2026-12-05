---
name: inference-snap-pipeline
description: Run the full inference-snap workflow as a sequential chain of subagents (structure, github workflows, static checks, build & test), passing each stage's report as input to the next. Use when asked to start the packing pipeline or create/build an inference snap end to end.
---

# Inference Snap Pipeline

## Purpose

Orchestrate the specialized inference-snap skills as a sequential chain of subagents. Each stage produces a structured report that becomes the input to the next stage.


## Stages (run sequentially — never in parallel)

1. **Structure** — load the `inference-snap-structure` skill
2. **GitHub workflows** — load the `github-workflows` skill
3. **Static checks** — load the `inference-snap-static-checks` skill
4. **Build & Test** — load the `inference-snap-build-and-test` skill

## Pre-flight (before launching stage 1)

Use the target repository specified by the user, or the current workspace root
if none was specified. Confirm the target before making changes. The toolkit
may be installed outside this repository; do not assume its files are under
the target workspace.

Parse the YAML frontmatter at the top of the target repository's `README.md`
for `snap-name`, `snap-title`, `model-card`, `http-port`, `webui-http-port`,
and `engines`. If the file, frontmatter, or any required value is missing or
invalid, ask the user to provide the missing inputs before starting the chain.

Assume the following:
- The target workspace path is the root directory of the inference snap repository.
- If an `origin` remote exists, use it as the target repository. A newly initialized repository need not have an `origin`; report that a PR link cannot be provided until one is configured.

Before starting the chain, make sure that all the previous inputs are available and valid, moreover make sure that there is a valid Makefile in the target workspace path.
It is there to download the models. Subagents will need to use it.

**Validate `snap-name` early.** The snap name MUST match
`^[a-z0-9]+(-[a-z0-9]+)*$` (snapd rule). If the input contains a dot, underscore, or uppercase (e.g. `qwen3.5`), it is invalid and `snapcraft pack` will fail late. Propose the hyphenated form (`qwen3.5` → `qwen3-5`), confirm with the user, and use it as the store name + CLI command; keep the original as the `snap-title` display name.

If any of these are missing, ask before starting the chain. Also prepare a recap and ask for confirmation before starting the chain.

After confirmation modify the README by replacing the `{...}` placeholders with the actual values. Do not modify any other part of the README.
Make sure that the engines list in the README is updated with the engines required by the user that set them in the frontmatter at the top of the README.

## Orchestration rules

- Use the harness's subagent mechanism with these registered agent names:
  - Stage 1: `inference-snap-structure-stage`
  - Stage 2: `inference-snap-github-workflows-stage`
  - Stage 3: `inference-snap-static-checks-stage`
  - Stage 4: `inference-snap-build-and-test-stage`
- If the harness cannot discover or invoke a required agent or load its skill,
  stop and report the missing capability; do not substitute a different agent
  or assume toolkit files are in the target repository.
- Launch stages one at a time. Wait for stage N to return (or complete inline) before launching stage N+1.
- Each subagent prompt MUST be self-contained — the subagent has no view of this conversation. Always include:
  1. The user's original request (verbatim).
  2. The pre-flight inputs above.
  3. All preceding stage reports (verbatim), or `N/A (first stage)`.
- The workflow, rules, and output contract are baked into the agent's system prompt; do not restate them in the user prompt.
- After each stage returns, surface a one-line status to the user and check abort conditions before continuing.

## Per-stage prompt template

```
User's original request:
  {verbatim}

Pre-flight inputs:
  workspace_path: {...}
  repo_origin: {...}
  snap_name: {...}
  ports_hosts: {...}
  model_id: {...}
  model_url: {HuggingFace resolve URL of the model artifact}

Previous stage reports:
  {verbatim reports from all preceding stages, or "N/A (first stage)"}
```

## Abort conditions

- Subagent returns without a `pipeline-report` block → STOP and ask the user how to proceed; do not fabricate the missing report.
- A stage reports a blocker or failure → STOP and report it; do not launch the next stage.

## Final output to user

- One-line status per stage (pass / blocked / failed).
- Remaining risks and follow-ups aggregated across stages.
- If an origin is configured, a link to open a PR and a suggested PR body; otherwise explain that the remote must be configured first.

## Rules

- Do NOT run stages in parallel.
- Do NOT declare the pipeline successful unless stage 4 reports a successful smoke test run.
