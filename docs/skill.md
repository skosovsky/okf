---
title: "OKF agent skill"
description: "OKF agent skill"
permalink: /skill/
---

{% include nav.html %}

<span id="agent-skill"></span>

# Install the OKF agent skill {#page-top}

The `open-knowledge-format` skill gives an agent instructions for reading and authoring notes, citing sources, and checking results. Use it when you want to delegate bundle work to an agent. MCP tools are connected separately.

## Prerequisites {#prerequisites}

You need the OKF checkout, Go 1.25.5 or newer, and an authenticated Codex CLI supporting project skills. This example installs the skill into a separate training directory without changing your working project.

## Install into a project {#install}

Start at the root of the [checkout]({{ '/quickstart/' | relative_url }}#prerequisites). For any client that supports skills, copy the whole `skills/open-knowledge-format` directory including `references/`. This example uses Codex CLI.

```sh
codex --version
repo_root=$(pwd)
skill_demo_dir=$(mktemp -d)
go build -o "$skill_demo_dir/okf" ./cmd/okf
mkdir -p "$skill_demo_dir/.agents/skills"
cp -R skills/open-knowledge-format "$skill_demo_dir/.agents/skills/open-knowledge-format"
cp -R examples/project-knowledge/en "$skill_demo_dir/knowledge"
export PATH="$skill_demo_dir:$PATH"
cd "$skill_demo_dir"
codex
```

Use `cd "$repo_root"` after exiting to return to the checkout. In Codex, open `/skills` and find `open-knowledge-format`. If it is missing, start a fresh session from `skill_demo_dir` and check `.agents/skills/open-knowledge-format/SKILL.md`.

## First use {#use}

> $open-knowledge-format Read knowledge/retry-policy-current.md and knowledge/source-material.md. When should the operator step in? Cite both notes. Run `okf validate --path knowledge --spec 0.3 --strict --check-links --check-orphans --as-of 2026-11-27 --max-warnings=1` and explain the warning. Leave the files unchanged.

Expect **48 hours**, references to the current rule and its source, and an actual command result. The old rule in `retry-policy.md` accounts for the one stale warning. Validation passes with that warning budget.

Then ask the agent to run `okf impact knowledge --id source-material`. It should name both rules and explain why `operator-handoff` also needs review. Confirm that it read the files and ran the commands in the log.

## Other tasks {#tasks}

- Author a note: supply concrete source material and ask the agent to link claims to sources.
- Move from 0.1 to 0.2: first request a plan using the [migration guide]({{ '/migration/' | relative_url }}).
- Review knowledge after changes: use the separate `okf-maintain` skill and the [upkeep guide]({{ '/knowledge-upkeep/' | relative_url }}).
- Reconstruct knowledge from Git: the separate `okf-backfill` skill guides history and evidence into a reviewed plan; apply changes after reviewing it.

## If something fails {#troubleshooting}

If `okf` is missing, check `PATH` in the shell launching Codex. If the agent merely described validation, request the actual command and output. For MCP access, follow the [separate walkthrough]({{ '/getting-started-mcp/' | relative_url }}).

The skill instructions and formal specification are available in the [document library]({{ '/readings/skills/open-knowledge-format/SKILL/' | relative_url }}). The skill package version, program release, and document `okf_version` are independent. Record producers and checks only from actual actions; embedded computation resources execute only in a separately selected and authorized runtime.

[Official Codex skill instructions](https://learn.chatgpt.com/docs/build-skills). Project directories load from `.agents/skills` between the current directory and repository root.
