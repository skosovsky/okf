---
type: Architecture Note
title: Package boundaries
description: Which Go package owns each part of the toolkit.
status: draft
sources:
  - id: toolkit
    resource: https://github.com/skosovsky/okf/blob/7ebcd8478339f0f1798e22fa48f7183e8f4fc068/docs/reference.md
    title: Toolkit reference
  - id: module
    resource: https://github.com/skosovsky/okf/blob/7ebcd8478339f0f1798e22fa48f7183e8f4fc068/go.mod
    title: Go module declaration
---

# Where should an implementation change go?

This is a Go module with separate surfaces for bundle parsing, validation, graph projection, mutation, durable storage, CLI, and MCP. Start from the contract owned by the relevant package; a CLI or MCP adapter should expose it rather than inventing different OKF semantics.[^toolkit] The module path is `github.com/skosovsky/okf`.[^module]

Use `retrieval` for bounded section search, `graph` for [projections and review paths](graph.md), and `viewer` for the offline export. The [MCP server](mcp.md) and CLI are adapters over these library operations.[^toolkit]

For a version-selection change, see [Version resolution](versions.md). For a write, follow the [Mutation boundary](mutation.md) into the [Durable store](store.md).

[^toolkit]: Toolkit reference, package and surface map.
[^module]: Go module declaration.
