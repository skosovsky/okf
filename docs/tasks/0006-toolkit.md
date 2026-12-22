---
id: 0006
title: "репозиционирование `okf` из Validator в Toolkit"
status: done
priority: medium
created: 2026-06-22
---

## Зачем

Сохранить требования ранних версий и основание для регрессионных проверок.

## Что сделать

репозиционирование `okf` из Validator в Toolkit. Полный текст приведён ниже.

## Критерии готовности

Проверки и ограничения перечислены в исходном ТЗ.

## Заметки

Архив task06.md. [Ревизия для сверки](https://github.com/skosovsky/okf/commit/23b5b11).

~~~markdown
# Техническое задание: репозиционирование `okf` из Validator в Toolkit

## 1. Цель

Обновить публичное позиционирование проекта после появления semantic `relations` и graph export formats. `okf` больше не должен описываться как отдельный online/local validator page. Публичная формулировка: это OKF Toolkit для создания, проверки, анализа и экспорта Open Knowledge Format bundles.

Новый message:

```text
okf is a command-line toolkit for building, validating, analyzing, and exporting Open Knowledge Format (OKF) bundles.
```

Допустимый русский смысл: `okf` - CLI-toolkit для создания, проверки, анализа и экспорта OKF bundles.

## 2. Границы

Входит в задачу:

- обновить CLI help в `cmd/okf/main.go`;
- обновить README: `README.md`, `README.ru.md`;
- переименовать site page `docs/validator.md` в `docs/toolkit.md`;
- переименовать site page `docs/ru/validator.md` в `docs/ru/toolkit.md`;
- обновить site navigation: `docs/_includes/nav.html`, `docs/_includes/nav_ru.html`;
- обновить site overview links/text: `docs/index.md`, `docs/ru/index.md`;
- обновить site skill mirrors: `docs/skill.md`, `docs/ru/skill.md`, если они называют CLI только валидатором;
- обновить agent skill contract: `skills/open-knowledge-format/SKILL.md`;
- обновить `skills-lock.json`, если меняется содержимое `skills/open-knowledge-format/`;
- обновить тесты, которые проверяют CLI help text, если expected text меняется.

Не входит в задачу:

- не менять имя бинарника `okf`;
- не менять имена команд: `validate`, `info`, `index`, `graph`, `parse`, `fmt`, `help`, `version`;
- не менять package names, public Go API и внутреннюю архитектуру;
- не переименовывать `ValidateBundle`, `ValidatorConfig`, `Report`, validator internals и validation tests;
- не менять semantic `relations` model и graph export behavior;
- не добавлять новый output format, новые flags, aliases или redirects без отдельного решения;
- не редактировать исторические ignored task files `.cursor/task01.md`-`.cursor/task05.md`;
- не делать commit, release или publish.

## 3. Терминологическая матрица

Не делать blind replace `validator -> toolkit`.

Переименовать в `toolkit` / `CLI toolkit` / `OKF Toolkit`, когда речь о продуктовой поверхности:

- site page title, nav label и permalink;
- README hero/intro;
- общая роль `cmd/okf`;
- описание агента, который использует CLI как pipeline.

Оставить `validator`, `validate` или `validation`, когда речь о конкретном contract:

- команда `okf validate`;
- функция `ValidateBundle`;
- тип `ValidatorConfig`;
- validation modes: base conformance, strict guidance, link graph, orphan coverage;
- фразы вроде "validation report", "validator test suite", если они описывают именно проверочный слой.

После правок каждый оставшийся `validator` должен быть либо Go API/test implementation detail, либо конкретным `okf validate` layer. Product-page `Validator` как самостоятельный раздел больше не должен оставаться.

## 4. CLI help contract

В `cmd/okf/main.go` обновить глобальный usage text.

Обязательное содержимое help:

- title/summary содержит `Open Knowledge Format toolkit`;
- рядом с началом help есть смысл:

```text
command-line toolkit for building, validating, analyzing, and exporting Open Knowledge Format (OKF) bundles
```

- команда `validate` остается описанной как conformance check;
- команда `graph` описывает оба слоя: Markdown links и YAML semantic relations;
- список форматов `text|dot|mermaid|json-ld|ntriples` остается видимым;
- `--dot` остается legacy alias для DOT.

Не менять CLI behavior ради текста. Если меняется exact help text, обновить `cmd/okf/main_test.go` и оставить тесты на help. Help tests должны покрывать оба entrypoints: `okf help` и `okf --help`. Они должны проверять не только `Open Knowledge Format toolkit`, но и новую positioning phrase `building, validating, analyzing, and exporting Open Knowledge Format (OKF) bundles`, а также видимость graph formats `text|dot|mermaid|json-ld|ntriples`.

## 5. Документация и сайт

### 5.1 Page rename

Сделать clear rename:

- `docs/validator.md` -> `docs/toolkit.md`;
- `docs/ru/validator.md` -> `docs/ru/toolkit.md`.

Frontmatter:

- EN title: `Toolkit`;
- EN permalink: `/toolkit/`;
- RU title: `Тулкит` или `Toolkit`;
- RU permalink: `/ru/toolkit/`;
- descriptions должны говорить про OKF CLI toolkit, а не repo-local validator page.

Старые `docs/validator.md` и `docs/ru/validator.md` не оставлять как дубли. Если будет принято решение сохранить backward-compatible redirect, это отдельная задача: без redirect plugin не добавлять полуживую страницу со старым позиционированием.

### 5.2 Navigation and internal links

Обновить:

- `docs/_includes/nav.html`: label `Toolkit`, href `/toolkit/`;
- `docs/_includes/nav_ru.html`: label `Тулкит` или `Toolkit`, href `/ru/toolkit/`;
- `docs/index.md`: заменить card/link text, который говорит "Go validator", на toolkit wording;
- `docs/ru/index.md`: то же для RU page;
- README links, если они указывают на `validator/`.

`docs/_config.yml` менять только если там реально есть validator-specific metadata. Не добавлять nav config в `_config.yml`, если текущая навигация живет в includes.

### 5.3 Content rewrite

В `docs/toolkit.md` и `docs/ru/toolkit.md` структура должна показывать toolkit как pipeline:

1. Quality Gate: `okf validate`.
2. Bundle Summary: `okf info`.
3. Index Maintenance: `okf index`.
4. Graph Export: `okf graph`.
5. Document IO: `okf parse`, `okf fmt`.

Validation section остается, но больше не является всей страницей. Graph section должна явно описывать:

- Markdown links как human navigation layer;
- YAML `relations` как semantic dependency layer;
- JSON-LD и N-Triples как machine-readable graph exports;
- missing semantic target concept сохраняется в graph output и не является `validate --check-links` diagnostic.

Не обещать больше, чем реализовано. Формулировка "strictly typed RDF/JSON-LD graph" слишком сильная: OKF экспортирует graph facts and typed nodes, но не вводит полноценную schema/type system для всех producer-defined entities.

## 6. README contract

В `README.md` и `README.ru.md`:

- hero/intro описывает `okf` как toolkit, а не minimal validator;
- сохранить три public surfaces: CLI toolkit, Go library, agent skill;
- toolkit должен идти первым, library вторым, agent skill третьим;
- оставить честную формулировку про minimal dependencies, не писать dependency-free;
- оставить команды установки:

```sh
go install github.com/skosovsky/okf/cmd/okf@latest
go get github.com/skosovsky/okf/okf
```

- оставить validation details для `okf validate`, но сделать их частью toolkit story;
- не удалять описание semantic `relations`, JSON-LD и N-Triples.

## 7. Agent skill contract

В `skills/open-knowledge-format/SKILL.md` заменить framing "CLI as validator only" на "CLI as toolkit/pipeline".

Добавить понятие executable architecture в прикладном, не маркетинговом смысле:

- OKF bundle - это Markdown + YAML frontmatter и может включать Markdown links и YAML `relations`;
- `okf validate` исполняет quality gate;
- `okf graph -format json-ld` и `okf graph -format ntriples` извлекают machine-readable relation model для impact analysis, agent harnesses и graph tooling;
- агент сначала использует deterministic CLI output, потом уже делает semantic/editorial judgment.

Обязательные tool capabilities в skill:

1. Quality Gate: `okf validate -path <bundle>` и advisory flags.
2. Bundle Summary: `okf info <bundle>`.
3. Knowledge Extraction: `okf graph <bundle> -format json-ld` и `okf graph <bundle> -format ntriples`.
4. Human Review Surface: `okf graph <bundle> -format mermaid`.
5. Maintenance: `okf index`, `okf fmt`.

Оставить правило: `okf validate --check-links` проверяет Markdown links only; semantic `relations` не становятся conformance diagnostics в этой задаче.

Если меняется `skills/open-knowledge-format/SKILL.md`, синхронизировать user-facing mirror pages `docs/skill.md` и `docs/ru/skill.md`, если они начинают противоречить skill contract.

`cmd/okf/main_test.go` содержит lock test для skill folder. После любого изменения `skills/open-knowledge-format/` обновить `skills-lock.json` так, чтобы `go test ./...` проходил без изменения логики lock test.

## 8. Search checklist

Перед завершением выполнить и классифицировать оставшиеся совпадения:

```sh
rg -n "Validator|validator|Валидатор|валидатор|/validator|validator/" README.md README.ru.md docs skills/open-knowledge-format/SKILL.md cmd/okf/main.go cmd/okf/main_test.go
```

Acceptance:

- нет ссылок на `/validator/` или `/ru/validator/`;
- нет page title/nav label `Validator` / `Валидатор` для публичного site section;
- оставшиеся English/Russian `validator` / `валидатор` occurrences объяснимы как API, command layer, validation mode или test implementation detail.
- `.cursor/task01.md`-`.cursor/task05.md` являются историей постановок задач, не входят в implementation surface и не должны правиться или блокировать acceptance из-за старых `validator` references. Текущий файл `.cursor/task06.md` можно игнорировать в implementation grep после того, как задача принята к выполнению.

Также проверить новые toolkit ссылки:

```sh
rg -n "/toolkit|toolkit/" README.md README.ru.md docs
test -f docs/toolkit.md
test -f docs/ru/toolkit.md
test ! -e docs/validator.md
test ! -e docs/ru/validator.md
```

Если менялся `skills/open-knowledge-format/`, проверить, что `skills-lock.json` обновлен и `TestSkillsLockMatchesOpenKnowledgeFormatSkill` проходит в составе `go test ./...`.

## 9. QA

Минимальная проверка:

```sh
go test ./...
go vet ./...
go build -o /tmp/okf-rebrand ./cmd/okf
/tmp/okf-rebrand help
/tmp/okf-rebrand --help
git diff --check
```

Help output должен содержать:

```text
Open Knowledge Format toolkit
building, validating, analyzing, and exporting Open Knowledge Format (OKF) bundles
```

Если локально доступен Jekyll toolchain, дополнительно проверить сайт:

```sh
bundle exec jekyll build -s docs -d /tmp/okf-site
```

Если Jekyll недоступен, не блокировать задачу только из-за отсутствующего локального toolchain, но обязательно выполнить статические link/path checks из раздела 8.

## 10. Definition of Done

Задача считается выполненной, когда:

- CLI help, README, docs site и skill больше не позиционируют `okf` как отдельный Validator product;
- `validate` сохранен как один из режимов toolkit, без переименования public API;
- docs page переехала с `/validator/` на `/toolkit/` в EN и RU;
- internal links/nav обновлены;
- graph/relations capabilities описаны как часть toolkit pipeline;
- skill lock синхронизирован, если менялся `skills/open-knowledge-format/`;
- все checks из разделов 8 и 9 выполнены или явно объяснены;
- `go test ./...` проходит.
~~~
