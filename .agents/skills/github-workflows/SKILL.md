---
name: github-workflows
description: Create and adapt GitHub Actions CI/CD workflow files for inference snap repositories. Use when adding or updating inference snap workflows.
---

# GitHub Workflows for Inference Snaps

## Purpose

Modify the workflows contained inside the `.github/workflows/` directory. These workflows handle building, testing, CLA checking, and engine validation.

## Workflow

Modify each workflow file in the `.github/workflows/` directory as follows:
  - remove the #TODO comments after you address them
  - substitute `<snap-name>` with the actual snap name
  - substitute `<inference-snap-repository>` with the actual repository name
  - In `pr-checks.yaml`, use
    `canonical/inference-snaps/.github/actions/lint-package@<MODELCTL_TAG>` for
    the `lint` job, with the same tag as the `modelctl` release URLs in
    `snap/snapcraft.yaml`
  - Set testflinger capability flags from the model's ACTUAL capabilities:
    `test-image-prompt` only for vision models; drop it (or set false) for
    text-only models. Only set `expected-tps` when you have a real measured
    baseline for that model+engine — do not copy another model's number.
  - Include one testflinger matrix job per engine the snap actually ships
    (e.g. `cpu`, `nvidia-gpu`); keep unrelated example jobs commented out.

## Output

- Any adaptations made from the reference workflows.

## Rules

- Never leave placeholders like `<snap-name>`, `<inference-snap-repository>` or `<MODELCTL_TAG>` 
in the final workflow files.
- Set `test-image-prompt`/`expected-tps` from the model's real capabilities and
  measured baselines — do not carry over another model's values.
- Do not modify reusable workflow references (canonical/inference-snaps-dev, canonical/inference-snaps-testing) without confirmation.
