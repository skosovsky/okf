---
title: "Try OKF on a delivery rule"
description: "Trace the current deadline to its source, then find notes to review with the OKF CLI."
permalink: /quickstart/
---

{% include nav.html %}

<span id="try-okf"></span>

# Find the rule and check its source {#page-top}

The old runbook says 24 hours. The new delivery requirements say **48 hours**. Which note should the team use, and where else does that decision appear?

[Try the example in your browser]({{ '/demo/project-en.html#retry-policy' | relative_url }}). Select **Open replacement**, read the current rule, then follow the source. The example is fictional. Its review dates are evaluated as of 27 November 2026.

## Run locally {#prerequisites}

Use Git, Go 1.25.5 or newer and a POSIX shell. Run each block in the same terminal. This downloads the toolkit, builds one binary and copies the example into a fresh temporary directory. If you are already in the repository root, skip the first two lines.

```sh
git clone --depth 1 https://github.com/skosovsky/okf.git
cd okf
demo_dir=$(mktemp -d)
go build -o "$demo_dir/okf" ./cmd/okf
cp -R examples/project-knowledge/en "$demo_dir/my-knowledge"
printf '%s\n' "$demo_dir"
```

## Inspect the rule {#create}

Open `my-knowledge/retry-policy-current.md` inside the printed directory. The sentence cites `[^requirements]`. Its source is `source-material.md`. Compare the two before relying on the rule.

## Validate and open {#validate}

```sh
"$demo_dir/okf" validate --path "$demo_dir/my-knowledge" --spec 0.3 --strict --check-links --check-orphans --as-of 2026-11-27 --max-warnings=1
"$demo_dir/okf" view "$demo_dir/my-knowledge" --output "$demo_dir/my-knowledge.html" --as-of 2026-11-27 --lang en
printf '%s\n' "$demo_dir/my-knowledge.html"
```

Expect **PASS**, zero errors and one warning. The retired rule has passed its review date. Open the printed HTML file in a browser. Its filters, source links and graph work offline. **Stale after** tells you when to check a note again.

## Find the answer {#search}

```sh
"$demo_dir/okf" search "$demo_dir/my-knowledge" --query "48 hours operator" --limit 5
```

Look for `retry-policy-current.md` and `source-material.md`. The line numbers take you to the exact passages.

## Follow the change {#update}

```sh
"$demo_dir/okf" search "$demo_dir/my-knowledge" --query "previous rule required" --current-only
```

The historical match comes from `retry-policy.md`. The line `Current replacement: "retry-policy-current"` points to the rule to use today. The old human review predates an edit and stays in the history.

## Review the other notes {#impact}

Coming here directly? [Build the CLI and copy the example](#prerequisites) first. In the same shell, find notes that point to the requirements through one or two links.

```sh
"$demo_dir/okf" impact "$demo_dir/my-knowledge" --id source-material --depth 2
```

Both rules cite the requirements directly. A third note, `operator-handoff`, links to the current rule. Read that procedure when the requirements change. The command leaves all files untouched. Use the bundle-relative ID without `.md`.

[See the same paths in the viewer]({{ '/demo/project-en.html#source-material' | relative_url }}) or [check limits and JSON fields]({{ '/reference/' | relative_url }}#impact).

## If something fails {#troubleshooting}

- **Command missing**. Print `$demo_dir` in the terminal that ran the build. The executable lives there.
- **HTML already exists**. Choose another path or pass `--overwrite` to replace your export.
- **No hits**. Check the language of the example. Search uses the exact words in each section.

Next, [import your Markdown]({{ '/toolkit/' | relative_url }}#setup), [install agent instructions]({{ '/skill/' | relative_url }}) or [connect MCP tools]({{ '/getting-started-mcp/' | relative_url }}).
