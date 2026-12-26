---
title: "Навык OKF для агента"
description: "Навык OKF для агента"
permalink: /ru/skill/
---

{% include nav_ru.html %}

<span id="agent-skill"></span>

# Установить навык OKF для агента {#page-top}

Навык `open-knowledge-format` даёт агенту инструкции: как читать и создавать заметки, указывать источники и проверять результат. Он пригодится, когда вы хотите поручить агенту работу с набором знаний. Инструменты MCP подключаются отдельно.

## Подготовка {#prerequisites}

Нужны исходный клон OKF, Go 1.25.5 или новее и авторизованный Codex CLI с поддержкой навыков проекта. Пример устанавливает навык только в отдельный учебный каталог, не меняя ваш рабочий проект.

## Установка в проект {#install}

Запустите из корня [клона]({{ '/ru/quickstart/' | relative_url }}#prerequisites). В любом клиенте с поддержкой навыков переносите каталог `skills/open-knowledge-format` целиком, включая `references/`. Ниже показан пример для Codex CLI.

```sh
codex --version
repo_root=$(pwd)
skill_demo_dir=$(mktemp -d)
go build -o "$skill_demo_dir/okf" ./cmd/okf
mkdir -p "$skill_demo_dir/.agents/skills"
cp -R skills/open-knowledge-format "$skill_demo_dir/.agents/skills/open-knowledge-format"
cp -R examples/project-knowledge/ru "$skill_demo_dir/knowledge"
export PATH="$skill_demo_dir:$PATH"
cd "$skill_demo_dir"
codex
```

После выхода можно вернуться в клон командой `cd "$repo_root"`. В Codex откройте список навыков через `/skills` и найдите `open-knowledge-format`. Если его нет, начните новую сессию из `skill_demo_dir` и проверьте `.agents/skills/open-knowledge-format/SKILL.md`.

## Первое применение {#use}

> $open-knowledge-format Открой knowledge/retry-policy-current.md и knowledge/source-material.md. Когда подключить оператора? Сошлись на обе заметки. Запусти `okf validate --path knowledge --spec 0.3 --strict --check-links --check-orphans --as-of 2026-11-27 --max-warnings=1` и объясни предупреждение. Оставь файлы без изменений.

Ожидайте **48 часов**, ссылки на действующее правило и источник, а также вывод команды. Единственное предупреждение относится к истёкшему сроку пересмотра старой заметки `retry-policy.md`. С заданным лимитом проверка пройдёт.

Затем попросите агента выполнить `okf impact knowledge --id source-material`. Он должен назвать оба правила и объяснить, почему стоит перечитать `operator-handoff`. Сверьте чтение файлов и запуски команд с журналом.

## Другие задачи {#tasks}

- Создать заметку: дайте агенту конкретные исходные материалы и попросите связать утверждения с источниками.
- Перейти с 0.1 на 0.2: сначала запросите план по [руководству миграции]({{ '/ru/migration/' | relative_url }}).
- Поддерживать знания после изменений: используйте отдельный навык `okf-maintain` и [руководство обновления]({{ '/ru/knowledge-upkeep/' | relative_url }}).
- Восстановить знания из Git: отдельный навык `okf-backfill` ведёт от истории и материалов к проверенному плану; применяйте изменения после его просмотра.

## Если не получилось {#troubleshooting}

Если `okf` не найден, проверьте `PATH` в оболочке запуска Codex. Если агент только описал проверку, попросите выполнить команду и показать вывод. Если нужна работа через MCP, следуйте [отдельной инструкции]({{ '/ru/getting-started-mcp/' | relative_url }}).

Инструкции навыка и формальная спецификация доступны в [библиотеке документов]({{ '/ru/readings/skills/open-knowledge-format/SKILL/' | relative_url }}). Версия пакета навыка, версия программы и `okf_version` документа независимы. Сведения о производителях и проверках записывайте только по реальным действиям; вложенные computation-ресурсы исполняются только в отдельно выбранной и разрешённой среде.

[Официальная инструкция Codex по навыкам — английский оригинал](https://learn.chatgpt.com/docs/build-skills). Каталоги проекта загружаются из `.agents/skills` от текущей папки до корня репозитория.
