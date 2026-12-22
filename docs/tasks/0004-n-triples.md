---
id: 0004
title: "N-Triples формат для `okf graph`"
status: done
priority: medium
created: 2026-06-22
---

## Зачем

Сохранить требования ранних версий и основание для регрессионных проверок.

## Что сделать

N-Triples формат для `okf graph`. Полный текст приведён ниже.

## Критерии готовности

См. раздел «7. Acceptance» исходного ТЗ.

## Заметки

Архив task04.md. [Ревизия для сверки](https://github.com/skosovsky/okf/commit/23b5b11).

~~~markdown
# Техническое задание: N-Triples формат для `okf graph`

## 1. Цель и границы

Добавить формат `ntriples` в существующую команду `okf graph`.

Пользовательский сценарий: получить потоковый RDF/N-Triples export внутренних OKF-связей и базовой metadata, пригодный для bulk load в RDF/graph tooling, shell processing и agent harness без парсинга JSON-LD.

Границы задачи:

* не менять поведение `validate`, `info`, `index`, `parse` и `fmt`;
* не менять существующие форматы `text`, `dot`, `mermaid`, `json-ld` и legacy alias `--dot`;
* не добавлять RDF parser/serializer dependency;
* не добавлять aliases `nt`, `n-triples` или `n-triple`: единственное новое значение формата - `ntriples`;
* не выполнять semantic validation metadata внутри `okf graph`;
* не превращать `resource` или `timestamp` в typed RDF literals или IRIs: эти поля выводятся как string literals, как и в JSON-LD renderer.

## 2. CLI-контракт (`cmd/okf/main.go`)

Расширить текущую реализацию `graph`, которая уже использует `parseGraphArgs`.

### 2.1. Форматы

Добавить новый формат:

```go
const (
    graphFormatText     graphFormat = "text"
    graphFormatDOT      graphFormat = "dot"
    graphFormatMermaid  graphFormat = "mermaid"
    graphFormatJSONLD   graphFormat = "json-ld"
    graphFormatNTriples graphFormat = "ntriples"
)
```

`parseGraphArgs` должен принимать `ntriples` во всех уже поддержанных формах:

```sh
okf graph <bundle> -format ntriples
okf graph <bundle> -format=ntriples
okf graph -format ntriples <bundle>
okf graph -format=ntriples <bundle>
okf graph <bundle> --format ntriples
okf graph <bundle> --format=ntriples
```

Существующие правила сохраняются:

* `--dot` остается alias для `-format dot`;
* `--dot=true` конфликтует с `-format ntriples`;
* `--dot=false` не переопределяет `-format ntriples`;
* `--` продолжает завершать разбор graph-флагов;
* неизвестный формат возвращает `unsupported graph format: <value>`;
* команда по-прежнему требует ровно один `<bundle>`.

### 2.2. Dispatch

В `cmdGraph` добавить ветку:

```go
case graphFormatNTriples:
    if err := renderGraphNTriples(stdout, bundle); err != nil {
        return 0, err
    }
```

`run()` уже централизованно печатает `error: ...` в `stderr` и возвращает exit code `1`, поэтому renderer не должен писать в `stderr` самостоятельно.

## 3. N-Triples контракт

N-Triples output состоит только из строк вида:

```text
<subject-iri> <predicate-iri> <object-iri-or-literal> .
```

Каждая triple занимает одну строку и заканчивается ` .\n`. Пустые строки не выводятся.

### 3.1. Namespaces

В N-Triples нет `@context` и prefix declarations, поэтому output должен использовать полные IRIs в каждой строке.

Константы:

```go
const (
    ntriplesOntologyPrefix = "https://okf.io/ontology/v0.1#"
    ntriplesBundlePrefix   = "local:bundle:"
    ntriplesRDFType        = "http://www.w3.org/1999/02/22-rdf-syntax-ns#type"
)
```

`local:bundle:` используется как локальная absolute IRI scheme для bundle-scoped concept IDs. Это не HTTP URL и не должен резолвиться в сеть.

### 3.2. Concept IRI encoding

Concept ID нельзя вставлять в `<...>` как raw string: OKF допускает пробелы, Unicode, `#`, `?`, кавычки и другие символы в path segments.

Правило:

* subject/object IRI строится как `<local:bundle:` + `url.PathEscape(conceptID.String())` + `>`;
* `url.PathEscape` применяется ко всему `ConceptID.String()`, а не к отдельным сегментам;
* slash внутри nested Concept ID сознательно кодируется как `%2F`, то есть `datasets/sales` становится `<local:bundle:datasets%2Fsales>`;
* renderer не должен оставлять внутри IRI raw characters, запрещенные N-Triples `IRIREF`: whitespace/control chars `#x00-#x20`, `<`, `>`, `"`, `{`, `}`, `|`, `^`, backtick (U+0060), `\`;
* renderer также не должен оставлять raw `#` или `?` внутри `local:bundle:` concept IRIs, потому что в Concept ID они являются data, а в IRI меняют смысл fragment/query; `url.PathEscape` должен кодировать их как data.

Helper:

```go
func ntriplesConceptIRI(id okf.ConceptID) string {
    return "<" + ntriplesBundlePrefix + url.PathEscape(id.String()) + ">"
}
```

### 3.3. Literal escaping

Не использовать `fmt %q`, `strconv.Quote` или ручной `strings.Replace` как единственный механизм escaping. Go string quoting допускает escapes вроде `\a` и `\v`, которые не являются N-Triples string escapes.

Нужен отдельный helper `ntriplesLiteral(value string) string`, который:

* оборачивает output в двойные кавычки;
* экранирует `\` как `\\`;
* экранирует `"` как `\"`;
* экранирует tab/newline/carriage return/form feed/backspace как `\t`, `\n`, `\r`, `\f`, `\b`;
* остальные control characters выводит через `\u00XX`;
* Unicode printable characters оставляет как UTF-8, не превращая весь текст в ASCII escape soup;
* не пишет raw newline или tab внутрь literal.

Минимальный алгоритм:

```go
func ntriplesLiteral(value string) string {
    var b strings.Builder
    b.WriteByte('"')
    for _, r := range value {
        switch r {
        case '\\':
            b.WriteString(`\\`)
        case '"':
            b.WriteString(`\"`)
        case '\t':
            b.WriteString(`\t`)
        case '\n':
            b.WriteString(`\n`)
        case '\r':
            b.WriteString(`\r`)
        case '\f':
            b.WriteString(`\f`)
        case '\b':
            b.WriteString(`\b`)
        default:
            if r < 0x20 {
                fmt.Fprintf(&b, `\u%04X`, r)
                continue
            }
            b.WriteRune(r)
        }
    }
    b.WriteByte('"')
    return b.String()
}
```

## 4. Mapping rules (`renderGraphNTriples`)

Сигнатура:

```go
func renderGraphNTriples(stdout io.Writer, bundle *okf.Bundle) error
```

Renderer должен писать triples потоково и возвращать write errors.

### 4.1. Узлы

Renderer создает facts для каждого успешно parsed concept из `bundle.Concepts()`.

Правила:

1. Порядок concepts совпадает с `bundle.Concepts()`.
2. Для каждого concept всегда выводится class triple:

   ```text
   <local:bundle:a> <http://www.w3.org/1999/02/22-rdf-syntax-ns#type> <https://okf.io/ontology/v0.1#Concept> .
   ```

3. OKF frontmatter field `type` не смешивается с RDF class triple. Оно выводится отдельным literal predicate `<https://okf.io/ontology/v0.1#type>`, если accessor `Type()` вернул `ok == true`.
4. Optional scalar metadata выводятся только если соответствующий accessor вернул значение:
   * `title` -> `<https://okf.io/ontology/v0.1#title>`
   * `description` -> `<https://okf.io/ontology/v0.1#description>`
   * `resource` -> `<https://okf.io/ontology/v0.1#resource>`
   * `timestamp` -> `<https://okf.io/ontology/v0.1#timestamp>`
