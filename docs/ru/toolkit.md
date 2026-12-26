---
title: "Работа со знаниями"
description: "Работа со знаниями"
permalink: /ru/toolkit/
---

{% include nav_ru.html %}

<span id="toolkit"></span>

# Работать со знаниями проекта {#page-top}

Начните из корня [клона OKF]({{ '/ru/quickstart/' | relative_url }}#prerequisites). Нужны Go 1.25.5 или новее и оболочка POSIX. Все примеры используют временную папку. Выполняйте их в одном терминале.

## Создать набор {#create}

```sh
work_dir=$(mktemp -d)
go build -o "$work_dir/okf" ./cmd/okf
"$work_dir/okf" init "$work_dir/new-knowledge" --spec 0.3
```

Появятся корневой `index.md` и начальная заметка. Откройте файлы и замените учебный текст своим правилом. Тип заметки задаёт `type`; версию всего набора задаёт `okf_version` только в корневом индексе. Источники добавляйте из предоставленных материалов.

Для готового примера:

```sh
cp -R examples/project-knowledge/ru "$work_dir/knowledge"
```

## Проверить, найти и открыть {#read}

```sh
"$work_dir/okf" validate --path "$work_dir/knowledge" --spec auto --strict --check-links --check-orphans --as-of 2026-11-27 --max-warnings=1
"$work_dir/okf" search "$work_dir/knowledge" --query "48 часов оператор" --limit 5
"$work_dir/okf" view "$work_dir/knowledge" --output "$work_dir/knowledge.html" --as-of 2026-11-27 --lang ru
"$work_dir/okf" info "$work_dir/knowledge" --spec auto
"$work_dir/okf" parse "$work_dir/knowledge/retry-policy-current.md" --format json
```

Ожидайте `PASS` с одним предупреждением. На дату примера прежнее правило пора пересмотреть. Поиск вернёт действующее правило и его источник. Откройте `knowledge.html` в рабочей папке примера и перейдите к источнику. Команды `info` и `parse` показывают сводку базы и данные самой заметки.

`--spec auto` использует объявление в корневом индексе и по умолчанию читает как 0.3. Для необъявленного набора со старыми правилами укажите `--spec 0.2`. Незнакомая версия остаётся видимой, знакомые поля читаются по правилам 0.3.

## Подготовить существующие Markdown {#setup}

Для импорта достаточно [первого блока команд](#create). Он задаёт `work_dir` и собирает CLI. Создайте две обычные заметки и посмотрите план. Подставлять путь к своим файлам стоит после знакомства с примером.

```sh
mkdir "$work_dir/team-notes"
cat > "$work_dir/team-notes/retries.md" <<'EOF'
# Правило повторной доставки
Повторяйте неудачную доставку 48 часов, затем подключите оператора.
[Действия оператора](operator.md)
EOF
cat > "$work_dir/team-notes/operator.md" <<'EOF'
# Действия оператора
Проверьте причину ошибки перед следующей попыткой.
EOF
"$work_dir/okf" setup --source "$work_dir/team-notes" --target "$work_dir/imported-knowledge" --type Guide --spec 0.3
```

Это предварительный просмотр: целевая папка ещё не создана. Ожидайте два документа, `applicable=true`, `published=false` и `Plan digest`. `Guide` — ваш явный выбор для файлов без типа. Прочитайте план и диагностику, затем скопируйте значение после `Plan digest:`:

```sh
printf 'Вставьте контрольную сумму просмотренного плана: '
read -r plan_digest
```

После ввода суммы выполните следующий блок. Он создаёт новую папку, проверяет результат и собирает HTML.

```sh
"$work_dir/okf" setup --source "$work_dir/team-notes" --target "$work_dir/imported-knowledge" --type Guide --spec 0.3 --apply --plan-digest "$plan_digest"
"$work_dir/okf" validate --path "$work_dir/imported-knowledge" --spec 0.3 --strict --check-links --check-orphans --max-warnings=0
"$work_dir/okf" view "$work_dir/imported-knowledge" --output "$work_dir/imported-knowledge.html" --lang ru
```

Ожидайте `published=true`, проверку без ошибок и два связанных документа в HTML. Исходная папка сохраняется. Если исходники или параметры изменились, получите новый план. Существующая целевая папка, неподдерживаемые вложения/ссылки, повреждённые метаданные и символические ссылки блокируют подготовку; для повторного применения выбирайте новый целевой путь. Условия и пределы — в [контракте подготовки Markdown]({{ '/ru/contracts/markdown-setup/' | relative_url }}).

## Посмотреть связи и оформить файлы {#graph}

Работаем с [копией учебной базы](#create). Команда `impact` покажет, почему после изменения требований стоит перепроверить три заметки. Последняя команда перезапишет индекс в копии.

```sh
"$work_dir/okf" graph "$work_dir/knowledge" --format mermaid
"$work_dir/okf" impact "$work_dir/knowledge" --id source-material --depth 2
"$work_dir/okf" fmt "$work_dir/knowledge/retry-policy-current.md"
"$work_dir/okf" index "$work_dir/knowledge" --spec auto
```

Граф показывает связи документов. `fmt` без `-w` печатает результат для просмотра; `fmt -w` записывает его. `index` обновляет индекс набора — просмотрите изменения в Git. Эти команды не выполняют миграцию и не добавляют сведения о проверке. YAML `relations` — расширение этой реализации; обычные Markdown-ссылки доступны в стандартном формате.

## Переходы и автоматизация {#automation}

Для перехода 0.1 → 0.2 или 0.2 → 0.3 используйте [руководство миграции]({{ '/ru/migration/' | relative_url }}). Для API и всех MCP-инструментов, включая `search_sections`, см. [справочник]({{ '/ru/reference/' | relative_url }}). Изменения через MCP выполняйте парами предварительного просмотра и применения; переносите контрольную сумму и ревизию из полученного плана, а не придумывайте их.

В Go используйте контракты пакетов `bundle`, `validator`, `retrieval`, `setup`, `viewer`, `graph`, `mutation` и `store`; CLI и MCP предоставляют доступ к их операциям. При работе с датами задавайте явный `--as-of`: дата для стандартного профиля или время со смещением для `instant-0b87c52`.

## Если не получилось {#troubleshooting}

При несовпадении версии исправьте объявление или выбранный режим после проверки исходных документов. При предупреждениях прочитайте отчёт: `--max-warnings=0` делает каждое предупреждение причиной ненулевого кода выхода. При существующем HTML используйте новый путь или явно `--overwrite`. `okf help` и справочник показывают полный набор команд и параметров.
