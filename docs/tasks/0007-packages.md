---
id: 0007
title: "доменный рефакторинг Go-библиотеки"
status: done
priority: medium
created: 2026-06-22
---

## Зачем

Сохранить требования ранних версий и основание для регрессионных проверок.

## Что сделать

доменный рефакторинг Go-библиотеки. Полный текст приведён ниже.

## Критерии готовности

Проверки и ограничения перечислены в исходном ТЗ.

## Заметки

Архив task07.md. [Ревизия для сверки](https://github.com/skosovsky/okf/commit/23b5b11).

~~~markdown
# Техническое задание: доменный рефакторинг Go-библиотеки

## 1. Цель и границы

Цель - убрать старый библиотечный import path `github.com/skosovsky/okf/okf` и разделить текущий монолитный package `okf` на явные доменные пакеты верхнего уровня:

- `bundle` - модель OKF, парсинг, загрузка bundle, индексы, Markdown links и YAML semantic relations;
- `validator` - validation quality gate и диагностический report;
- `graph` - graph exporters для Markdown links и YAML semantic relations;
- `cmd/okf` - CLI wiring layer без тяжелой доменной логики.

Это clear-break migration. Не добавлять compatibility shim, alias package или пустой пакет `okf` ради обратной совместимости. После выполнения старой директории `okf/` быть не должно.

Не менять:

- module path `github.com/skosovsky/okf`;
- имя бинарника `okf`;
- CLI commands, flags, stdout/stderr contract и exit codes;
- правила парсинга, validation diagnostics, link resolution, semantic relations и graph output;
- fixture data и expected reports без реальной причины;
- release, publish, commit или tags.

Корень репозитория должен остаться без `.go` файлов. Разрешены только `go.mod` и `go.sum`.

## 2. Source of Truth

Текущий repo state перед задачей:

```text
go list ./...
github.com/skosovsky/okf/cmd/okf
github.com/skosovsky/okf/okf
```

Текущая директория `okf/` содержит production code и tests для нескольких доменов одновременно. При переносе не делать blind move тестов: тесты нужно разложить по владельцам API, иначе часть mixed tests окажется в пакете, где нет доступа к нужным exported или unexported symbols.

## 2.1. Migration Map

Production code:

| Current location | New owner | Notes |
| --- | --- | --- |
| `okf/doc.go` | `bundle/doc.go` | package comment and `OKFVersion` |
| `okf/errors.go` | `bundle/errors.go` | shared bundle/parser errors |
| `okf/bundle.go` | `bundle/bundle.go` | `Bundle`, loading, Markdown file list, link/semantic indexes |
| `okf/concept.go` | `bundle/concept.go` | `Concept` |
| `okf/conceptid.go` | `bundle/conceptid.go` | `ConceptID` |
| `okf/document.go` | `bundle/document.go` | `Document`, parse/serialize |
| `okf/frontmatter.go` | `bundle/frontmatter.go` | `Frontmatter` |
| `okf/index.go` | `bundle/index.go` | index regeneration |
| `okf/links.go` | `bundle/links.go` | Markdown links and citations |
| `okf/log.go` | `bundle/log.go` | log parsing/formatting |
| `okf/relations.go` | `bundle/relations.go` | semantic relation extraction and model |
| validation code from `okf/validate.go` | `validator/validate.go` | report, config, diagnostics, validation rules |
| graph render functions from `cmd/okf/main.go` | `graph/*.go` | renderers only, no CLI parsing |
| CLI command parsing/wiring in `cmd/okf/main.go` | `cmd/okf/main.go` | import new packages and call their APIs |

Test ownership:

| Current test file | New destination | Notes |
| --- | --- | --- |
| `okf/bundle_test.go` | split between `bundle/` and `validator/` | bundle loading/version/link tests stay in bundle; validation assertions move to validator |
| `okf/concept_test.go` | `bundle/` | model tests |
| `okf/conceptid_test.go` | `bundle/` | concept id tests |
| `okf/document_test.go` | `bundle/` | document parse/serialize tests |
| `okf/frontmatter_test.go` | `bundle/` | frontmatter tests |
| `okf/index_test.go` | `bundle/` | index tests |
| `okf/links_test.go` | `bundle/` | link/citation tests |
| `okf/log_test.go` | `bundle/` | log tests |
| `okf/relations_test.go` | split between `bundle/` and `validator/` | semantic extraction stays in bundle; validation behavior moves to validator |
| `okf/fixture_test.go` | `validator/` | fixture validation suite |
| `okf/coverage_test.go` | split by behavior owner | do not move wholesale |
| `cmd/okf/main_test.go` | split between `cmd/okf/` and `graph/` | CLI parsing/wiring stays in cmd; renderer behavior/write-error/escaping tests move or are duplicated in graph |

If a test is hard to classify, classify by behavior under test, not by the file it came from.

## 3. Dependency DAG

Разрешенные внутренние зависимости:

```text
cmd/okf
  -> bundle
  -> validator
  -> graph

validator -> bundle
graph     -> bundle
bundle    -> стандартная библиотека, goldmark, yaml.v3
```

Запрещено:

- `bundle` импортирует `validator` или `graph`;
- `validator` импортирует `graph`;
- `graph` импортирует `validator`;
- любой пакет импортирует `github.com/skosovsky/okf/okf`;
- package cycle любого вида.

## 4. Package Contracts

### 4.1. `bundle`

Новая директория: `bundle/`.

Перенести сюда текущие файлы домена bundle/model/parser/index:

- `bundle.go`
- `concept.go`
- `conceptid.go`
- `document.go`
- `errors.go`
- `frontmatter.go`
- `index.go`
- `links.go`
- `log.go`
- `relations.go`
- `doc.go`

Заменить `package okf` на `package bundle`.

`bundle` владеет текущим public API модели, парсинга, загрузки, индексов, links, logs и semantic relations. Минимальный explicit inventory, который нельзя потерять при переносе:

- constants/errors: `OKFVersion`, `ErrUnterminatedFrontmatter`, `ErrInvalidConceptID`, `ErrInvalidFrontmatter`, `ErrInvalidEncoding`, `ErrNotDirectory`, `ErrMissingFrontmatterKeys`;
- bundle model: `Bundle`, `ParseError`, `ResolvedLink`, `BrokenLink`, `ReservedFilenames`;
- concept model: `Concept`, `ConceptID`;
- document/frontmatter model: `Document`, `Frontmatter`;
- links/citations: `LinkKind`, `LinkOther`, `LinkAbsolute`, `LinkRelative`, `LinkExternal`, `LinkAnchor`, `Link`, `Citation`;
- logs: `Log`, `LogDay`, `LogEntry`;
- semantic graph model: `RelationRef`, `Relation`;
- index model: `IndexEntry`, `IndexChild`, `SynthesizeDescription`;
- constructors/parsers: `NewConcept`, `NewConceptID`, `ParseConceptID`, `ConceptIDFromPath`, `ValidateConceptSegment`, `NewDocument`, `ParseDocument`, `NewFrontmatter`, `NewFrontmatterFromNode`, `ParseFrontmatter`, `ParseLog`, `LoadBundle`;
- link/citation helpers: `ClassifyLink`, `ExtractLinks`, `ExtractCitations`;
- index helpers: `BuildIndexText`, `DefaultSynthesizeDescription`, `RegenerateIndexes`, `RegenerateIndexesWith`;
- current exported methods on these types, including `Bundle.Root`, `Bundle.Concepts`, `Bundle.Len`, `Bundle.IsEmpty`, `Bundle.Get`, `Bundle.Contains`, `Bundle.IndexFiles`, `Bundle.LogFiles`, `Bundle.MarkdownFiles`, `Bundle.ParseErrors`, `Bundle.LinksFrom`, `Bundle.SemanticLinksFrom`, `Bundle.Backlinks`, `Bundle.BrokenLinks`, `Bundle.OKFVersion`, `Document.Serialize`, `Document.Links`, `Document.Citations`, `Document.ValidateConformance`, `Frontmatter.IsEmpty`, `Frontmatter.YAMLString`, `Frontmatter.YAMLNode`, `Frontmatter.Get`, `Frontmatter.Set`, `Frontmatter.SetString`, `Frontmatter.Keys`, `Frontmatter.Type`, `Frontmatter.Title`, `Frontmatter.Description`, `Frontmatter.Resource`, `Frontmatter.Timestamp`, `Frontmatter.OKFVersion`, `Frontmatter.Tags`, `Frontmatter.ExtensionKeys`, `ConceptID.Segments`, `ConceptID.Name`, `ConceptID.Parent`, `ConceptID.String`, `ConceptID.ToPath`, `LinkKind.String`, `Link.Resolve`, `RelationRef.String`, `Log.Markdown`, `Log.InvalidDates`, `Log.EmptyDates`, `Log.OutOfOrderDates` and `ParseError.Error`.

`doc.go` не удалять, если там остается package comment и `OKFVersion`; перенести его в `bundle/doc.go`. Package comment must be updated from stale `Package okf` wording to `Package bundle` wording and must not claim that validation or graph rendering live in `bundle`; those belong to `validator` and `graph`.

Validator needs the deterministic list of scanned Markdown files. Do not make `validator` duplicate traversal logic. Add storage to `Bundle` and expose:

```go
func (b *Bundle) MarkdownFiles() []string
```

Rules:

- `LoadBundle` stores the full sorted Markdown file list returned by the existing traversal;
- nil bundle returns `nil`;
- returned slice is a copy;
- `IndexFiles`, `LogFiles`, `Concepts`, `LinksFrom`, `SemanticLinksFrom`, `Backlinks`, `BrokenLinks` keep current copy/nil semantics.
- `Log.InvalidDates` and `Log.OutOfOrderDates` must not depend on `validator.IsISODate`; keep an unexported ISO-date helper in `bundle` for log behavior.

Tests that cover bundle behavior stay in or move to `bundle/`. Tests that rely on unexported bundle internals should use `package bundle`, not `package bundle_test`.

### 4.2. `validator`

Новая директория: `validator/`.

Перенести validation domain out of `okf/validate.go` into `validator/validate.go`.

`validator` владеет:

- `ValidatorConfig`
- `FileRole`
- `RoleConcept`
- `RoleIndex`
- `RoleLog`
- `RoleAsset`
- `DetermineFileRole`
- `Severity`
- `SeverityError`
- `SeverityWarning`
- `SeverityInfo`
- `Diagnostic`
- `Report`
- `IsISODate`
- current exported methods: `Severity.String`, `Diagnostic.String`, `Report.IsConformant`, `Report.ExitCode`, `Report.Of`, `Report.Count`, `Report.ErrorCount`, `Report.WarningCount`, `Report.InfoCount`;
- validation internals.

Public API:

```go
func ValidateBundle(b *bundle.Bundle, cfg *ValidatorConfig) Report
func ValidatePath(bundlePath string, cfg *ValidatorConfig) Report
```

Contract:

- `ValidateBundle` validates an already loaded `*bundle.Bundle`;
- `ValidateBundle` must not call `bundle.LoadBundle`;
- `ValidateBundle(nil, cfg)` returns a `Report` with one `SeverityError` diagnostic, not a panic;
- `ValidatePath` preserves the current path-based CLI/library behavior: it calls `bundle.LoadBundle`, converts load/traversal failures into error diagnostics, and then delegates to `ValidateBundle`;
- `Report.ExitCode`, `Report.IsConformant`, `Report.Of`, counters and diagnostic string formatting keep current behavior;
- `ScannedFiles` is based on `b.MarkdownFiles()`;
- `validator.IsISODate` remains exported with the current behavior, but it must not be the helper used by `bundle.Log` because that would violate the DAG; a small duplicate/private helper is acceptable;
- all references to bundle types use explicit `bundle.` qualifiers.

Test migration:

- move fixture validation tests to `validator/`;
- fixture root must still resolve repo-level `fixtures/`, normally via `filepath.Join("..", "fixtures")` from `validator/`;
- split mixed tests from `bundle_test.go`, `relations_test.go` and `coverage_test.go`: validation assertions go to `validator`, bundle/model/parser/index assertions stay in `bundle`;
- keep tests in AAA shape.

Do not move bundle-only coverage tests wholesale into `validator`; that would force unwanted exports or package reach-through.

Validator extraction dependencies:

- `collectMarkdownFiles` stays a bundle traversal concern; `validator` gets file counts from `Bundle.MarkdownFiles()`;
- shared unexported helpers such as `samePath`, `codeFreeLines`, `bulletBody`, `displayString` and `isEmptyYAMLValue` must not be exported from `bundle` only to make the split compile;
- if `validator` needs those helper semantics, copy them as unexported validator helpers or replace them with package-local equivalents and keep focused tests;
- all domain values in validator code must be qualified as `bundle.Concept`, `bundle.Document`, `bundle.Link`, `bundle.Frontmatter`, etc.;
- `bundle` must not gain any dependency on `validator`.

### 4.3. `graph`

Новая директория: `graph/`.

Move graph rendering out of `cmd/okf/main.go` into:

- `graph/text.go`
- `graph/dot.go`
- `graph/mermaid.go`
- `graph/jsonld.go`
- `graph/ntriples.go`

Public API:

```go
func RenderText(w io.Writer, b *bundle.Bundle) error
func RenderDOT(w io.Writer, b *bundle.Bundle) error
func RenderMermaid(w io.Writer, b *bundle.Bundle) error
func RenderJSONLD(w io.Writer, b *bundle.Bundle) error
func RenderNTriples(w io.Writer, b *bundle.Bundle) error
```

Contract:

- `graph` does not parse files, load bundles, validate data or know CLI flags; it only renders data already present in `*bundle.Bundle`;
- output must be byte-for-byte compatible with the current CLI output for existing tests;
- all renderers propagate writer errors, including short writes where applicable;
- missing semantic target concepts remain in graph output with current `exists=false` / dashed edge behavior;
- duplicate semantic relations stay duplicated;
- order stays deterministic and matches current behavior;
- helper types/functions such as JSON-LD document structs, Mermaid escaping, N-Triples escaping and relation IRI helpers move with the renderer;
- no CLI flag parsing or command handling moves into `graph`.

Move or add focused graph package tests for renderer behavior. At minimum, graph-level tests should cover semantic relation output, JSON-LD context/subresource output, N-Triples escaping/IRI behavior, empty output, duplicate relations, and writer-error/short-write propagation for every renderer: `RenderText`, `RenderDOT`, `RenderMermaid`, `RenderJSONLD` and `RenderNTriples`. CLI tests may keep end-to-end coverage and argument parsing, but `graph` must not depend on `cmd/okf` tests as its only safety net.

### 4.4. `cmd/okf`

`cmd/okf/main.go` becomes wiring:

- import `github.com/skosovsky/okf/bundle`;
- import `github.com/skosovsky/okf/validator`;
- import `github.com/skosovsky/okf/graph`;
- use `bundle.OKFVersion` in `version`;
- use `validator.ValidatePath` in `validate`;
- use `bundle.LoadBundle` in `info` and `graph`;
- use `bundle.RegenerateIndexes` in `index`;
- use `graph.Render*` in `graph` and return renderer errors through the existing CLI error path;
- use `bundle.ParseDocument` in `parse` and `fmt`;
- update `cliLinkKind` to accept `bundle.LinkKind`.

Keep graph argument parsing in `cmd/okf/main.go`. Keep current support for:

- default text graph output;
- `--dot`;
- `--dot=true|false`;
- `-format` and `--format`;
- `-format=value` and `--format=value`;
- flags before or after the bundle path;
- `--` terminator for dash-prefixed bundle directories.

Update `cmd/okf/main_test.go` imports and direct type references. Existing CLI behavior tests must still pass.

## 5. Documentation Contract

Update user-facing docs that mention the old library package:

- `README.md`
- `README.ru.md`
- any matching files under `docs/`
- any matching files under `skills/open-knowledge-format/`

The README public surfaces must become:

1. CLI toolkit via `go install github.com/skosovsky/okf/cmd/okf@latest`;
2. Go library via root module and domain packages;
3. agent skill.

Explicit doc/skill checklist:

- update `README.md` and `README.ru.md`;
- check `docs/index.md`, `docs/ru/index.md`, `docs/toolkit.md`, `docs/ru/toolkit.md`, `docs/skill.md`, `docs/ru/skill.md`;
- check `skills/open-knowledge-format/SKILL.md` and reference files;
- if any file under `skills/open-knowledge-format/` changes, update `skills-lock.json` so `TestSkillsLockMatchesOpenKnowledgeFormatSkill` keeps passing;
- do not edit old task files only to satisfy grep.

Recommended library install text:

```sh
go get github.com/skosovsky/okf
```

Recommended imports:

```go
import (
    "github.com/skosovsky/okf/bundle"
    "github.com/skosovsky/okf/validator"
)
```

Validation example:

```go
b, err := bundle.LoadBundle("./knowledge")
if err != nil {
    return err
}

report := validator.ValidateBundle(b, &validator.ValidatorConfig{
    Strict:       true,
    CheckLinks:   true,
    CheckOrphans: true,
})
```

Path-based convenience example is also valid:

```go
report := validator.ValidatePath("./knowledge", &validator.ValidatorConfig{
    CheckLinks: true,
})
```

Parse and index examples must use `bundle.ParseDocument` and `bundle.RegenerateIndexes`.

If graph library usage is documented, use:

```go
err := graph.RenderJSONLD(os.Stdout, b)
```

Do not put Markdown links inside Go import snippets. Import snippets must be valid Go code.

Historical task files under `.cursor/` are not user-facing library documentation and should not block grep acceptance.

## 6. Required Migration Steps

1. Create `bundle/`, move model/parser/index/relation files, change packages, run `gofmt`.
2. Add `Bundle.MarkdownFiles()` and update `LoadBundle` to retain the scanned file list.
3. Create `validator/`, move validation code, change package references to `bundle.*`, add `ValidatePath`.
4. Split/move validation tests without exporting bundle internals just for tests.
5. Create `graph/`, move renderer functions and helper types, expose `Render*` functions.
6. Shrink `cmd/okf/main.go` to wiring and update `cmd/okf/main_test.go`.
7. Update README/docs/skill references to the new packages.
8. Delete old `okf/` after all imports and tests are migrated.

No step should introduce a temporary committed compatibility package.

## 7. Edge Cases To Preserve

- malformed bundle path in `okf validate -path ...` still prints validation report style output and exits non-zero;
- `help`, `version`, `validate`, `info`, `index`, `graph`, `parse` and `fmt` keep current success/failure behavior and exit codes;
- graph CLI compatibility covers `--dot`, `--dot=false`, `-format`, `--format`, `-format=value`, `--format=value`, `--` terminator and flags before/after bundle path;
- tests cover `Bundle.MarkdownFiles()` nil/copy semantics;
- tests cover `ValidateBundle(nil, cfg)`;
- tests cover or structurally enforce that `ValidateBundle` does not call `bundle.LoadBundle`; path loading belongs to `ValidatePath`;
- validation fixture runner still finds every `fixtures/**/manifest.yaml`;
- `fixture.expected.scanned_files` values stay stable;
- Markdown-only bundles keep identical graph output;
- semantic `relations` with missing target concepts stay visible in graph exports;
- graph formats keep current escaping rules for text, DOT, Mermaid, JSON-LD and N-Triples;
- graph output keeps current final newline behavior;
- empty graph/bundle behavior stays unchanged;
- invalid semantic control fragments stay filtered as today;
- external links, anchor-only links and directory links keep current graph/filtering behavior;
- duplicate semantic relations remain duplicated;
- `validate --check-links` remains Markdown-link-only and does not validate semantic relation targets;
- `parse` and `fmt` keep current behavior around frontmatter, links, citations and serialization;
- `index` keeps root `okf_version` preservation;
- nil/copy semantics covered by existing bundle tests still hold after package split.

## 8. Search Checklist

Run and classify remaining matches before completion:

```sh
rg -ni 'github.com/skosovsky/okf/okf|go get github.com/skosovsky/okf/okf|package[[:space:]]+`?okf/?`?|`?okf/?`?[[:space:]]+package|пакет[а-я]*[[:space:]]+`?okf/?`?|`?okf/?`?[[:space:]]+пакет[а-я]*' --glob '!.cursor/task*.md'
rg -n "github.com/skosovsky/okf/(bundle|validator|graph)" README.md README.ru.md docs skills cmd bundle validator graph
rg -n 'renderGraph|jsonld[A-Z]|appendJSONLDRelation|ntriples[A-Z]|writeNTriple|mermaid[A-Z]' cmd/okf/main.go
rg -n "\"github.com/skosovsky/okf/(validator|graph)\"" bundle
rg -n "\"github.com/skosovsky/okf/graph\"" validator
rg -n "\"github.com/skosovsky/okf/validator\"" graph
```

Acceptance:

- first command returns no implementation/user-facing old package matches, including English or Russian prose that still describes a package named `okf` or `okf/`;
- second command shows expected new docs/imports;
- third command returns no renderer internals left in `cmd/okf/main.go`; command-level graph option parsing names such as `graphFormat` may remain, but renderer helpers, constants and encoding functions must move to `graph`;
- forbidden-import commands return no matches;
- any remaining `okf` token is the binary name, OKF acronym, module/repo name, or fixture content, not the old Go package.

Also verify package layout:

```sh
test -d bundle
test -d validator
test -d graph
test ! -d okf
find . -maxdepth 1 -name '*.go' -print
go list ./...
```

Expected packages after migration:

```text
github.com/skosovsky/okf/bundle
github.com/skosovsky/okf/cmd/okf
github.com/skosovsky/okf/graph
github.com/skosovsky/okf/validator
```

The `find` command should print nothing.

## 9. QA

Minimum gate:

```sh
go test ./...
go vet ./...
go build -o /tmp/okf-task07 ./cmd/okf
/tmp/okf-task07 help
/tmp/okf-task07 --help
git diff --check
```

The built CLI help must still contain:

```text
Open Knowledge Format toolkit
building, validating, analyzing, and exporting Open Knowledge Format (OKF) bundles
text|dot|mermaid|json-ld|ntriples
```

Do not run release commands as part of this task.

## 10. Definition of Done

Task is complete only when:

- old `github.com/skosovsky/okf/okf` package is removed from implementation and user-facing docs;
- `bundle`, `validator` and `graph` packages exist with the dependency DAG from this task;
- `cmd/okf` is a wiring layer and CLI behavior is unchanged;
- validation, graph, parse, fmt and index behavior are covered by migrated tests;
- README/docs/skill references are synchronized with the new package layout;
- every checklist command in sections 8 and 9 passes or has a concrete, justified exception;
- no compatibility shim is left behind;
- no commit, release or publish action was performed.
~~~