5. `tags` выводятся отдельной triple на каждый tag:

   ```text
   <local:bundle:a> <https://okf.io/ontology/v0.1#tags> "alpha" .
   ```

6. Unknown producer-defined frontmatter keys не выводятся. У них нет стабильного OKF ontology predicate.
7. `okf_version` в concept frontmatter не получает special handling и не выводится.
8. Unparseable `.md` files не попадают в N-Triples output, как и в текущие `text`/`dot`/`mermaid`/`json-ld` форматы.
9. Syntactically parsed, но non-conformant concept без OKF `type`, все равно получает RDF class triple with `<http://www.w3.org/1999/02/22-rdf-syntax-ns#type>` and `<https://okf.io/ontology/v0.1#Concept>`.

### 4.2. References

Для каждого concept получить ссылки через:

```go
links := bundle.LinksFrom(concept.ID)
```

Правила:

* порядок references совпадает с `LinksFrom`;
* дубликаты не удаляются;
* existing и dangling internal links оба выводятся как `<https://okf.io/ontology/v0.1#references>` edge к target concept IRI;
* `link.Exists` не выводится отдельной triple: N-Triples формат сохраняет edge stream, а не diagnostic metadata;
* external links, fragment-only links, directory links и ссылки, которые не удалось привести к `ConceptID`, не попадают в output, потому что `Bundle.LinksFrom` их не возвращает.

