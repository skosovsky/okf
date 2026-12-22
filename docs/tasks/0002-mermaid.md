---
id: 0002
title: "поддержка Mermaid для `okf graph`"
status: done
priority: medium
created: 2026-06-21
---

## Зачем

Сохранить требования ранних версий и основание для регрессионных проверок.

## Что сделать

поддержка Mermaid для `okf graph`. Полный текст приведён ниже.

## Критерии готовности

Проверки и ограничения перечислены в исходном ТЗ.

## Заметки

Архив task02.md. [Ревизия для сверки](https://github.com/skosovsky/okf/commit/23b5b11).

~~~markdown
# Техническое задание: поддержка Mermaid для `okf graph`

## 1. Цель

Расширить команду `okf graph`, добавив генерацию графа связей в формате Mermaid.js.

Пользовательский сценарий: получить stdout, который можно вставить в Markdown-файл как Mermaid-блок и отрендерить без Graphviz:

````markdown
```mermaid
graph LR
  n0["datasets/sales"] --> n1["tables/orders"]
```
````

Формат вывода должен быть детерминированным, пригодным для snapshot/assertion-тестов и устойчивым к спецсимволам в Concept ID.

## 2. CLI-контракт (`cmd/okf/main.go`)

В текущей реализации `cmdGraph` использует ручной поиск флага `--dot` через вспомогательную функцию `hasFlag`. Для поддержки нескольких форматов логику парсинга нужно обновить.

### 2.1. Флаги

Перевести `cmdGraph` на `flag.FlagSet` или эквивалентный детерминированный парсер, который явно покрывает описанный ниже порядок аргументов.

Поддержать строковый флаг `-format`:

* значение по умолчанию: `text`;
* допустимые значения: `text`, `dot`, `mermaid`;
* `text` сохраняет текущий формат со списком смежности: `->` и `-x`;
* `dot` сохраняет текущий Graphviz DOT output;
* `mermaid` включает новый Mermaid renderer.

Для обратной совместимости сохранить legacy-флаг `--dot` как bool-алиас `-format=dot`. Алиас срабатывает только при parsed value `true`. Если реализация использует стандартный `flag.FlagSet`, допустимо также принять `-dot`, потому что Go `flag` считает один и два дефиса эквивалентными для зарегистрированного имени `dot`.

### 2.2. Порядок аргументов

Стандартный Go `flag` прекращает разбор флагов на первом positional argument. Поэтому реализация должна явно поддержать оба пользовательских варианта:

```sh
okf graph <bundle> -format mermaid
okf graph <bundle> -format=mermaid
okf graph -format mermaid <bundle>
okf graph -format=mermaid <bundle>
okf graph <bundle> --dot
okf graph -- -bundle-dir
```

Команда по-прежнему требует ровно один `<bundle>`. Отсутствующий bundle или лишний positional argument должны возвращать exit code `1` через общий механизм ошибок `run`.

Существующее поведение `--` как terminator для флагов должно сохраниться: path после `--` считается bundle path даже если начинается с `-`. Флаги после `--` не парсятся как graph options.

Для лишнего positional argument stderr должен содержать:

```text
unexpected graph argument: <value>
```

### 2.3. Ошибки формата и конфликтов

Если передан неизвестный формат:

```sh
okf graph <bundle> -format unknown
```

команда должна вернуть exit code `1`, а stderr должен содержать:

```text
unsupported graph format: unknown
```

Если одновременно переданы `--dot=true` и `-format` со значением, отличным от `dot`, команда должна вернуть exit code `1`, а stderr должен содержать:

```text
cannot use --dot with -format=mermaid
```

Если одновременно переданы `--dot` и `-format=dot`, это не конфликт: итоговый формат `dot`.

Если явно передан `--dot=false`, он не должен переопределять `-format`.

## 3. Mermaid renderer

Если выбран формат `mermaid`, stdout должен быть Mermaid flowchart syntax.

### 3.1. Заголовок

Вывод всегда начинается со строки:

```mermaid
graph LR
```

`graph` используется как Mermaid alias для flowchart, `LR` фиксирует направление слева направо.

Даже если в bundle нет связей, stdout должен быть ровно:

```text
graph LR
```

с trailing newline.

### 3.2. Node ID и label

Не использовать Concept ID напрямую как Mermaid node id. Concept ID может содержать `/`, `-`, пробелы и другие символы, которые ломают или усложняют Mermaid-синтаксис.

Renderer должен разделять:

* internal Mermaid node id: детерминированный `n0`, `n1`, `n2`, ...;
* label: человекочитаемый Concept ID или target битой ссылки.

Формат узла в ребре:

```mermaid
n0["datasets/sales"]
```

Allocator node id должен:

* назначать id при первом появлении label в порядке рендеринга;
* переиспользовать id при повторном появлении того же label;
* поддерживать как существующие concept targets, так и targets битых ссылок.

### 3.3. Escaping labels

Label всегда оборачивается в двойные кавычки внутри `["..."]`.

Renderer должен экранировать label так, чтобы Mermaid parser не ломался на спецсимволах:

* `&` внутри label заменить на `&amp;` до остальных HTML entity substitutions;
* `"` внутри label заменить на `&quot;`;
* `\n`, `\r`, `\t` заменить на одиночный пробел;
* `]` заменить на `&#93;`;
* последовательности пробелов после замены можно не нормализовать, если это не ломает Mermaid output.

Concept ID с обычными символами `/`, `-`, `_`, `.`, пробелами и Unicode должен сохраняться как читаемый label.

### 3.4. Ребра

Каждая связь выводится отдельной строкой с отступом в два пробела.

Для существующих связей (`link.Exists == true`) использовать сплошную стрелку:

```mermaid
  n0["datasets/sales"] --> n1["tables/orders"]
```

Для битых связей (`link.Exists == false`) использовать пунктирную стрелку с меткой `404`:

```mermaid
  n0["tables/orders"] -.->|"404"| n2["missing"]
```

### 3.5. Детерминированность и empty states

Порядок вывода должен совпадать с текущей логикой `text`/`dot` renderer:

1. источники перебираются в порядке `bundle.Concepts()`;
2. исходящие связи перебираются в порядке `bundle.LinksFrom(concept.ID)`;
3. concept без исходящих связей не выводится отдельной строкой;
4. если ни у одного concept нет исходящих связей, выводится только `graph LR\n`.

### 3.6. Пример ожидаемого вывода

```mermaid
graph LR
  n0["datasets/sales"] --> n1["tables/orders"]
  n0["datasets/sales"] --> n2["tables/customers"]
  n1["tables/orders"] --> n2["tables/customers"]
  n1["tables/orders"] -.->|"404"| n3["missing"]
```

## 4. Обновление тестов (`cmd/okf/main_test.go`)

Текущее покрытие в `TestRunValidateInfoAndGraph` проверяет форматы `text` и legacy `--dot`. Нужно расширить CLI-тесты так, чтобы они фиксировали новый контракт, а не только happy path.

### 4.1. Mermaid happy path

В `TestRunValidateInfoAndGraph` добавить запуск:

```go
mermaidCode, mermaidOut, mermaidErr := runCommand("graph", root, "-format", "mermaid")
```

Проверить:

* `mermaidCode == 0`;
* `mermaidErr == ""`;
* `mermaidOut` содержит `graph LR\n`;
* `mermaidOut` содержит существующую связь в формате `n0["a"] --> n1["b"]`;
* `mermaidOut` содержит битую связь в формате `n0["a"] -.->|"404"| n2["missing"]`.

Также оставить проверку, что legacy `--dot` продолжает генерировать Graphviz DOT.

Добавить проверки для явных форматов:

* `runCommand("graph", root, "-format", "dot")` и `runCommand("graph", root, "-format=dot")` дают тот же DOT output, что и `runCommand("graph", root, "--dot")`;
* `runCommand("graph", root, "-format", "text")` и `runCommand("graph", root, "-format=text")` дают тот же text output, что и default `runCommand("graph", root)`.

### 4.2. Порядок аргументов

Добавить тест, который проверяет, что следующие вызовы успешны и дают одинаковый stdout:

```go
runCommand("graph", root, "-format", "mermaid")
runCommand("graph", "-format", "mermaid", root)
runCommand("graph", root, "-format=mermaid")
runCommand("graph", "-format=mermaid", root)
```

Отдельно добавить тест для `--` path handling:

```go
runCommand("graph", "--", "-bundle-dir")
```

Для этого теста создать bundle-директорию с именем `-bundle-dir`, сделать `t.Chdir(parent)` и передать именно относительный argument `"-bundle-dir"`, чтобы строка аргумента начиналась с `-`. Абсолютный путь вида `/tmp/.../-bundle-dir` не проверяет этот parser edge case.

### 4.3. Ошибки CLI

Добавить тесты:

* неизвестный формат: `runCommand("graph", root, "-format", "unknown")` возвращает `code == 1`, stderr содержит `unsupported graph format: unknown`;
* конфликт: `runCommand("graph", root, "--dot", "-format", "mermaid")` возвращает `code == 1`, stderr содержит `cannot use --dot with -format=mermaid`;
* `--dot=false` не переопределяет `-format=mermaid`;
* отсутствие bundle остается ошибкой `missing <bundle>`;
* лишний positional argument возвращает `code == 1`, stderr содержит `unexpected graph argument: extra`.

### 4.4. Escaping и empty graph

Добавить отдельные тесты:

* `TestGraphMermaidEscapesLabels`: fixture с source concept, чей Concept ID содержит `&`, пробел, кавычку, `]` и tab в имени файла, например `complex & "name]\t.md`, и исходящей простой ссылкой на обычный `target.md`. Output должен содержать source label с `&amp;`, `&quot;`, `&#93;`, не содержать raw tab и не содержать raw `["complex & "name"]`. Не требовать в этом тесте ссылку *на* complex filename: текущий Markdown link parser может интерпретировать пробел + кавычку в destination как link title;
* в том же или отдельном тесте зафиксировать escaping для broken-link target label: ссылка на отсутствующий target вроде `/missing&]\t.md` должна выводить target label с `missing&amp;&#93;` и без raw tab;
* `TestGraphMermaidEmptyGraph`: bundle с одним валидным concept без ссылок возвращает stdout ровно `graph LR\n`.

Тесты должны сохранять AAA-структуру: Arrange, Act, Assert.

## 5. Документация и help output

Обновить пользовательские подсказки и документацию, чтобы новый формат был discoverable:

* `usage` в `cmd/okf/main.go` должен упоминать `-format text|dot|mermaid` и legacy `--dot`;
* `README.md` и `README.ru.md` должны показывать пример `okf graph <bundle> -format mermaid`;
* `docs/validator.md` и `docs/ru/validator.md` должны заменить описание `graph --dot` на описание форматов `text`, `dot`, `mermaid`.

Документационные изменения не должны менять смысл OKF validation contract; это только CLI discoverability.
~~~
