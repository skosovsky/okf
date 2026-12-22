---
id: 0005
title: "Semantic Relations для `okf graph`"
status: done
priority: medium
created: 2026-06-22
---

## Зачем

Сохранить требования ранних версий и основание для регрессионных проверок.

## Что сделать

Semantic Relations для `okf graph`. Полный текст приведён ниже.

## Критерии готовности

Проверки и ограничения перечислены в исходном ТЗ.

## Заметки

Архив task05.md. [Ревизия для сверки](https://github.com/skosovsky/okf/commit/23b5b11).

~~~markdown
# Техническое задание: Semantic Relations для `okf graph`

## 1. Цель и границы

Добавить в OKF второй, семантический слой связей из YAML frontmatter `relations`.

Пользовательский сценарий: автор OKF bundle описывает не только навигационные Markdown-ссылки, но и строгие архитектурные или бизнес-зависимости между документами и их сабресурсами. `okf graph` должен экспортировать оба слоя в существующих graph-форматах.

Границы задачи:

* не менять поведение `validate`, `info`, `index`, `parse` и `fmt`;
* не менять существующий contract Markdown-ссылок в bundle APIs: `LinksFrom`, `Backlinks` и `BrokenLinks` остаются Markdown-only;
* не менять визуальный стиль уже существующих Markdown edges для bundle без `relations`;
* не добавлять RDF, JSON-LD или YAML schema dependency;
* не добавлять semantic validation в базовую OKF v0.1 conformance;
* не добавлять aliases или новые CLI flags;
* не трактовать `relations` как замену Markdown links: это отдельный graph layer.

Если bundle не содержит валидных `relations`, output всех `okf graph` форматов должен остаться совместимым с текущими тестами и документацией.

## 2. Semantic relation model

### 2.1. Reference grammar

Semantic relation source и target используют отдельную модель, потому что `okf.ConceptID` не содержит fragment.

Relation reference syntax:

```text
<concept-id>[#<fragment>]
```

Правила:

* `<concept-id>` - bundle-root OKF Concept ID, как его возвращает `ConceptID.String()`;
* whole ref string должен быть non-empty string scalar без leading/trailing whitespace;
* concept-id part должен парситься через `ParseConceptID`, а затем пройти round-trip check: `parsed.String() == rawConceptPart`;
* leading `/`, `./`, `../`, `.md` suffix, external URI и fragment-only reference не поддерживаются;
* `#` в semantic relation grammar является разделителем fragment;
* fragment value используется ровно как задано, без slugification;
* fragment должен быть non-empty string без leading/trailing whitespace, `#` и ASCII control characters;
* literal `#` внутри concept filename/path segment не адресуется через `relations` в этой задаче; существующий N-Triples export таких concept IDs продолжает кодировать `#` как data;
* empty concept id и empty fragment невалидны;
* target concept existence определяется по concept-id части через `Bundle.Contains`;
* fragment existence в target document в этой задаче не проверяется;
* malformed refs игнорируются parser-ом semantic relations и не должны ломать `LoadBundle` или `okf graph`.

Примеры валидных refs:

```text
tables/orders
tables/orders#col-status
api/checkout#payload-user_id
```

Примеры невалидных refs для `relations`:

```text
/tables/orders.md
tables/orders.md
../orders
#local-section
https://example.com/orders
tables/orders#
b#a#c
b# section
b#section<space>
a/
a//b
a/./b
```

### 2.2. Public structs

Добавить в package `okf` новые публичные структуры:

```go
type RelationRef struct {
    ID       ConceptID
    Fragment string
}

type Relation struct {
    Source       RelationRef
    Type         string
    Target       RelationRef
    TargetExists bool
    RawTarget    string
}
```

`RelationRef.String()` должен возвращать `ID.String()` без fragment или `ID.String() + "#" + Fragment` при непустом fragment.

`Relation.TargetExists` отражает только наличие target concept file. Missing target concept не удаляет relation из graph output.

### 2.3. Predicate grammar

Relation type берется из ключа внутри `relations`.

Allowed relation type grammar:

```text
^[A-Za-z][A-Za-z0-9_]*$
```

Reserved names не являются валидными semantic relation types:

```text
type
title
description
resource
tags
timestamp
references
target
exists
is_part_of
okf
bundle
```

Невалидные или reserved relation keys игнорируются. Это нужно, чтобы dynamic predicates не создавали некорректные RDF IRIs, JSON-LD поля или коллизии с текущим graph contract.

## 3. YAML contract

### 3.1. Top-level document relations

Top-level `relations` описывает document-level source:

```yaml
type: API Endpoint
relations:
  depends_on:
    - target: tables/orders#col-status
  blocks:
    - target: jobs/order-reconciliation
```

Результат:

```text
api/checkout --depends_on--> tables/orders#col-status
api/checkout --blocks--> jobs/order-reconciliation
```

Top-level frontmatter fields `id` или `anchor`, если они есть как producer-defined metadata, не переопределяют document-level source. Source для top-level `relations` всегда равен current concept id.

### 3.2. Nested subresource relations

Nested `relations` распознаются только внутри YAML mapping node, у которого есть явный source anchor.

Source anchor fields, in priority order:

1. `id`
2. `anchor`

`name` не используется как fallback. Оно может быть display field, но не является стабильным traceability anchor.

`id` и `anchor` должны быть string scalar и проходить fragment grammar из раздела 2.1. Значение используется как fragment без нормализации: `id: payload-user_id` становится `#payload-user_id`, а не auto-slug от `name`.

Priority means first valid wins: если `id` есть, но не проходит fragment grammar, parser должен проверить `anchor`; если `anchor` валиден, используется `anchor`. Если оба отсутствуют или невалидны, nested `relations` block игнорируется.

Пример:

```yaml
type: API Endpoint
schema:
  fields:
    - id: payload-user_id
      name: user_id
      relations:
        writes_to:
          - target: tables/orders#col-customer_id
```

Результат:

```text
api/checkout#payload-user_id --writes_to--> tables/orders#col-customer_id
```

Если nested mapping содержит `relations`, но не содержит `id` или `anchor`, этот nested `relations` block игнорируется. Не нужно пытаться вывести source из YAML path, sequence index, map key или `name`.

Source context не наследуется от parent mapping. Если parent mapping имеет `id`, но child mapping содержит собственный `relations` без `id` или `anchor`, child relation block игнорируется:

```yaml
schema:
  fields:
    - id: parent-field
      constraints:
        relations:
          depends_on:
            - target: b#section
```

В примере выше `constraints.relations` не создает `a#parent-field --depends_on--> b#section`.

### 3.3. Relation block shape

Поддерживается только такая shape:

```yaml
relations:
  <relation_type>:
    - target: <relation-ref>
    - target: <relation-ref>
```

Правила:

* `relations` должен быть YAML mapping;
* relation value должен быть YAML sequence;
* каждый sequence item должен быть YAML mapping с non-empty string scalar `target`;
* string shorthand вроде `depends_on: [tables/orders]` в этой задаче не поддерживается;
* дополнительные поля внутри relation item игнорируются;
* после распознавания `relations` block parser не должен рекурсивно искать новые `relations` внутри relation item mappings;
* порядок relation types и entries сохраняется как в YAML;
* duplicate relation entries сохраняются;
* malformed relation blocks игнорируются без diagnostics.

## 4. Bundle API changes

### 4.1. Storage and traversal

`Bundle` должен строить semantic relation index при `LoadBundle`, аналогично текущему Markdown link graph, но отдельно от `outbound` и `backlinks`.

Добавить метод:

```go
func (b *Bundle) SemanticLinksFrom(id ConceptID) []Relation
```

Правила:

* nil bundle возвращает `nil`;
* unknown concept id возвращает `nil`;
* returned slice должен быть copy, как `LinksFrom`;
* traversal over YAML frontmatter - deterministic depth-first over mapping/sequence nodes;
* top-level source context - current concept id without fragment;
* nested mapping with valid `id` or `anchor` sets source only for a `relations` block directly on the same mapping;
* child mappings do not inherit source context from parent mappings;
* only valid `Relation` values are stored;
* `LinksFrom`, `Backlinks`, `BrokenLinks` and `ValidateBundle` не должны включать semantic relations.

### 4.2. Validation behavior

В этой задаче `validate --check-links` продолжает проверять только Markdown links.

Semantic relation validation intentionally out of scope:

* missing target concept in `relations` is not an error, warning, or info diagnostic;
* missing target fragment is not checked;
* malformed relation block is ignored;
* invalid predicate name is ignored.

Причина: текущая OKF v0.1 conformance допускает producer-defined frontmatter extensions. Включение semantic relations в conformance потребует отдельного `--check-relations` или spec version change, но это отдельная задача.

## 5. `okf graph` export contract

`cmd/okf/main.go` должен делать два независимых прохода для каждого concept:

1. existing Markdown references через `bundle.LinksFrom(concept.ID)`;
2. semantic relations через `bundle.SemanticLinksFrom(concept.ID)`.

Ordering rule для всех форматов: внутри каждого concept сначала выводятся existing Markdown references в текущем порядке, затем semantic relations в порядке `SemanticLinksFrom`. Сортировка relation types, targets или source refs не добавляется.

### 5.1. Text format

Default `text` output должен включать semantic relations, но не менять строки Markdown links.

Existing Markdown lines stay as-is:

```text
a
  -> b
  -x missing
```

Semantic lines:

```text
<source-ref>
  => <relation_type> <target-ref>
  =x <relation_type> <target-ref>
```

`=>` используется, когда `TargetExists == true`; `=x` используется, когда target concept missing.

Если у concept есть только field-level semantic relation, header должен быть field source ref:

```text
a#field1
  => writes_to b#col-2
```

Text grouping rule:

* если у concept есть Markdown links, сначала печатается текущий `concept.ID` header и текущие Markdown lines;
* затем renderer проходит `SemanticLinksFrom` строго по порядку;
* если source текущей relation отличается от последнего напечатанного header, печатается новый header `relation.Source.String()`;
* header может повториться, если relation order возвращается от field-level source к document-level source;
* renderer не должен переставлять document-level semantic relations перед field-level semantic relations ради группировки.

Example when `schema` appears before top-level `relations` in frontmatter:

```text
a
  -> b
a#field1
  => writes_to b#col-2
a
  => depends_on b#section-1
```

### 5.2. DOT format

Current Markdown DOT edges сохраняются:

```dot
"a" -> "b";
"a" -> "missing" [style=dashed, color=red];
```

Semantic edges добавляются как отдельные edges с label:

```dot
"a" -> "b#section-1" [label="depends_on"];
"a#field1" -> "b#col-2" [label="writes_to"];
```

Missing semantic target concept должен использовать тот же broken style plus label:

```dot
"a" -> "missing#col" [label="depends_on", style=dashed, color=red];
```

DOT labels и node ids должны экранироваться штатным `%q`, как текущий renderer.

### 5.3. Mermaid format

Current Markdown Mermaid edges сохраняются:

```mermaid
graph LR
  n0["a"] --> n1["b"]
  n0["a"] -.->|"404"| n2["missing"]
```

Semantic edges используют текущий `mermaidNodeAllocator` и labels:

```mermaid
graph LR
  n0["a"] -->|"depends_on"| n1["b#section-1"]
  n2["a#field1"] -->|"writes_to"| n3["b#col-2"]
```

Missing semantic target concept:

```mermaid
  n0["a"] -.->|"depends_on 404"| n4["missing#col"]
```

`bundle:` prefix в Mermaid labels не добавляется. Labels должны проходить через существующий `mermaidLabel`.

### 5.4. N-Triples format

Existing concept and Markdown reference triples сохраняются.

Для semantic relation refs нужен новый helper, отличающий data `#` внутри concept id от subresource fragment delimiter:

```go
func ntriplesRelationRefIRI(ref okf.RelationRef) string {
    base := ntriplesBundlePrefix + url.PathEscape(ref.ID.String())
    if ref.Fragment != "" {
        base += "#" + url.PathEscape(ref.Fragment)
    }
    return ntriplesIRI(base)
}
```

Правила:

* concept id часть кодируется так же, как сейчас: `url.PathEscape(ref.ID.String())`;
* slash в nested concept id остается encoded as `%2F`;
* `#` сохраняется только как delimiter между encoded concept id и encoded fragment;
* пробелы, Unicode и unsafe chars внутри fragment кодируются через `url.PathEscape`;
* predicate IRI = `https://okf.io/ontology/v0.1#` + relation type;
* semantic relation triples выводятся после Markdown reference triples текущего concept;
* missing semantic target concept все равно выводится как edge triple;
* duplicate relation entries сохраняются.

Пример:

```text
<local:bundle:a> <https://okf.io/ontology/v0.1#depends_on> <local:bundle:b#section-1> .
<local:bundle:a#field1> <https://okf.io/ontology/v0.1#writes_to> <local:bundle:b#col-2> .
<local:bundle:api%2Fcheckout#payload-user_id> <https://okf.io/ontology/v0.1#writes_to> <local:bundle:tables%2Forders#col-customer_id> .
```

Если relation source имеет fragment, renderer также должен вывести subresource facts один раз per source ref:

```text
<local:bundle:a#field1> <http://www.w3.org/1999/02/22-rdf-syntax-ns#type> <https://okf.io/ontology/v0.1#SubResource> .
<local:bundle:a#field1> <https://okf.io/ontology/v0.1#is_part_of> <local:bundle:a> .
```

Subresource facts выводятся перед первыми relation triples этого source ref. Target-only subresources не требуют отдельного class triple.

### 5.5. JSON-LD format

Current JSON-LD concept node contract сохраняется:

```json
{
  "@id": "bundle:a",
  "@type": "okf:Concept",
  "references": [
    {
      "@type": "okf:Reference",
      "target": "bundle:b",
      "exists": true
    }
  ]
}
```

Для dynamic relation predicates renderer может заменить fixed `jsonldNode` struct на map-based node builder, но output для existing fields должен остаться backward-compatible.

Semantic document-level relations добавляются на concept node:

```json
{
  "@id": "bundle:a",
  "@type": "okf:Concept",
  "depends_on": [
    {
      "@id": "bundle:b#section-1",
      "exists": true
    }
  ]
}
```

Semantic field-level relations добавляют отдельный subresource node в `@graph`:

```json
{
  "@id": "bundle:a#field1",
  "@type": "okf:SubResource",
  "is_part_of": {
    "@id": "bundle:a"
  },
  "writes_to": [
    {
      "@id": "bundle:b#col-2",
      "exists": true
    }
  ]
}
```

Rules:

* subresource nodes are top-level `@graph` nodes, not nested arrays inside concept node;
* one subresource node per unique source ref with fragment;
* missing target concept uses `"exists": false`;
* relation target id uses `"bundle:" + relation.Target.String()`;
* dynamic relation keys are added to `@context` as `"<relation_type>": {"@id": "okf:<relation_type>", "@type": "@id"}`;
* `is_part_of` is added to `@context` as `{"@id": "okf:is_part_of", "@type": "@id"}`;
* `SubResource` class does not need a separate context key because `okf:SubResource` uses existing `okf` prefix;
* tests should parse JSON and assert structure, not compare raw property ordering.

## 6. Documentation updates

Обновить public docs и skill docs синхронно.

Files:

* `README.md`
* `README.ru.md`
* `docs/index.md`
* `docs/ru/index.md`
* `docs/validator.md`
* `docs/ru/validator.md`
* `docs/skill.md`
* `docs/ru/skill.md`
* `skills/open-knowledge-format/SKILL.md`
* `skills/open-knowledge-format/references/spec-v01.md`
* `skills/open-knowledge-format/references/examples.md`
* `skills-lock.json`, if the repository skill packaging workflow requires hash refresh after skill content changes

Documentation requirements:

* explain dual-layer graph: Markdown references for human navigation, YAML relations for strict semantic dependencies;
* document relation ref grammar and the fact that targets are OKF concept refs, not Markdown paths;
* document explicit nested source anchors via `id` or `anchor`;
* document that `validate --check-links` does not validate semantic relations in this task;
* show text snippets for Mermaid, JSON-LD and N-Triples; do not add screenshots;
* in skill instructions, tell agents to use `relations` for impact analysis and field-level traceability, but not to infer field anchors from display `name`;
* keep docs honest about missing-target behavior: graph export preserves semantic edges even if the target concept is absent.
* if `skills-lock.json` is refreshed, use the repo's skill packaging workflow; do not hand-edit an invented hash.

## 7. Test plan

### 7.1. Library tests

Add focused tests in `okf/relations_test.go` or `okf/bundle_test.go`.

Required cases:

* top-level relation returns `Source=a`, `Type=depends_on`, `Target=b#section-1`, `TargetExists=true`;
* top-level `id` or `anchor` producer metadata does not override document-level source;
* nested mapping with `id: field1` returns `Source=a#field1`;
* nested mapping with only `name: field1` is ignored;
* `anchor` works when `id` is absent;
* valid `id` wins over valid `anchor` when both exist;
* invalid `id` falls back to valid `anchor`;
* malformed `relations` blocks inside syntactically valid YAML frontmatter are ignored without `LoadBundle` error;
* invalid relation type and reserved relation type are ignored;
* reserved relation types `okf` and `bundle` are ignored and cannot override JSON-LD context prefixes;
* invalid targets (`/b.md`, `b.md`, `tables/orders.md`, `../b`, `#section`, `https://example.com`, `b#`, `b#a#c`, `b# section`, `b#section<space>`, `a/`, `a//b`, `a/./b`) are ignored;
* missing target concept relation is returned with `TargetExists=false`;
* duplicate relation entries are preserved;
* child mapping with `relations` but without own `id`/`anchor` does not inherit parent source anchor;
* `SemanticLinksFrom` returns a defensive copy;
* `LinksFrom`, `Backlinks`, `BrokenLinks` remain Markdown-only.

### 7.2. CLI graph tests

Add CLI tests in `cmd/okf/main_test.go` using a dedicated helper bundle, not `fixtures/**/manifest.yaml`.

Fixture contents:

* `a.md` with Markdown link `[b](b.md)`;
* top-level `relations.depends_on[0].target: b#section-1`;
* nested `schema.fields[0].id: field1`;
* nested `schema.fields[0].relations.writes_to[0].target: b#col-2`;
* a duplicate relation entry;
* one missing semantic target `missing#col`;
* `b.md` with normal frontmatter/body.

Required assertions:

* `text` output contains existing Markdown `-> b` and semantic `=> depends_on b#section-1`;
* `text` output uses `=x` for missing semantic target;
* `text` output preserves `SemanticLinksFrom` order when a field-level relation appears before a top-level relation in frontmatter;
* `dot` output keeps Markdown edge format and adds labeled semantic edges;
* `dot` output uses `[label="...", style=dashed, color=red]` for missing semantic target;
* `mermaid` output keeps existing Markdown solid edge and adds labeled semantic edge;
* `mermaid` output uses `relation_type 404` label for missing semantic target;
* `json-ld` output preserves current `references` object shape;
* `json-ld` output contains document-level relation on concept node;
* `json-ld` output contains field-level relation on separate `okf:SubResource` node;
* `json-ld` output records `"exists": false` for missing semantic target;
* `ntriples` output contains semantic relation triples;
* `ntriples` output emits `okf:SubResource` and `okf:is_part_of` facts once per source subresource;
* `ntriples` output keeps current concept id escaping and uses `#` only as relation fragment delimiter;
* the local N-Triples test parser/helper is updated so raw `#` is allowed only as the semantic relation fragment delimiter in `local:bundle:` IRIs, while concept-id data `#` still must be encoded as `%23`;
* duplicate semantic relation entry appears twice in each graph format where edges are line-oriented.

### 7.3. Validator/documentation tests

Required assertions:

* `ValidateBundle(root, &ValidatorConfig{CheckLinks: true})` does not report semantic missing target concept;
* malformed `relations` block inside syntactically valid YAML frontmatter does not make base conformance fail;
* syntactically invalid YAML frontmatter remains a parse/conformance error;
* existing fixture-driven validator tests continue passing.

### 7.4. Verification commands

Run:

```sh
go test ./...
go vet ./...
go build -o /tmp/okf-task05 ./cmd/okf
```

Build artifacts must not be left in the repository root.
~~~
