---
title: "Connect MCP"
description: "Connect MCP"
permalink: /getting-started-mcp/
---

{% include nav.html %}

<span id="connect-mcp-to-codex-cli"></span>

# Let an agent find the rule through MCP {#page-top}

MCP gives an agent tools to read knowledge. Here the agent should find the delivery rule, read the note and its source, then answer with citations. You need an authenticated Codex CLI and the source checkout from the quickstart.

## Prepare a separate session {#connect}

Run from the checkout root. Use a separate training bundle copy and settings for this session; `-c` does not save the MCP server to global configuration.

```sh
codex --version
mcp_demo_dir=$(mktemp -d)
go build -o "$mcp_demo_dir/okf-mcp" ./cmd/okf-mcp
cp -R examples/project-knowledge/en "$mcp_demo_dir/knowledge"
knowledge_root="$mcp_demo_dir/knowledge"
printf '%s\n' "$knowledge_root"
cd "$mcp_demo_dir"
codex -c "mcp_servers.okf.command=\"$mcp_demo_dir/okf-mcp\"" -c 'mcp_servers.okf.args=[]'
```

Open `/mcp` in the client. The `okf` server should be connected, and its tools should include `search_sections`, `read_concept` and `get_impact`. The server receives an absolute `bundle_path` with every call, rather than a `-root` command argument.

## Ask a question {#ask}

Replace `<absolute path>` with the directory printed above.

> Use the okf MCP server with bundle_path `<absolute path>`. Search for `48 hours operator` with search_sections. Read retry-policy-current and source-material with read_concept. When should an operator step in? Cite both notes. Use get_impact on source-material to identify the procedure to recheck if the deadline changes. Show the calls. Leave all files unchanged.

Expect **48 hours**. The 24-hour window belongs to the retired rule. The procedure `operator-handoff` links to the current rule, which cites the requirements.

## Check individual calls {#diagnostics}

Use these arguments in your MCP client. Set `bundle_path` to the same absolute path for all four calls.

**1.** `search_sections` finds passages with line numbers and file digests.

```json
{"bundle_path":"<absolute path>","query":"48 hours operator","limit":5}
```

**2.** `read_concept` opens the current rule.

```json
{"bundle_path":"<absolute path>","concept_id":"retry-policy-current"}
```

**3.** `read_concept` opens the source. Verify that it gives the same deadline.

```json
{"bundle_path":"<absolute path>","concept_id":"source-material"}
```

**4.** `get_impact` returns direct references and the indirect path. Expect `total: 3`, `truncated: false` and `has_deeper: false`. [How the limits work]({{ '/reference/' | relative_url }}#impact).

```json
{"bundle_path":"<absolute path>","concept_id":"source-material","depth":2,"limit":20}
```

## If something fails {#troubleshooting}

- The server does not start: check the absolute path to the built `okf-mcp` and the client messages.
- The bundle is missing: use the absolute path printed before launching the client.
- Search is empty: check the training folder language and query words.
- The answer has no calls: request the diagnostic calls; a configuration entry alone does not confirm a connection.

[Agent skill]({{ '/skill/' | relative_url }}) is installed separately. The catalog of all tools and their limits is in the [reference]({{ '/reference/' | relative_url }}). This run checks connectivity and reading, rather than measuring model quality.
