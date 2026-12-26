---
type: Architecture Note
title: MCP contracts
description: Which stdio tools expose reading and safe writes.
status: draft
sources:
  - id: toolkit
    resource: https://github.com/skosovsky/okf/blob/7ebcd8478339f0f1798e22fa48f7183e8f4fc068/docs/reference.md
    title: Toolkit MCP reference
  - id: contracts
    resource: https://github.com/skosovsky/okf/blob/7ebcd8478339f0f1798e22fa48f7183e8f4fc068/internal/mcpserver/contracts.go
    title: MCP tool contracts
  - id: current-tools
    resource: https://github.com/skosovsky/okf/blob/7ebcd8478339f0f1798e22fa48f7183e8f4fc068/internal/mcpserver/server.go
    title: Current Go MCP tool registration
  - id: query-contract
    resource: https://github.com/skosovsky/okf/blob/7ebcd8478339f0f1798e22fa48f7183e8f4fc068/docs/contracts/concept-queries.md
    title: Current MCP concept query contract
  - id: upgrade-contract
    resource: https://github.com/skosovsky/okf/blob/7ebcd8478339f0f1798e22fa48f7183e8f4fc068/internal/mcpserver/contracts/apply_temporal_upgrade.input.schema.json
    title: Current temporal upgrade apply contract
---

# Which MCP operation should an agent call?

The stdio server registers 17 tools.[^current-tools] Include the absolute bundle path in every call. Start with the smallest response that can answer the question.[^toolkit]

- Browse with `list_concepts`. Use `search_concepts` for a literal string in IDs, metadata or body, or `search_sections` for matching sections with source lines. Inspect a match with `read_concept`.[^query-contract][^toolkit]
- Use `get_neighbors` for nearby links in either direction. When the rule itself changes, `get_impact` returns one shortest incoming [reference path](graph.md) per candidate. Inspect the linked documents before making a decision. Use `get_semantic_graph` for a full projection and `validate_bundle` for structural checks.[^toolkit]
- For writes, use `write_concept` or the concept patch preview/apply pair. Separate preview/apply pairs support migration to 0.2, migration to 0.3 and a date-to-instant upgrade within 0.2. Apply the reviewed revision and plan evidence. The server checks structured responses against the registered schemas.[^contracts][^upgrade-contract][^toolkit]

Use [Version resolution](versions.md) when selecting a reader contract and [Mutation boundary](mutation.md) for write safety.

[^toolkit]: Toolkit reference, MCP tool list and proof rules.
[^contracts]: MCP tool schema definitions.
[^current-tools]: Go server registration at the pinned implementation commit.
[^query-contract]: Query contract at the pinned implementation commit.
[^upgrade-contract]: Temporal upgrade apply schema at the pinned implementation commit.