Пример:

```text
<local:bundle:a> <https://okf.io/ontology/v0.1#references> <local:bundle:b> .
<local:bundle:a> <https://okf.io/ontology/v0.1#references> <local:bundle:missing> .
```

### 4.3. Write errors

Каждая write operation должна проверять ошибку. Допустимо сделать helper:

```go
func writeNTriple(stdout io.Writer, subject, predicate, object string) error {
    _, err := fmt.Fprintf(stdout, "%s <%s> %s .\n", subject, predicate, object)
    return err
}
```

Renderer не должен panic-ить и не должен писать partial error reporting в `stderr`.

## 5. Тесты (`cmd/okf/main_test.go`)

Тесты должны сохранять AAA-структуру.

### 5.1. CLI happy path

В `TestRunValidateInfoAndGraph` или отдельном тесте добавить:

```go
ntriplesCode, ntriplesOut, ntriplesErr := runCommand("graph", root, "-format", "ntriples")
ntriplesEqualsCode, ntriplesEqualsOut, ntriplesEqualsErr := runCommand("graph", root, "-format=ntriples")
```

Проверить:

* оба вызова возвращают `code == 0`;
* `stderr == ""`;
* оба stdout одинаковые;
* stdout не пустой и заканчивается на `\n`;
* stdout содержит full-IRI class triple:
  `<local:bundle:a> <http://www.w3.org/1999/02/22-rdf-syntax-ns#type> <https://okf.io/ontology/v0.1#Concept> .`;
* stdout содержит full-IRI metadata predicates:
  `<https://okf.io/ontology/v0.1#type>`,
  `<https://okf.io/ontology/v0.1#title>`,
  `<https://okf.io/ontology/v0.1#description>`,
  `<https://okf.io/ontology/v0.1#resource>`,
  `<https://okf.io/ontology/v0.1#tags>`,
  `<https://okf.io/ontology/v0.1#timestamp>`;
* stdout содержит existing reference:
  `<local:bundle:a> <https://okf.io/ontology/v0.1#references> <local:bundle:b> .`;
* stdout содержит dangling reference:
  `<local:bundle:a> <https://okf.io/ontology/v0.1#references> <local:bundle:missing> .`.

Добавить prefix/long flag coverage:

```go
runCommand("graph", "-format", "ntriples", root)
runCommand("graph", root, "--format", "ntriples")
runCommand("graph", root, "--format=ntriples")
runCommand("graph", "--format", "ntriples", root)
runCommand("graph", "--format=ntriples", root)
```

Все эти вызовы должны давать тот же stdout, что suffix `-format ntriples`.

### 5.2. Contract parser test

Добавить `TestRunGraphNTriplesContract`.

Не использовать `strings.Split(line, " ")` для разбора triples: literal values могут содержать пробелы. Нужен regex или маленький scanner, который различает:

