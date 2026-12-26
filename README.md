# OKF for Go

Keep project rules and decisions in Markdown. Find the current answer, check its source and see which other notes to review when a requirement changes.

[Open the demo](https://skosovsky.github.io/okf/demo/project-en.html#retry-policy-current) · [Guides](https://skosovsky.github.io/okf/documentation/) · [CLI, Go and MCP](https://skosovsky.github.io/okf/reference/) · [Русский](README.ru.md)

## Try it on a real folder

A fictional team doubled its delivery retry window from 24 to **48 hours**. In the demo, open the source under the current rule. **What to review** shows both rules and the operator procedure that refers to the current one. No installation is needed.

For the terminal version, use Git, Go 1.25.5 or newer and a POSIX shell. Run this from any folder. The checkout and binary go into a new temporary directory.

```sh
demo_dir=$(mktemp -d)
git clone --depth 1 https://github.com/skosovsky/okf.git "$demo_dir/src"
cd "$demo_dir/src"
go build -o "$demo_dir/okf" ./cmd/okf
"$demo_dir/okf" search examples/project-knowledge/en --query "48 hours operator" --limit 5
"$demo_dir/okf" impact examples/project-knowledge/en --id source-material --depth 2
```

The search finds `retry-policy-current.md` and its source. The impact report lists three notes. The two-hop path from `operator-handoff` explains why the handoff procedure deserves a second look. [Validate the bundle and export HTML](https://skosovsky.github.io/okf/quickstart/).

## Install the tools

```sh
go install github.com/skosovsky/okf/cmd/okf@latest
go install github.com/skosovsky/okf/cmd/okf-mcp@latest
```

Add the directory printed by `go env GOBIN` to `PATH`. If it is empty, use `$(go env GOPATH)/bin`. Run `okf version --json` to check the program and document versions. Only the CLI is needed for the local walkthrough.

## How it works

Open Knowledge Format defines a folder of Markdown files with metadata, links and a root `index.md`. This repository implements the format in Go, with a CLI, stdio MCP server, agent skills and a standalone HTML viewer. You can edit the files directly and review changes in Git.

New bundles and readers without a version declaration default to OKF 0.3. Use `--spec 0.2` for an older undeclared bundle. See the [migration guide](https://skosovsky.github.io/okf/migration/) before changing the declaration.

Validation checks structure and links. Compare the claim with the material in `sources` yourself. Record `generated` and `verified` only for known production and review events. The tools do not execute embedded computations or change a note's trust based on a link.

## Next steps

- [Prepare existing Markdown](https://skosovsky.github.io/okf/toolkit/#setup) or [connect an agent via MCP](https://skosovsky.github.io/okf/getting-started-mcp/).
- [Install a skill](https://skosovsky.github.io/okf/skill/) and [review changes](https://skosovsky.github.io/okf/knowledge-upkeep/).
- [Check a local semantic model](https://skosovsky.github.io/okf/reference/#models) or [validate knowledge in CI](https://skosovsky.github.io/okf/github-action/).
- [Examples](examples/README.md) · [Releases](https://github.com/skosovsky/okf/releases) · [Contributor setup](AGENTS.md).
