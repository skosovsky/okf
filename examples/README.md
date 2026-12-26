# OKF examples

## First sourced rule

The [English files](project-knowledge/en/index.md) show a change from 24 to **48 hours**. Follow [the retired rule](project-knowledge/en/retry-policy.md) to [the current rule](project-knowledge/en/retry-policy-current.md) and [the requirements](project-knowledge/en/source-material.md). The example is fictional. The English and Russian files share IDs.

[Open the offline example](https://skosovsky.github.io/okf/demo/project-en.html#retry-policy) · [Run the walkthrough](https://skosovsky.github.io/okf/quickstart/)

From the repository root, run `go run ./cmd/okf impact examples/project-knowledge/en --id source-material`. The third result, [operator handoff](project-knowledge/en/operator-handoff.md), refers to the current rule instead of repeating the deadline.

## Check a reviewed model

The [metric](model-review/jobs.md) pins the exact bytes of the [delivery model](model-review/models/delivery.ossie.yaml). Run the following from the checkout root. The first check reports `match`. Adding one newline in the temporary copy yields `changed` and exit code 2. Compare the definitions before updating a reviewed digest. [Fields and exit codes](https://skosovsky.github.io/okf/reference/#models).

```sh
model_demo=$(mktemp -d)
go build -o "$model_demo/okf" ./cmd/okf
cp -R examples/model-review "$model_demo/knowledge"
"$model_demo/okf" check-models "$model_demo/knowledge"
printf '\n' >> "$model_demo/knowledge/models/delivery.ossie.yaml"
"$model_demo/okf" check-models "$model_demo/knowledge" --json
```

## Repository architecture

[knowledge/](../knowledge/index.md) describes this repository and cites real sources. Notes remain in English. Start with [Package boundaries](https://skosovsky.github.io/okf/demo/knowledge.html#architecture). [Reading and upkeep guide](https://skosovsky.github.io/okf/knowledge/).

## Implementation test data

[fixtures/v02/corpus.yaml](../fixtures/v02/corpus.yaml) lists:

- `positive/minimal`: minimum required fields.
- `positive/canonical`, `positive/appendix-a`: sources, verification, lifecycle, and computation.
- `compat/*`: 0.1, mixed provenance, and future-version reading.
- `adversarial/optional-shapes`: malformed optional fields.

These fixtures test the implementation rather than replace the user guide. URLs such as `example.invalid` are synthetic test addresses. Computation, executor, and attester resources are inert test data. For old documents use the [migration guide](https://skosovsky.github.io/okf/migration/).