* subject IRI: `<[^>\s]+>`;
* predicate IRI: `<[^>\s]+>`;
* object: `<[^>\s]+>` или N-Triples literal;
* final ` .`.

Literal scanner должен принимать только валидные N-Triples escapes:

* `ECHAR`: `\t`, `\b`, `\n`, `\r`, `\f`, `\"`, `\'`, `\\`;
* `UCHAR`: `\uXXXX` или `\UXXXXXXXX` with hex digits;
* invalid Go-style escapes вроде `\a` и `\v` должны проваливать contract parser.

Минимальная проверка:

* при обходе `strings.SplitAfter(stdout, "\n")` тест должен пропускать только финальный empty item, который появляется из-за trailing newline;
* каждая непустая строка заканчивается на ` .\n`;
* subject и predicate всегда IRIs в `<...>`;
* predicate начинается с `https://okf.io/ontology/v0.1#` или равен RDF type IRI;
* object является IRI или literal;
* внутри IRI нет raw characters, запрещенных N-Triples `IRIREF`: whitespace/control chars `#x00-#x20`, `<`, `>`, `"`, `{`, `}`, `|`, `^`, backtick (U+0060), `\`;
* `local:bundle:` concept IRIs не содержат raw `#` или `?` из Concept ID; ontology/RDF IRIs могут содержать `#`, например `<https://okf.io/ontology/v0.1#Concept>`;
* output не содержит blank lines.

### 5.3. Semantic mapping

Через exact contains или parsed triples проверить:

В этом разделе `rdf:type`, `okf:Concept` и `okf:*` - semantic shorthand. Тестовые assertions должны проверять full IRI output, а не prefix notation.

* каждый parsed concept получает `<http://www.w3.org/1999/02/22-rdf-syntax-ns#type> <https://okf.io/ontology/v0.1#Concept>`;
* OKF `type` выводится literal predicate `<https://okf.io/ontology/v0.1#type>`, а не object IRI;
* `title`, `description`, `resource`, `timestamp` выводятся literal triples;
* tags выводятся отдельными triples и не собираются в JSON-like array;
* references выводятся как IRI objects;
* concept без outgoing links все равно получает RDF class triple;
* concept без OKF `type` не получает `<https://okf.io/ontology/v0.1#type>`, но получает RDF class triple;
* unparseable file не выводится.

### 5.4. IRI encoding

Добавить fixture/test с nested и сложными Concept IDs:

* `datasets/sales report.md`;
* `complex & "name]?#.md`;
* `unicode/тест.md`;
* link на `/datasets/sales report.md`.

Проверить:

* nested ID кодируется как `<local:bundle:datasets%2Fsales%20report>`;
* Unicode Concept ID проверяется через expected value, вычисленный тем же стандартным контрактом: `"<local:bundle:" + url.PathEscape("unicode/тест") + ">"`;
* пробелы, кавычки, `]`, `?`, `#` и Unicode внутри Concept ID percent-encoded according to `url.PathEscape`;
* raw `&` допускается, если его оставляет `url.PathEscape`: это валидный IRI character и не должен быть искусственно double-escaped;
* внутри `<...>` нет raw whitespace;
* references target использует тот же `ntriplesConceptIRI` encoding, что и subject.

### 5.5. Literal escaping

Добавить `TestRunGraphNTriplesEscapesLiterals`.

Frontmatter values должны покрывать:

* quote: `"`;
* backslash: `\`;
* newline;
* tab;
* carriage return;
* bell/control char U+0007;
* vertical tab/control char U+000B;
* Unicode text.

Проверить:

* output успешно проходит contract parser из §5.2;
* literal содержит `\"`, `\\`, `\n`, `\t`, `\r` как escape sequences;
* literal для U+0007 и U+000B содержит `\u0007` и `\u000B`, а не invalid Go-style `\a` или `\v`;
* output не содержит raw tab/newline внутри literal;
* Unicode printable text остается читаемым UTF-8.

