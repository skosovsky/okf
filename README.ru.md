# OKF для Go

Храните правила и решения проекта в Markdown. Команда и агенты могут найти действующую инструкцию, сверить её с источником и понять, какие ещё заметки проверить после изменения требований.

[Открыть пример](https://skosovsky.github.io/okf/demo/project-ru.html#retry-policy-current) · [Руководства](https://skosovsky.github.io/okf/ru/documentation/) · [CLI, Go и MCP](https://skosovsky.github.io/okf/ru/reference/) · [English](README.md)

## Попробовать на готовом примере

В учебной базе срок повторной доставки задания вырос с 24 до **48 часов**. Откройте источник под действующим правилом. В разделе **Что перепроверить** видны оба правила и инструкция оператора, которая ссылается на новое правило. Всё работает в браузере без установки.

Для запуска в терминале нужны Git, Go 1.25.5 или новее и оболочка POSIX. Выполните команды из любой папки. Клон и программа попадут в новый временный каталог.

```sh
demo_dir=$(mktemp -d)
git clone --depth 1 https://github.com/skosovsky/okf.git "$demo_dir/src"
cd "$demo_dir/src"
go build -o "$demo_dir/okf" ./cmd/okf
"$demo_dir/okf" search examples/project-knowledge/ru --query "48 часов оператор" --limit 5
"$demo_dir/okf" impact examples/project-knowledge/ru --id source-material --depth 2
```

Поиск находит `retry-policy-current.md` и источник. В отчёте о связях три заметки. Путь из двух ссылок от `operator-handoff` объясняет, почему стоит перечитать инструкцию оператора. [Проверить базу и собрать HTML](https://skosovsky.github.io/okf/ru/quickstart/).

## Установить инструменты

```sh
go install github.com/skosovsky/okf/cmd/okf@latest
go install github.com/skosovsky/okf/cmd/okf-mcp@latest
```

Добавьте в `PATH` каталог из `go env GOBIN`. Если вывод пустой, используйте `$(go env GOPATH)/bin`. Проверьте версии программы и формата командой `okf version --json`. Для локального примера достаточно CLI.

## Как это работает

Open Knowledge Format описывает папку Markdown-файлов с метаданными, ссылками и корневым `index.md`. Здесь собраны библиотеки Go, CLI, MCP-сервер со stdio, навыки для агентов и автономный HTML-просмотрщик. Файлы можно редактировать напрямую и обсуждать изменения в Git.

При создании базы и при чтении без объявления версии используется OKF 0.3. Для старой базы без декларации укажите `--spec 0.2`. Перед изменением версии откройте [руководство по миграции](https://skosovsky.github.io/okf/ru/migration/).

Валидатор проверяет структуру и ссылки. Сверьте утверждение с материалом из `sources`. Сведения в `generated` и `verified` вносите, когда знаете, кто и когда создал или проверил заметку. Инструменты не выполняют встроенные вычисления и не меняют статус проверки из-за найденной ссылки.

## Дальше

- [Подготовить свои Markdown-файлы](https://skosovsky.github.io/okf/ru/toolkit/#setup) или [подключить агента по MCP](https://skosovsky.github.io/okf/ru/getting-started-mcp/).
- [Установить навык](https://skosovsky.github.io/okf/ru/skill/) и [пересмотреть знания после изменений](https://skosovsky.github.io/okf/ru/knowledge-upkeep/).
- [Сверить локальную семантическую модель](https://skosovsky.github.io/okf/ru/reference/#models) или [проверять базу в CI](https://skosovsky.github.io/okf/ru/github-action/).
- [Примеры](examples/README.ru.md) · [Релизы](https://github.com/skosovsky/okf/releases) · [Настройка для разработки](AGENTS.md).
