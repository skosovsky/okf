---
type: Architecture Note
title: Version resolution
description: How OKF document versions differ from package releases and how readers select a contract.
status: draft
sources:
  - id: version-code
    resource: https://github.com/skosovsky/okf/blob/7ebcd8478339f0f1798e22fa48f7183e8f4fc068/bundle/version.go
    title: Bundle version resolver
  - id: toolkit
    resource: https://github.com/skosovsky/okf/blob/7ebcd8478339f0f1798e22fa48f7183e8f4fc068/docs/reference.md
    title: Toolkit reference
---

# Which version controls this bundle?

The root `index.md` declares the OKF document version with `okf_version`. The Go module and the plugin have independent release numbers.[^toolkit]

The reader records the declared version, effective version, selection source and compatibility mode separately. Without a declaration it defaults to 0.3. For an undeclared 0.2 bundle, explicitly select 0.2. A selector conflicting with a supported declaration fails. An unknown future version remains visible while the reader uses 0.3 on a best-effort basis.[^version-code]

This bundle declares `0.2` in its root index. See [Validation policy](validation.md) for malformed declarations.

[^version-code]: `bundle/version.go`, `VersionResolution` and `ResolveVersion`.
[^toolkit]: Toolkit reference, version axes and resolution rules.
