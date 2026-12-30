---
type: Architecture Note
title: Validation policy
description: Which findings are conformance errors and which checks are optional policy.
status: draft
sources:
  - id: spec
    resource: https://github.com/skosovsky/okf/blob/929b72effc8d38d6a9838b54a12a12b19721897a/fixtures/v03/SPEC.md
    title: OKF 0.3 specification
  - id: toolkit
    resource: https://github.com/skosovsky/okf/blob/929b72effc8d38d6a9838b54a12a12b19721897a/docs/toolkit.md
    title: Toolkit guide
---

# Does a warning make a bundle nonconformant?

A warning alone does not make a bundle nonconformant. OKF 0.3 requires frontmatter to parse as YAML mappings and reserved files to follow their structure rules. A Markdown file without frontmatter or without `type` is not a concept.[^spec]

Use `--strict` for additional diagnostics. Link and orphan checks are opt-in. CI uses an explicit reference date for staleness and sets `--max-warnings=0`, so a warning can fail that policy check.[^toolkit] See [Version resolution](versions.md) before interpreting a bundle.

[^spec]: OKF 0.3, section 11.1 on bundle conformance.
[^toolkit]: Toolkit guide, validation commands and flags.
