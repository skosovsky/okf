# OKF

## Что это
Go-библиотека и инструменты для работы с базами знаний Open Knowledge Format. Разработчики и агенты проверяют Markdown, ищут связи, готовят изменения и публикуют их с проверкой ревизии.

## Структура
- cmd/ — okf, okf-mcp (stdio), okf-action, okf-backfill и okf-upkeep.
- internal/ — обработчики CLI, MCP и общие правила разбора.
- bundle/, validator/, graph/, retrieval/, viewer/ — чтение и представления.
- mutation/, store/ — планирование и запись. setup/, backfill/, upkeep/ — прикладные сценарии.
- fixtures/ — контрактные данные. docs/ — [карта и задачи](docs/README.md).

## Команды
Работай из корня полного клона с историей v0.3.0. Сначала прочитай ближайший AGENTS.md. На новом месте выполни make setup, затем make check.
- Установка — make setup. Сборка пяти программ в bin/ — make build.
- Запуск проверки базы knowledge/ — make run. Справка после сборки — bin/okf -h.
- Тесты — make test. Линтер — make lint. Форматирование — make fmt.
- Перед коммитом — make check. Дополнительно make integration (race и Node, нужен C-компилятор). Отдельно CI проверяет GitHub Action.
- make lint-full показывает и старые замечания. Обычный lint проверяет gofmt и vet целиком, golangci-lint по изменениям с v0.3.0.

## Окружение
Linux amd64/arm64, Bash, Make, Git, curl, tar, CA, Node 18+. Установка Go 1.27.5 и golangci-lint 2.14.0 локальная. На macOS заранее поставь Go 1.27.5. Опции кэша в .env.example. Внешних сервисов и ключей для check нет.

Для Linux-контейнера под root установи util-linux и выполняй проверки через `setpriv --bounding-set=-dac_override,-dac_read_search make check`. С полными правами root тест bundle.TestTraversalErrors не может воспроизвести отказ чтения. Для make test и make integration используй тот же префикс. Сценарий установки приведён в [аудите](docs/ai-native-audit.md).

## Задачи
В docs/tasks/ выстави status: in-progress при старте. После проверки укажи done и ссылку на коммит отдельной правкой. Формат в docs/README.md.

## Соглашения
Сначала контракт и тест (Arrange, Act, Assert), затем реализация. Go, gofmt, экспортируемые имена и комментарии на английском. Conventional Commits, одно изменение за коммит. Поддерживай обе редакции публичной документации и реестр docs/_data/documentation.yml.

## Нельзя
Не коммить секреты. Не меняй публичные API без задачи, не удаляй тесты ради сборки, не правь закреплённые спецификации вручную. Не публикуй релизы без поручения.

## Релиз
Только по явному поручению после успешного CI на опубликованной чистой main выполни make release patch. Нужен авторизованный GitHub CLI (gh). Команда проверяет успешные CI и Action integration для точного SHA через GitHub и публикует следующий аннотированный patch-тег в origin. GitHub Release оформляется отдельно.
