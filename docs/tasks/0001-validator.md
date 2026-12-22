---
id: 0001
title: "расширение Go-валидатора OKF (v0.1)"
status: done
priority: medium
created: 2026-06-21
---

## Зачем

Сохранить требования ранних версий и основание для регрессионных проверок.

## Что сделать

расширение Go-валидатора OKF (v0.1). Полный текст приведён ниже.

## Критерии готовности

См. раздел «9. Тестирование и acceptance fixtures» исходного ТЗ.

## Заметки

Архив task01.md. [Ревизия для сверки](https://github.com/skosovsky/okf/commit/23b5b11).

~~~markdown
# Техническое задание: расширение Go-валидатора OKF (v0.1)

## 1. Архитектурные принципы и границы ответственности

### 1.1. Harness Engineering

Валидатор выступает детерминированным источником истины для синтаксической и структурной проверки OKF-бандла.

Его вывод должен быть стабильным и легко парситься ИИ-агентами:

* каждая диагностика имеет явный уровень severity: `[ERROR]`, `[WARN]`, `[INFO]`;
* `[ERROR]` означает нарушение conformance и приводит к `Exit Code 1`;
* `[WARN]` и `[INFO]` не ломают conformance и сохраняют `Exit Code 0`, если нет `[ERROR]`;
* формат сообщений должен быть пригоден для CI, логов и agent harness.

### 1.2. Конфигурируемая валидация

Ядро пакета `okf/` не должно знать о CLI-флагах. Оно получает структуру правил и возвращает отчет.

**Изменения в ядре:**

* Создать структуру `okf.ValidatorConfig` или `okf.ValidationOptions`.
* Изменить сигнатуру:

```go
func ValidateBundle(bundlePath string, cfg *ValidatorConfig) Report
```

### 1.3. Границы применимости: out of scope / delegated to LLM

Семантические проверки остаются вне Go-валидатора и делегируются ИИ-агентам в рамках их `SKILL.md` инструкций.

Go-валидатор **не** должен выполнять:

* поиск claims, то есть фактических утверждений, не покрытых маркерами цитирования;
* оценку репрезентативности, осмысленности или стилистического качества значения `type`;
* проверку стиля письма, включая рекомендацию `structural markdown over freeform prose`;
* генерацию контента;
* автоматическое исправление ссылок, frontmatter или структуры документов.

### 1.4. Сознательные отклонения от полного lint-покрытия SPEC

`resource` присутствует в списке recommended fields спецификации, но валидатор намеренно не проверяет его отсутствие даже в режиме `--strict`.

Причина: SPEC допускает отсутствие `resource` для концептов, которые описывают абстрактные идеи, например playbooks, policies или business processes. Базовый OKF-валидатор не должен создавать шумные warnings для таких документов.

Проверка обязательного наличия `resource` допустима только через будущие кастомные политики, например `.okf.yaml`:

```yaml
require_resource_for:
  - BigQuery Table
  - API Endpoint
```

## 2. CLI-слой (`cmd/okf/main.go`)

Добавить парсинг флагов через стандартный пакет `flag` и передавать конфигурацию в ядро.

**Флаги CLI:**

* `-path` (строка, по умолчанию `.`): путь к корню бандла.
* `-strict` (bool, по умолчанию `false`): включает проверку рекомендаций стандарта.
* `-check-links` (bool, по умолчанию `false`): включает проверку внутренних ссылок.
* `-check-orphans` (bool, по умолчанию `false`): включает проверку покрытия оглавлений.

**Пример маппинга:**

```go
cfg := okf.ValidatorConfig{
    Strict:       *strictFlag,
    CheckLinks:   *linksFlag,
    CheckOrphans: *orphansFlag,
}
report := okf.ValidateBundle(*pathFlag, &cfg)
```

## 3. Модель ролей файлов

На этапе обхода дерева валидатор должен разделять файлы по ролям.

```go
type FileRole int

const (
    RoleConcept FileRole = iota // Обычный .md файл: concept document
    RoleIndex                   // index.md: reserved directory listing
    RoleLog                     // log.md: reserved update history
    RoleAsset                   // Не-md файлы: игнорируются валидатором OKF
)
```

Правила:

* `index.md` и `log.md` никогда не считаются concept documents.
* `index.md` и `log.md` не проверяются на наличие concept-frontmatter и поля `type`.
* `index.md` и `log.md` не попадают в orphan set.
* Concept ID формируется только для `RoleConcept`: путь относительно корня бандла без суффикса `.md`.
* `RoleAsset` не участвует в OKF-проверках, кроме случаев, когда на него явно ссылается future custom policy.

## 4. Матрица конформности: базовый уровень

Эти проверки выполняются всегда.

Провал любой проверки базового уровня означает, что бандл официально **не является OKF v0.1**.

Диагностики базового уровня имеют severity `[ERROR]` и приводят к `Exit Code 1`.

### E1. File Encoding & Frontmatter Block

* Каждый `.md` файл обязан быть валидным UTF-8 (`utf8.Valid`).
* Все файлы с ролью `RoleConcept` обязаны иметь YAML-frontmatter.
* Frontmatter обязан быть строго ограничен разделителями `---` на отдельных строках в самом начале файла.
* YAML внутри frontmatter обязан парситься без ошибок.
* Нельзя принимать “просто валидный YAML-блок” внутри тела документа как OKF-frontmatter.
* Reserved files (`index.md`, `log.md`) проходят собственные структурные проверки и не требуют concept-frontmatter.

### E2. Type Field

* Поле `type` обязано присутствовать во frontmatter каждого `RoleConcept`.
* Значение `type` обязано быть непустой строкой.

### E3. Reserved Structure: `log.md`

Если `log.md` присутствует:

* frontmatter запрещен; `log.md` является reserved file, а не concept document;
* структура документа должна представлять собой плоский список, сгруппированный по датам (`flat date-grouped list`);
* датированные заголовки группировки обязаны быть заголовками второго уровня (`##`);
* датированные заголовки обязаны соответствовать формату `YYYY-MM-DD`;
* группы записей обязаны идти в обратном хронологическом порядке: новые сверху (`newest first`);
* содержимое каждой date-группы должно быть плоским Markdown-списком записей до следующего date heading;
* обычный paragraph внутри date-группы вместо list item считается нарушением структуры `log.md`;
* записи внутри групп являются prose entries; ведущий bold-маркер вроде `**Update**` остается convention, а не requirement.

### E4. Reserved Structure: `index.md`

Если `index.md` присутствует:

* frontmatter запрещен;
* исключение: в корневом `index.md` допускается frontmatter только с полем `okf_version`;
* значение `okf_version` в корневом `index.md` может быть `"0.1"` или будущим значением вроде `"0.2"` и не должно ломать conformance;
* если любой frontmatter найден во вложенном `index.md`, генерируется `[ERROR]`;
* тело `index.md` обязано использовать секционные заголовки (`Section Headings`);
* тело `index.md` обязано использовать Markdown-списки с ссылками.

### E5. Forward Compatibility

Следующие элементы должны молча пропускаться без ошибок:

* неизвестные ключи frontmatter в `RoleConcept`;
* неизвестные значения `type`;
* будущие значения `okf_version` в корневом `index.md`, например `"0.2"`;
* дополнительные producer-defined frontmatter keys.

`okf_version` в `RoleConcept` не имеет versioning-семантики и должен обрабатываться как producer-defined frontmatter key: без `[ERROR]` и без влияния на declared bundle version. Единственное место, где `okf_version` объявляет версию бандла, — корневой `index.md`.

## 5. Уровень рекомендаций стандарта: `--strict`

Эти проверки выполняются только при `cfg.Strict == true`.

Провал strict-проверок не ломает conformance. Диагностики strict-уровня имеют severity `[WARN]` и не меняют успешный `Exit Code 0`, если нет `[ERROR]`.

### S1. Metadata Types & Formats

* `tags`, если присутствует, должен быть массивом строк, а не строкой с запятыми.
* `timestamp`, если присутствует, должен строго парситься через `time.Parse(time.RFC3339, value)`.
* `time.RFC3339` является сознательно более строгим, машиночитаемым профилем ISO 8601.
* `resource`, если присутствует, должен быть валидным URI.

### S2. Missing Recommended Fields

Для файлов с ролью `RoleConcept` проверять наличие recommended-полей:

* `title`
* `description`
* `tags`
* `timestamp`

`resource` намеренно не входит в список missing-field warnings. См. §1.4.

### S3. Conventional Headings & Citations

Валидатор проверяет наличие и структуру устоявшихся секций там, где это статически проверяемо.

Правила:

* Если в тексте найдены маркеры цитат вида `[1]`, `[2]`, валидатор проверяет наличие секции `# Citations` внизу документа.
* Внутри секции `# Citations` валидатор проверяет нумерацию ссылок.
* Ссылки внутри `# Citations` должны быть валидными citation links: absolute URL, bundle-relative path или путь в `references/`.
* Валидатор не пытается статически искать claims без цитат. Это семантическая проверка для LLM-скилла.
* Для data assets, например `type: BigQuery Table`, валидатор может советовать добавить секцию `# Schema`.
* Если документ содержит секцию `# Examples`, валидатор проверяет, что внутри используются Markdown-блоки с кодом (`fenced code blocks`) или другой явно содержательный пример.

### S4. Index Entry Descriptions

Для `index.md` в strict-режиме:

* валидатор извлекает элементы Markdown-списков вида `[Title](./file.md) - description`;
* для ссылок на локальные concept files валидатор читает YAML-frontmatter целевого файла;
* если описание после дефиса отсутствует или не совпадает с полем `description` целевого concept-frontmatter, генерируется `[WARN]`;
* если целевой файл отсутствует, проверка description не дублирует link-diagnostic; этим занимается `--check-links`.

## 6. Семантика связности

### 6.1. Анализ графа: `--check-links`

Эти проверки выполняются только при `cfg.CheckLinks == true`.

SPEC не считает битые ссылки ошибкой conformance, но валидатор должен уметь их отслеживать. Диагностики link-уровня имеют severity `[INFO]` или `[WARN]` и не меняют успешный `Exit Code 0`, если нет `[ERROR]`.

#### L1. Resolution

Валидатор извлекает Markdown-ссылки и различает их семантику:

* absolute bundle-relative links: `/dir/file.md` резолвятся от корня бандла;
* relative links: `./file.md` резолвятся от текущей директории документа;
* fragment-only links: `#heading` резолвятся внутри текущего документа;
* directory links из `index.md`, например `subdir/`, являются валидными directory entries;
* directory link считается существующим, если директория физически существует;
* если в директории есть `index.md`, directory link может дополнительно считаться ссылкой на `subdir/index.md` для целей anchor resolution;
* внешние ссылки (`http://`, `https://`, `mailto:`) игнорируются.

Если целевой локальный `.md` файл или директория отсутствует, фиксируется `[INFO]` вида `file not found` или `directory not found`.

#### L2. Concept ID

* Для найденного `RoleConcept` формируется Concept ID: путь относительно корня бандла без суффикса `.md`.
* Reserved files (`index.md`, `log.md`) не получают Concept ID.

#### L3. Anchor Resolution

Если ссылка ведет на конкретный `#fragment`:

* валидатор строит AST целевого Markdown-документа;
* валидатор собирает ID заголовков целевого документа;
* валидатор проверяет наличие соответствующего заголовка;
* если файл существует, но anchor отсутствует, фиксируется диагностика вида `anchor not found in target file`.

### 6.2. Покрытие оглавлений: `--check-orphans`

Эти проверки выполняются только при `cfg.CheckOrphans == true`.

Диагностики orphan-уровня имеют severity `[WARN]` или `[INFO]` и не меняют успешный `Exit Code 0`, если нет `[ERROR]`.

#### O1. Orphan Check

* Валидатор формирует orphan set: список всех `RoleConcept` файлов текущей директории.
* `index.md` и `log.md` явно исключаются из orphan set.
* Список concept-файлов сверяется со списком ссылок внутри локального `index.md`.
* Файлы, которые присутствуют на диске, но не упомянуты в локальном `index.md`, помечаются как сироты (`[WARN]`).
* Directory entries вроде `subdir/` не засчитываются как покрытие concept-файлов текущей директории, но считаются валидными entries для поддиректорий.

#### O2. Missing Index Tolerance

Если в директории отсутствует локальный `index.md`:

* валидатор не генерирует `[ERROR]` или `[WARN]`;
* валидатор может вывести `[INFO] <dir>/: missing index.md, skipping orphan check for this directory`;
* валидатор продолжает обход;
* `Exit Code` остается `0`, если нет других `[ERROR]`.

## 7. Распределение логики по файлам пакета `okf`

Распределение может быть уточнено по текущей структуре кода, но целевая ответственность такая:

* `bundle.go`: обход дерева, определение `FileRole`, сбор `.md` файлов, Concept ID, группировка файлов по директориям, исключение reserved files из concept/orphan sets.
* `frontmatter.go`: извлечение и проверка YAML-frontmatter, delimiter contract, `type`, recommended metadata, unknown-key tolerance.
* `index.go`: reserved-структура `index.md`, извлечение ссылок оглавления, directory entries, strict-сверка descriptions, orphan-сверка.
* `log.go`: reserved-структура `log.md`, flat date-grouped list, date heading validation, сортировка newest-first.
* `links.go`: извлечение Markdown-ссылок, резолвинг путей, directory links, file existence, citation link validation, fragment/anchor validation.
* `errors.go`: модель diagnostic severity и report aggregation.
* `cmd/okf/main.go`: CLI-флаги, вывод отчета, exit code.

## 8. Система репортинга

Вывод в терминал должен быть разбит по уровням severity, чтобы ИИ-агентам и CI было легко парсить результат.

**Модель Diagnostic (`errors.go`):**

```go
type Severity int

const (
    Error Severity = iota // Нарушает conformance, Exit Code 1
    Warning               // Strict/orphan warnings, Exit Code 0
    Info                  // Informational diagnostics, Exit Code 0
)

type Diagnostic struct {
    File     string
    Severity Severity
    Message  string
}
```

**Формат вывода (`stdout`):**

```text
Validating bundle: .

[ERROR] api/users.md: missing 'type' in frontmatter
[WARN]  api/users.md: missing recommended 'tags' field
[WARN]  api/billing.md: orphan file (not linked in api/index.md)
[INFO]  api/orders.md: broken link to './legacy.md' (file not found)

---
Scanned 14 files.
Result: FAIL (1 errors, 2 warnings, 1 info)
```

**Exit code:**

* `1`: есть хотя бы одна `[ERROR]`.
* `0`: нет `[ERROR]`, даже если есть `[WARN]` или `[INFO]`.

## 9. Тестирование и acceptance fixtures

### 9.1. Архитектура: fixture-driven testing

Test suite валидатора строится вокруг fixture-based validation.

Правила:

* каждый тестовый сценарий — отдельная подпапка внутри `fixtures/`;
* каждая fixture-папка содержит минимальный OKF-бандл: только те файлы, которые нужны для конкретного сценария;
* каждая fixture-папка обязана содержать `manifest.yaml`;
* каждый сценарий должен явно фиксировать режим запуска: base, `--strict`, `--check-links`, `--check-orphans` или комбинацию флагов;
* каждый сценарий должен явно фиксировать expected exit code и expected diagnostics;
* canonical output для сравнения хранится в `expected.json`.

Пример `manifest.yaml`:

```yaml
# fixtures/negative/missing-type/manifest.yaml
description: "Должен давать ERROR, если отсутствует type"
run:
  path: "."
  strict: false
  check_links: false
  check_orphans: false
expected:
  exit_code: 1
  diagnostics:
    - severity: "ERROR"
      message_contains: "missing or empty 'type' field"
```

Пример `expected.json`:

```json
{
  "exit_code": 1,
  "diagnostics": [
    {
      "file": "users.md",
      "severity": "ERROR",
      "message": "missing or empty 'type' field"
    }
  ],
  "counts": {
    "errors": 1,
    "warnings": 0,
    "info": 0
  }
}
```

`manifest.yaml` нужен для человекочитаемого описания и параметров запуска. `expected.json` является машинно-сравниваемым контрактом полного `Report`.

### 9.2. Acceptance fixtures из SPEC

Для качества и защиты от регрессий test suite валидатора обязан использовать эталонные примеры из SPEC как acceptance fixtures.

Минимальный набор positive fixtures:

* `fixtures/spec-minimal/`: минимальный бандл из Appendix A текущего SPEC (`my_bundle/` с `datasets/` и `tables/`). Должен проходить базовую и `--strict` валидацию с `0` errors и `0` warnings после добавления корректных `index.md` entries для файлов, перечисленных в Appendix A.
  * Appendix A перечисляет `tables/customers.md`, но текущий текст SPEC не приводит содержимое этого файла. Fixture должен добавить синтетический minimal `tables/customers.md`, достаточный для conformance и link-clean проверки, с комментарием в тесте, что это completion scaffold для неполного Appendix A, а не дословная копия SPEC.
* `fixtures/spec-resource-concept/`: concept bound to a resource из §4.3 (`BigQuery Table`, `# Schema`, `# Citations`). Должен проходить базовую и `--strict` валидацию с `0` errors и `0` warnings.
* `fixtures/spec-abstract-concept/`: concept not bound to a resource из §4.4 (`Playbook` без `resource`). Должен проходить базовую и `--strict` валидацию с `0` errors и `0` warnings, подтверждая conscious deviation по отсутствующему `resource`.
* `fixtures/versioning/`: root `index.md` с `okf_version: "0.1"` и отдельный case с будущим `okf_version: "0.2"`. Оба должны проходить базовую валидацию без `[ERROR]`, подтверждая best-effort consumption будущих версий.
* `fixtures/forward-compat/`: concept files с unknown frontmatter keys, unknown `type` и `okf_version` как producer-defined key. Должны проходить базовую валидацию без `[ERROR]`; при `--strict` допускаются только warnings, не связанные с unknown-key tolerance, если fixture намеренно нарушает recommended-field rules.

### 9.3. Глубокие и краевые случаи

#### A. Parsing edge cases

Test suite должен включать:

* frontmatter garbage: `---` стоит не в начале файла, например после пустой строки, BOM-like мусора или комментария;
* delimiter есть в начале, но YAML внутри невалиден;
* неочевидные разделители: `---` работает только на отдельной строке, а `---` внутри текста body игнорируется как обычный Markdown;
* mixed line endings: файлы с `\r\n` (Windows) и `\n` (Unix) должны корректно парситься;
* concept file с валидным frontmatter и пустым body должен быть валиден, если содержит обязательный `type`;
* concept file вида `---` / `---` без `type` должен давать `[ERROR]`;
* concept file с body, но без frontmatter, должен давать `[ERROR]`;
* полностью пустой concept file должен давать `[ERROR]`;
* невалидный UTF-8 в любом `.md` должен давать `[ERROR]`.

#### B. Structural edge cases

Test suite должен включать:

* глубокую вложенность директорий 5+ уровней;
* ссылки из глубоких директорий вверх через `../`;
* absolute bundle-relative links из глубокой директории к файлам в другой ветке;
* directory links из `index.md`, включая `subdir/`;
* пустой `index.md` в директории, где лежит 10 concept files: все 10 должны стать `[WARN]` при `--check-orphans`;
* символьные ссылки внутри бандла.

Политика для symlinks:

* валидатор по умолчанию не должен следовать symlinks, чтобы не выйти за границы бандла и не попасть в цикл;
* symlink должен игнорироваться как `RoleAsset` или давать `[INFO]`, но не `[ERROR]`;
* поведение должно быть закреплено отдельной fixture.

#### C. Chronological and hierarchical cases

Test suite должен включать:

* `log.md` с датами `2026-06-21`, `2026-06-20`, `2026-06-22`: нарушена сортировка, ожидается `[ERROR]`;
* `log.md`, где после даты идет обычный текст, а не Markdown-list entry: ожидается `[ERROR]`;
* `log.md` с frontmatter: ожидается `[ERROR]`;
* вложенный `index.md` с любым frontmatter, включая `okf_version`: ожидается `[ERROR]`;
* root `index.md` с `okf_version: "0.1"`: ожидается `0` errors;
* root `index.md` с будущим `okf_version: "0.2"`: ожидается `0` errors;
* `index.md` без section headings: ожидается `[ERROR]`;
* `index.md` без Markdown-list links: ожидается `[ERROR]`.

#### D. Complex link cases

Test suite должен включать:

* self-reference: файл ссылается сам на себя, например `[self](./self.md#heading)`;
* fragment ghost: ссылка на существующий файл, но на несуществующий anchor, например `[text](./file.md#non-existent-header)`;
* циклические ссылки: `A.md` ссылается на `B.md`, `B.md` ссылается на `A.md`;
* циклические directory links через `index.md`;
* битую ссылку на `.md` файл;
* битую directory link из `index.md`;
* fragment-only link `#heading` внутри текущего документа.

Валидатор не должен рекурсивно обходить граф ссылок без visited-set. Циклические ссылки не являются ошибкой conformance и не должны приводить к бесконечному циклу или stack overflow.

### 9.4. Negative fixtures по режимам запуска

Negative fixtures должны явно фиксировать режим запуска и ожидаемый severity.

**Base conformance fixtures** запускаются без опциональных флагов и должны давать `[ERROR]`:

* concept file с полностью отсутствующим YAML-frontmatter;
* отсутствующий `type`;
* пустой `type`;
* невалидный UTF-8;
* frontmatter не в начале файла;
* frontmatter без delimiter contract `---` на отдельных строках;
* невалидный YAML-frontmatter;
* `okf_version` во вложенном `index.md`;
* `log.md` с frontmatter;
* нарушенный `log.md` date heading format;
* нарушенный `log.md` newest-first order;
* `log.md` date group с plain paragraph вместо Markdown-list entry;
* `index.md` без section headings;
* `index.md` без Markdown-list links.

**Strict fixtures** запускаются с `--strict` и должны давать `[WARN]`, сохраняя `Exit Code 0`, если нет `[ERROR]`:

* `timestamp`, который не парсится через `time.RFC3339`;
* `tags` как строка вместо массива строк;
* `resource`, который присутствует, но не является валидным URI;
* отсутствующий `title`;
* отсутствующий `description`;
* отсутствующий `tags`;
* отсутствующий `timestamp`;
* `# Examples` без содержательного примера;
* citation marker `[1]` без секции `# Citations`;
* некорректная нумерация внутри `# Citations`;
* citation entry с невалидной ссылкой внутри `# Citations`;
* документ с factual-looking claims без citation markers, подтверждающий, что Go-валидатор не пытается выполнять semantic claim detection и не генерирует diagnostic;
* `index.md` entry description, не совпадающий с `description` целевого frontmatter.

**Link fixtures** запускаются с `--check-links` и должны давать `[INFO]` или `[WARN]` согласно link-diagnostic policy, сохраняя `Exit Code 0`, если нет `[ERROR]`:

* битая ссылка на `.md` файл;
* битая directory link из `index.md`;
* отсутствующий anchor fragment;
* self-reference должен проходить без diagnostic, если file и anchor существуют;
* циклические ссылки должны проходить без diagnostic, если все targets существуют.

**Orphan fixtures** запускаются с `--check-orphans` и должны сохранять `Exit Code 0`, если нет `[ERROR]`:

* concept file в директории с локальным `index.md`, но без ссылки из этого `index.md`, должен давать `[WARN]`;
* директория с пустым локальным `index.md` и 10 concept files должна давать 10 `[WARN]`;
* директория без локального `index.md` должна давать только `[INFO]` или быть пропущена silent, но не `[WARN]` и не `[ERROR]`;
* `index.md` и `log.md` не должны попадать в orphan set и не должны становиться сиротами.

Каждый negative fixture должен триггерить строго определенный diagnostic class и severity из этой матрицы. Soft-сценарии из `--strict`, `--check-links` и `--check-orphans` не должны ошибочно превращаться в `[ERROR]`.

### 9.5. Механизм сравнения: diff-анализ

Не нужно писать 100 отдельных test functions вручную.

Test runner должен:

* рекурсивно найти все `manifest.yaml` внутри `fixtures/`;
* для каждой fixture прочитать параметры запуска;
* программно вызвать `okf.ValidateBundle`;
* нормализовать `Report` в стабильный JSON;
* сравнить фактический JSON с `expected.json`;
* при расхождении показать diff между expected и actual.

Стабилизация `Report` перед сравнением:

* пути файлов должны быть bundle-relative;
* diagnostics должны быть отсортированы стабильно: severity, file, message;
* severity должен сериализоваться как `"ERROR"`, `"WARN"`, `"INFO"`;
* счетчики errors/warnings/info должны совпадать с diagnostics;
* exit code должен вычисляться из наличия `[ERROR]`.

Если валидатор начинает генерировать новую диагностику, test runner должен падать с diff. Это защищает от незаметного расширения contract surface и от случайного превращения soft diagnostics в conformance errors.
~~~
