---
type: Architecture Note
title: Inert computations
description: Why computation metadata does not authorize execution.
status: draft
sources:
  - id: spec
    resource: https://github.com/skosovsky/okf/blob/929b72effc8d38d6a9838b54a12a12b19721897a/fixtures/v03/SPEC.md
    title: OKF 0.3 specification
  - id: toolkit
    resource: https://github.com/skosovsky/okf/blob/929b72effc8d38d6a9838b54a12a12b19721897a/docs/toolkit.md
    title: Toolkit security boundary
---

# Does reading an Attested Computation execute it?

No. The bundle and graph APIs expose a typed definition only for the exact `type: Attested Computation`; they do not run its runtime or attester, issue a runtime receipt, or infer a verdict.[^spec] Resource fields and actor metadata grant no filesystem, network, shell, secret, or authentication authority. A separate trusted runtime and authorization would be needed to execute anything described by a bundle.[^toolkit]

The [Graph projections](graph.md) can describe the contract without crossing this boundary.

[^spec]: OKF 0.3, section 10 on attested computations.
[^toolkit]: Toolkit guide, security boundary.