Добавить direct unit test для `ntriplesLiteral`, чтобы failure mode был защищен без зависимости от YAML escaping:

```go
got := ntriplesLiteral("bell:\a vertical:\v")
```

Expected output должен содержать `bell:\u0007 vertical:\u000B` и не содержать `\a` или `\v`.

### 5.6. Link filtering and duplicates

Добавить test, где concept содержит:

* existing internal link;
* duplicate internal link на тот же target;
* dangling internal link;
* external `https://...`;
* fragment-only `#section`;
* directory link `subdir/`.

Проверить:

* в output попали только internal concept references: existing, duplicate existing и dangling;
* duplicate internal link сохранен как две одинаковые `<https://okf.io/ontology/v0.1#references>` triples;
* external, fragment-only и directory links отсутствуют.

### 5.7. Empty bundle

Добавить `TestRunGraphNTriplesEmptyBundle`.

Проверить:

* пустая временная директория возвращает `code == 0`;
* `stderr == ""`;
* `stdout == ""`.

Empty stdout является валидным N-Triples документом, потому что в bundle нет facts.

### 5.8. CLI errors

Расширить существующие graph error tests:

* `runCommand("graph", root, "--dot", "-format", "ntriples")` возвращает `code == 1` и stderr содержит `cannot use --dot with -format=ntriples`;
* `runCommand("graph", root, "--dot=false", "-format=ntriples")` возвращает N-Triples, а не DOT;
* unknown format, missing bundle, extra positional argument и `--` handling остаются без изменений.

### 5.9. Renderer write errors

Добавить direct unit test для `renderGraphNTriples` с writer, который возвращает ошибку на `Write`.

Проверить:

* renderer возвращает non-nil error;
* renderer не panic-ит;
* renderer не пишет ошибку в `stderr`.
* есть минимум один case, где writer успешно принимает первую triple, но возвращает ошибку на последующей metadata/reference triple; renderer должен вернуть эту позднюю ошибку, а не считать streaming write успешным после первого write.

## 6. Документация и help output

Обновить discoverability:

* `usage` в `cmd/okf/main.go`: `-format text|dot|mermaid|json-ld|ntriples`;
* `README.md` и `README.ru.md`: добавить пример `okf graph <bundle> -format ntriples` и обновить разделы `Graph output formats` / `Форматы вывода graph`, чтобы `ntriples` был описан как line-oriented RDF export для bulk load, shell processing и RDF tooling;
* `docs/validator.md` и `docs/ru/validator.md`: добавить `ntriples` в список graph formats и объяснить отличие от `json-ld`: JSON-LD - structured JSON document for graph tooling/agent harnesses, N-Triples - one RDF fact per line for streaming/bulk-load workflows;
* `docs/index.md` и `docs/ru/index.md`: обновить краткое перечисление graph output formats;
* `docs/skill.md`, `docs/ru/skill.md` и `skills/open-knowledge-format/SKILL.md`: добавить `ntriples` там, где перечисляются graph formats, и обновить decision guidance: для Markdown-визуализации выбирать `mermaid`, для Graphviz - `dot`, для JSON consumers - `json-ld`, для RDF bulk load / streaming facts / CLI pipelines - `ntriples`.

Документационные изменения не должны менять validation contract.

## 7. Acceptance

Работа считается готовой, когда:

* `go test ./...` проходит;
* `go run ./cmd/okf graph fixtures/spec-minimal -format ntriples` печатает N-Triples строки и ничего не печатает в `stderr`;
* `go run ./cmd/okf graph fixtures/spec-minimal -format ntriples` содержит full-IRI class triples with `<http://www.w3.org/1999/02/22-rdf-syntax-ns#type>` and reference triples with `<https://okf.io/ontology/v0.1#references>`;
* `go run ./cmd/okf graph fixtures/spec-minimal -format json-ld` по-прежнему печатает валидный JSON-LD;
* `go run ./cmd/okf graph fixtures/spec-minimal -format mermaid` по-прежнему печатает Mermaid;
* `go run ./cmd/okf graph fixtures/spec-minimal --dot` по-прежнему печатает DOT.
~~~
