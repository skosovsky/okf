---
type: Architecture Note
title: Release evidence
description: What CI and a release record must prove.
status: draft
sources:
  - id: release
    resource: https://github.com/skosovsky/okf/blob/7ebcd8478339f0f1798e22fa48f7183e8f4fc068/docs/release-engineering.md
    title: Release engineering contract
  - id: workflow
    resource: https://github.com/skosovsky/okf/blob/7ebcd8478339f0f1798e22fa48f7183e8f4fc068/.github/workflows/ci.yml
    title: CI workflow
  - id: patch
    resource: https://github.com/skosovsky/okf/blob/7ebcd8478339f0f1798e22fa48f7183e8f4fc068/scripts/release-patch.sh
    title: Patch tag checks
---

# What evidence is needed before release?

CI builds the toolkit, checks it across supported platforms and verifies the relationship between a version tag and `main`.[^workflow]

For an authorized patch release, run `make release patch` from a clean published `main`. Both CI and Action integration must have passed for the exact commit. The script checks the latest version tag's ancestry and publishes the next annotated patch tag.[^patch] Link the change, checks, verified tag and open follow-ups in the separate GitHub Release. Install the binaries at that tag to verify publication.[^release]

The platform matrix belongs to [Supported platforms](platforms.md); the OKF format version is covered by [Version resolution](versions.md).

[^release]: Release engineering contract, CI and release-record requirements.
[^workflow]: CI workflow implementation.
[^patch]: Preconditions and tag publication in the patch script.
