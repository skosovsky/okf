# OKF examples

## First sourced rule

The [English files](project-knowledge/en/index.md) show a change from 24 to **48 hours**. Follow [the retired rule](project-knowledge/en/retry-policy.md) to [the current rule](project-knowledge/en/retry-policy-current.md) and [the requirements](project-knowledge/en/source-material.md). The example is fictional. The English and Russian files share IDs.

[Open the offline example](https://skosovsky.github.io/okf/demo/project-en.html#retry-policy) · [Run the walkthrough](https://skosovsky.github.io/okf/quickstart/)

From the repository root, run `go run ./cmd/okf impact examples/project-knowledge/en --id source-material`. The third result, [operator handoff](project-knowledge/en/operator-handoff.md), refers to the current rule instead of repeating the deadline.

## Repository architecture

[knowledge/](../knowledge/index.md) describes this repository and cites real sources. Notes remain in English. Start with [Package boundaries](https://skosovsky.github.io/okf/demo/knowledge.html#architecture). [Reading and upkeep guide](../docs/knowledge.md).

## Implementation test data

[fixtures/v02/corpus.yaml](../fixtures/v02/corpus.yaml) lists:

- `positive/minimal`: minimum required fields.
- `positive/canonical`, `positive/appendix-a`: sources, verification, lifecycle, and computation.
- `compat/*`: 0.1, mixed provenance, and future-version reading.
- `adversarial/optional-shapes`: malformed optional fields.

These fixtures test the implementation rather than replace the user guide. URLs such as `example.invalid` are synthetic test addresses. Computation, executor, and attester resources are inert test data. For old documents use the [migration guide](../docs/migration.md).
