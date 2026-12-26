---
title: "Release engineering"
description: "Release engineering"
permalink: /release-engineering/
---

{% include nav.html %}

<span id="release-engineering"></span>

# Release a checked OKF version {#page-top}

Anyone can build and check a checkout. Publication requires explicit authorization and a maintainer with GitHub access. For a patch release use Git, Make and an authenticated GitHub CLI (`gh`). Record the task and review the final diff.

## Required checks {#checks}

Run the local checks from the repository root with Go 1.27.5 and Node.js 18+. The race detector requires a C compiler. See the [environment instructions](https://github.com/skosovsky/okf/blob/main/AGENTS.md).

```sh
make setup
make check
make integration
go mod verify
go mod tidy -diff
git diff --check
```

GitHub runs `CI` for PRs, pushes to `main`, version tags and manual runs. Linux runs `make check`, module checks and a separate race job. CI rebuilds HTML snapshots and compares them byte for byte. The `Action integration` workflow checks the Action on fixtures with different expected outcomes.

Skill dependencies, the lock file, and standalone packages are also checked, including negative cases for missing tools and reference files. Darwin runs `go test ./store/fs` and `go build ./...`. Windows runs builds and tests the typed unsupported-platform result from `Open` and `OpenContext`. Android is cross-built; Android/iOS source-selection assertions prevent derived Go tags from accidentally selecting the Darwin/Linux backend.

For tags, CI also checks that the commit is reachable from `main`. GitHub supplies a zero `before` SHA on tag creation, so whitespace checks compare the entire tag against Git’s empty tree. Long fuzz runs and 10,000-note profiles remain manual checks described in the [mutation evidence]({{ '/parser-backed-lossless-mutations-evidence/' | relative_url }}).

## Platforms and durability boundary {#platforms}

| Platform | `store/fs` contract | Other packages |
| --- | --- | --- |
| Darwin | Durable storage on one filesystem after capability checks | Supported |
| Linux | Durable storage on one filesystem after capability checks | Supported |
| Windows and others | Compile-safe; `Open` and `OpenContext` return `*fs.UnsupportedPlatformError` | Buildable |

Use `errors.Is(err, fs.ErrUnsupportedPlatform)` to recognize the error and `errors.As` to inspect `GOOS`/`GOARCH`. An unsupported platform does not start partial initialization.

The durability boundary is one filesystem. Leases are advisory: ordinary editors do not participate, and readers can observe multi-file renaming during publication. Recovery completes a recorded transaction; it does not provide distributed isolation.

## Release evidence {#release}

1. Publish the reviewed commits on `main` using the normal repository workflow. Wait for successful `CI` and `Action integration` push runs for that revision.
2. From a clean local `main`, run `make release patch`. The command compares HEAD with `origin/main`, checks both workflow results and ancestry from the previous release, then creates and pushes the next annotated patch tag.
3. Compare the remote tag with the commit and check tag CI. Publish a GitHub Release separately for the existing tag. Include the task, diff, verification links, compatibility and remaining limitations.
4. Install the binaries at the exact tag. Check `okf version --json`, MCP `initialize` and the published examples. Investigate failures without moving a published tag.

[Current releases](https://github.com/skosovsky/okf/releases). Historical [v0.2.0]({{ '/releases/v0.2.0/' | relative_url }}) and [v0.2.2]({{ '/releases/v0.2.2/' | relative_url }}) records describe their own versions. The [issue #2 requirement map]({{ '/issue-2-release-engineering-evidence/' | relative_url }}) preserves that verification history.
