---
title: "Первый запуск на примере правила доставки"
description: "Сверьте срок с источником и найдите все заметки, которые нужно проверить после изменения требований."
permalink: /ru/quickstart/
---

{% include nav_ru.html %}

<span id="try-okf"></span>

# Найти правило и проверить источник {#page-top}

В старой инструкции сказано ждать 24 часа. В новых требованиях к доставке указано **48 часов**. Какое правило действует и в каких инструкциях его учли?

[Откройте пример в браузере]({{ '/demo/project-ru.html#retry-policy' | relative_url }}). Нажмите **Открыть замену**, прочитайте новое правило и перейдите к источнику. Пример вымышленный. Сроки пересмотра рассчитаны на 27 ноября 2026 года.

## Запустить локально {#prerequisites}

Понадобятся Git, Go 1.25.5 или новее и оболочка POSIX. Выполняйте команды в одном терминале. Они загрузят проект, соберут одну программу и скопируют пример в новый временный каталог. Если вы уже в корне репозитория, пропустите первые две строки.

```sh
git clone --depth 1 https://github.com/skosovsky/okf.git
cd okf
demo_dir=$(mktemp -d)
go build -o "$demo_dir/okf" ./cmd/okf
cp -R examples/project-knowledge/ru "$demo_dir/my-knowledge"
printf '%s\n' "$demo_dir"
```

## Посмотреть правило {#create}

В каталоге, путь к которому вывела команда, откройте `my-knowledge/retry-policy-current.md`. Рядом со сроком стоит сноска `[^requirements]`. Её источник — `source-material.md`. Сравните оба текста перед тем, как принять решение.

## Проверить и открыть {#validate}

```sh
"$demo_dir/okf" validate --path "$demo_dir/my-knowledge" --spec 0.3 --strict --check-links --check-orphans --as-of 2026-11-27 --max-warnings=1
"$demo_dir/okf" view "$demo_dir/my-knowledge" --output "$demo_dir/my-knowledge.html" --as-of 2026-11-27 --lang ru
printf '%s\n' "$demo_dir/my-knowledge.html"
```

Ожидайте **PASS**, ноль ошибок и одно предупреждение. У прежнего правила истёк срок пересмотра. Откройте HTML по напечатанному пути в браузере. Фильтры, ссылки внутри базы и граф работают без сети. **Срок пересмотра** показывает, когда заметку нужно сверить снова.

## Найти ответ {#search}

```sh
"$demo_dir/okf" search "$demo_dir/my-knowledge" --query "48 часов оператор" --limit 5
```

В выдаче найдите `retry-policy-current.md` и `source-material.md`. Номера строк указывают на конкретные фрагменты текста.

## Найти замену {#update}

```sh
"$demo_dir/okf" search "$demo_dir/my-knowledge" --query "прежнему правилу повторяли" --current-only
```

Совпадение относится к старому тексту в `retry-policy.md`. Строка `Current replacement: "retry-policy-current"` указывает на действующее правило. Прежняя проверка человеком сделана до правки и осталась в истории.

## Какие ещё заметки перепроверить {#impact}

```sh
"$demo_dir/okf" impact "$demo_dir/my-knowledge" --id source-material --depth 2
```

Оба правила ссылаются на требования напрямую. Третья заметка, `operator-handoff`, ссылается на действующее правило. При изменении требований откройте и эту инструкцию. Команда оставляет файлы без изменений. Указывайте ID относительно корня базы без `.md`.

[Посмотреть те же цепочки в браузере]({{ '/demo/project-ru.html#source-material' | relative_url }}) или [сверить лимиты и поля JSON]({{ '/ru/reference/' | relative_url }}#impact).

## Если не получилось {#troubleshooting}

- **Команда не найдена**. Проверьте `$demo_dir` в терминале, где запускали сборку. Программа лежит в этом каталоге.
- **HTML уже существует**. Выберите новый путь или передайте `--overwrite`, чтобы заменить свой файл.
- **Пустая выдача**. Проверьте язык примера. Поиск учитывает точные слова в каждом разделе.

Теперь можно [подготовить свои Markdown-файлы]({{ '/ru/toolkit/' | relative_url }}#setup), [установить навык]({{ '/ru/skill/' | relative_url }}) или [подключить инструменты MCP]({{ '/ru/getting-started-mcp/' | relative_url }}).
