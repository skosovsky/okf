---
id: 0003
title: "JSON-LD формат для `okf graph`"
status: done
priority: medium
created: 2026-06-21
---

## Зачем

Сохранить требования ранних версий и основание для регрессионных проверок.

## Что сделать

JSON-LD формат для `okf graph`. Полный текст приведён ниже.

## Критерии готовности

См. раздел «7. Acceptance» исходного ТЗ.

## Заметки

Архив task03.md. [Ревизия для сверки](https://github.com/skosovsky/okf/commit/23b5b11).

~~~markdown
# Техническое задание: JSON-LD формат для `okf graph`

## 1. Цель и границы

Добавить формат `json-ld` (JSON for Linked Data) в существующую команду `okf graph`.

Пользовательский сценарий: получить валидный JSON-LD документ из графа внутренних OKF-ссылок, чтобы импортировать bundle в graph tooling, semantic-web pipelines, Neo4j/Memgraph adapters или agent harness без парсинга текстовых форматов `text`, `dot` и `mermaid`.

Границы задачи:

* не менять поведение `validate`, `info`, `index`, `parse` и `fmt`;
* не менять существующие форматы `text`, `dot`, `mermaid` и legacy alias `--dot`;
* не добавлять JSON-LD validation engine или RDF processor;
* не выполнять семантическую нормализацию OKF `type`, `resource`, `timestamp`;
* не собирать citations в `okf graph`: этот формат описывает только graph of internal concept references;
* генерировать JSON только через `encoding/json`, без ручной сборки строк.

## 2. CLI-контракт (`cmd/okf/main.go`)

Расширить текущую реализацию `graph`, которая уже использует `parseGraphArgs`.

### 2.1. Форматы

Добавить новый формат:

```go
const (
    graphFormatText    graphFormat = "text"
    graphFormatDOT     graphFormat = "dot"
    graphFormatMermaid graphFormat = "mermaid"
    graphFormatJSONLD  graphFormat = "json-ld"
)
```

`parseGraphArgs` должен принимать `json-ld` во всех уже поддержанных формах:

```sh
okf graph <bundle> -format json-ld
okf graph <bundle> -format=json-ld
okf graph -format json-ld <bundle>
okf graph -format=json-ld <bundle>
```

Существующие правила из task02 сохраняются:

* `--dot` остается alias для `-format dot`;
* `--dot=true` конфликтует с `-format json-ld`;
* `--dot=false` не переопределяет `-format json-ld`;
* `--` продолжает завершать разбор graph-флагов;
* неизвестный формат возвращает `unsupported graph format: <value>`.

### 2.2. Dispatch

В `cmdGraph` добавить ветку:

```go
case graphFormatJSONLD:
    if err := renderGraphJSONLD(stdout, bundle); err != nil {
        return 0, err
    }
```

`run()` уже централизованно печатает `error: ...` в `stderr` и возвращает exit code `1`, поэтому renderer не должен писать в `stderr` самостоятельно.

## 3. JSON-LD контракт

JSON-LD документ должен иметь верхнеуровневые ключи `@context` и `@graph`.

### 3.1. Структуры

Определить структуры в `cmd/okf/main.go` или в отдельном файле `cmd/okf/jsonld.go`, если `main.go` становится слишком большим.

```go
type jsonldDocument struct {
    Context map[string]any `json:"@context"`
    Graph   []jsonldNode   `json:"@graph"`
}

type jsonldNode struct {
    ID          string      `json:"@id"`
    Kind        string      `json:"@type"`
    OKFType     string      `json:"type,omitempty"`
    Title       string      `json:"title,omitempty"`
    Description string      `json:"description,omitempty"`
    Resource    string      `json:"resource,omitempty"`
    Tags        []string    `json:"tags,omitempty"`
    Timestamp   string      `json:"timestamp,omitempty"`
    References  []jsonldReference `json:"references,omitempty"`
}

type jsonldReference struct {
    Kind   string `json:"@type"`
    Target string `json:"target"`
    Exists bool   `json:"exists"`
}
```

Правила:

* `@type` не должен получать значение OKF frontmatter field `type`. JSON-LD `@type` фиксирует класс узла: `"okf:Concept"`.
* OKF frontmatter field `type` сериализуется отдельным JSON key `"type"` и мапится в context на `okf:type`.
* `omitempty` обязателен для всех optional strings и optional arrays.
* `jsonldReference` является reified edge object, а не JSON-LD node reference на target concept. Это нужно, чтобы `exists` описывал именно связь из source concept, а не целевой concept.
* `jsonldReference.Kind` всегда `"okf:Reference"`.
* `jsonldReference.Exists` не использует `omitempty`, потому что `false` для dangling edge является частью контракта.
* `@graph` не использует `omitempty`: для empty bundle выводится пустой массив `[]`.

### 3.2. Context

Контекст фиксирован:

```go
doc.Context = map[string]any{
    "okf":         "https://okf.io/ontology/v0.1#",
    "bundle":      "local:bundle:",
    "type":        "okf:type",
    "title":       "okf:title",
    "description": "okf:description",
    "resource":    "okf:resource",
    "tags":        "okf:tags",
    "timestamp":   "okf:timestamp",
    "references":  "okf:references",
    "target":      map[string]string{"@id": "okf:target", "@type": "@id"},
    "exists":      "okf:exists",
}
```

`resource` и `timestamp` не получают JSON-LD type coercion. Renderer не должен превращать graph output в validation layer: если `resource` или `timestamp` не соответствуют strict rules, это остается ответственностью `okf validate --strict`.

## 4. Mapping rules (`renderGraphJSONLD`)

Сигнатура:

```go
func renderGraphJSONLD(stdout io.Writer, bundle *okf.Bundle) error
```

### 4.1. Узлы

Renderer создает один `jsonldNode` для каждого успешно parsed concept из `bundle.Concepts()`.

Начальная сборка документа должна инициализировать `Graph` как non-nil slice, чтобы empty bundle сериализовался как `[]`, а не `null`:

```go
concepts := bundle.Concepts()
doc := jsonldDocument{
    Context: jsonldContext(),
    Graph:   make([]jsonldNode, 0, len(concepts)),
}
```

Правила:

1. Порядок узлов совпадает с `bundle.Concepts()` и остается детерминированным.
2. `ID`: `"bundle:" + concept.ID.String()`.
3. `Kind`: всегда `"okf:Concept"`.
4. `OKFType`: установить из `concept.Document.Frontmatter.Type()` только если accessor вернул `ok == true`; иначе ключ `"type"` не выводится.
5. `Title`: `concept.Document.Frontmatter.Title()`.
6. `Description`: `concept.Document.Frontmatter.Description()`.
7. `Resource`: `concept.Document.Frontmatter.Resource()`.
8. `Timestamp`: `concept.Document.Frontmatter.Timestamp()`.
9. `Tags`: `concept.Document.Frontmatter.Tags()`.

Scalar frontmatter accessors возвращают `(string, bool)`, поэтому renderer должен явно unwrap-ить optional values:

```go
fm := concept.Document.Frontmatter
node := jsonldNode{
    ID:   "bundle:" + concept.ID.String(),
    Kind: "okf:Concept",
}
if value, ok := fm.Type(); ok {
    node.OKFType = value
}
if value, ok := fm.Title(); ok {
    node.Title = value
}
if value, ok := fm.Description(); ok {
    node.Description = value
}
if value, ok := fm.Resource(); ok {
    node.Resource = value
}
if value, ok := fm.Timestamp(); ok {
    node.Timestamp = value
}
if tags := fm.Tags(); len(tags) > 0 {
    node.Tags = tags
}
```

`LoadBundle` может загрузить syntactically parsed, но non-conformant concept без OKF `type`. Такой concept все равно попадает в graph как `"@type": "okf:Concept"`, но без JSON key `"type"`.

Unparseable `.md` файлы в graph не попадают, как и в текущих `text`/`dot`/`mermaid` форматах. Parse diagnostics остаются зоной `okf validate` и `okf info`.

### 4.2. References

Для каждого concept получить ссылки через:

```go
links := bundle.LinksFrom(concept.ID)
```

Правила:

* порядок references совпадает с `LinksFrom`;
* дубликаты не удаляются, чтобы JSON-LD сохранял тот же edge stream, что и существующие graph renderers;
* existing internal link сериализуется как `jsonldReference{Kind: "okf:Reference", Target: "bundle:" + link.Target.String(), Exists: true}`;
* dangling internal link сериализуется как `jsonldReference{Kind: "okf:Reference", Target: "bundle:" + link.Target.String(), Exists: false}`;
* external links, fragment-only links, directory links и ссылки, которые не удалось привести к `ConceptID`, не попадают в `references`, потому что `Link.Resolve` не добавляет их в `LinksFrom`.

### 4.3. Вывод

Renderer должен:

1. собрать `jsonldDocument`;
2. вызвать `json.MarshalIndent(doc, "", "  ")`;
3. записать bytes в `stdout` и проверить ошибку;
4. записать trailing newline `\n` в `stdout` и проверить ошибку;
5. вернуть ошибку marshal/write через `error`, без самостоятельной записи в `stderr`.

Нельзя игнорировать ошибку и нельзя возвращать пустой stdout при ошибке сериализации. Да, `MarshalIndent` на этих структурах почти не падает, но контракт должен быть аккуратным, а не "ну вроде не должно".

Empty bundle output должен быть валидным JSON-LD:

```json
{
  "@context": {
    "...": "..."
  },
  "@graph": []
}
```

## 5. Тесты (`cmd/okf/main_test.go`)

Тесты должны сохранять AAA-структуру.

### 5.1. CLI happy path

В `TestRunValidateInfoAndGraph` или отдельном тесте добавить:

```go
jsonldCode, jsonldOut, jsonldErr := runCommand("graph", root, "-format", "json-ld")
jsonldEqualsCode, jsonldEqualsOut, jsonldEqualsErr := runCommand("graph", root, "-format=json-ld")
```

Проверить:

* оба вызова возвращают `code == 0`;
* `stderr == ""`;
* оба stdout являются валидным JSON;
* оба stdout эквивалентны после `json.Unmarshal`;
* stdout заканчивается на `\n`;
* `@context` содержит ключи `okf`, `bundle`, `references`, `target`, `exists`;
* `@graph` содержит узлы `bundle:a` и `bundle:b` из `sampleBundle`.

Добавить один smoke test для prefix-формы, чтобы новый формат явно покрывал тот же parser contract, что и `mermaid`:

```go
jsonldPrefixCode, jsonldPrefixOut, jsonldPrefixErr := runCommand("graph", "-format", "json-ld", root)
```

Проверить `code == 0`, `stderr == ""` и JSON-equivalence с suffix-form output.

Также покрыть long flag forms:

```go
jsonldLongCode, jsonldLongOut, jsonldLongErr := runCommand("graph", root, "--format", "json-ld")
jsonldLongEqualsCode, jsonldLongEqualsOut, jsonldLongEqualsErr := runCommand("graph", root, "--format=json-ld")
```

Проверить `code == 0`, `stderr == ""` и JSON-equivalence с suffix-form output.

### 5.2. Semantic contract

Через `json.Unmarshal` в test-local struct или `map[string]any` проверить:

* узел `bundle:a` имеет `"@type": "okf:Concept"`;
* узел `bundle:a` имеет `"type": "Note"`;
* узел `bundle:a` имеет `"title": "A"`;
* узел `bundle:a` имеет `"description": "Alpha"`;
* узел `bundle:a` имеет `"resource": "https://example.com/a"`;
* узел `bundle:a` имеет `"timestamp": "2026-06-21T00:00:00Z"`;
* узел `bundle:a` имеет `"tags": ["alpha"]`;
* `references` узла `bundle:a` содержит `{"@type": "okf:Reference", "target": "bundle:b", "exists": true}`;
* `references` узла `bundle:a` содержит `{"@type": "okf:Reference", "target": "bundle:missing", "exists": false}`;
* узел `bundle:b` присутствует даже если у него нет outgoing links.

Не проверять порядок ключей JSON-объектов строковыми contains-assertions. Порядок ключей в JSON не является частью контракта.

Добавить отдельный empty-bundle test:

* создать пустую временную директорию;
* выполнить `runCommand("graph", root, "-format", "json-ld")`;
* проверить `code == 0` и валидный JSON;
* проверить, что decoded `@graph` является non-nil zero-length slice, то есть output содержит JSON array `[]`, а не `null`.

### 5.3. Omitempty и non-conformant parsed concepts

Добавить отдельный тест с bundle:

* `a.md` с валидным frontmatter только `type: Note`, без links;
* `no-type.md` с syntactically valid frontmatter без `type`, например `title: No Type`;
* `bad.md` с точно заданным unparseable frontmatter: `"---\ntype: [\n---\nBody.\n"`.

Проверить:

* `a.md` попадает в `@graph`;
* у `a.md` отсутствуют ключи `"references"` и `"tags"`;
* `no-type.md` попадает в `@graph` как `"@type": "okf:Concept"`, но без ключа `"type"`;
* `bad.md` не попадает в `@graph`;
* команда возвращает `code == 0`, потому что `okf graph` сейчас не является validation gate.

### 5.4. Link filtering

Добавить тест, где concept содержит:

* existing internal link;
* duplicate internal link на тот же target;
* dangling internal link;
* external `https://...`;
* fragment-only `#section`;
* directory link `subdir/`.

Проверить, что:

* в `references` попали только internal concept references: existing, duplicate existing и dangling;
* оба одинаковых `references` entry для duplicate internal link сохранены в output array и не дедуплицированы;
* external, fragment-only и directory links отсутствуют в `references`.

### 5.5. JSON escaping

Добавить тест с Concept ID и metadata, содержащими кавычки, `]`, `&`, Unicode и tab/newline в YAML string values.

Проверить:

* output успешно парсится через `json.Unmarshal`;
* decoded values совпадают с исходными values;
* тест не требует ручных escape-последовательностей в stdout, потому что escaping является ответственностью `encoding/json`.

### 5.6. CLI errors

Расширить существующие graph error tests:

* `runCommand("graph", root, "--dot", "-format", "json-ld")` возвращает `code == 1` и stderr содержит `cannot use --dot with -format=json-ld`;
* `runCommand("graph", root, "--dot=false", "-format=json-ld")` возвращает JSON-LD, а не DOT;
* неизвестный формат и missing bundle остаются без изменений.

### 5.7. Renderer write errors

Добавить direct unit test для `renderGraphJSONLD` с writer, который возвращает ошибку на `Write`.

Проверить:

* renderer возвращает non-nil error;
* renderer не panic-ит;
* ошибка не пишется самим renderer в `stderr`, потому что `stderr` принадлежит общему `run()` wrapper.
* отдельный writer должен успешно принять JSON bytes, но вернуть ошибку на записи trailing newline; renderer должен вернуть эту ошибку.

## 6. Документация и help output

Обновить discoverability:

* `usage` в `cmd/okf/main.go`: `-format text|dot|mermaid|json-ld`;
* `README.md` и `README.ru.md`: добавить пример `okf graph <bundle> -format json-ld`;
* `docs/validator.md` и `docs/ru/validator.md`: добавить `json-ld` в список graph formats;
* `docs/index.md` и `docs/ru/index.md`: обновить краткое перечисление graph output formats.
* `docs/skill.md`, `docs/ru/skill.md` и `skills/open-knowledge-format/SKILL.md`: добавить `json-ld` там, где перечисляются graph formats.

Документационные изменения не должны менять validation contract.

## 7. Acceptance

Работа считается готовой, когда:

* `go test ./...` проходит;
* `go run ./cmd/okf graph fixtures/spec-minimal -format json-ld` печатает валидный JSON с `@context` и `@graph`;
* `go run ./cmd/okf graph fixtures/spec-minimal -format json-ld` не печатает ничего в `stderr`;
* `go run ./cmd/okf graph fixtures/spec-minimal --dot` по-прежнему печатает DOT;
* `go run ./cmd/okf graph fixtures/spec-minimal -format mermaid` по-прежнему печатает Mermaid.
~~~
