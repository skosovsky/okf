# Аудит OKF от 22 декабря 2026

База — опубликованная main, 19a8fb3 (v0.3.0). По решению владельца работа велась прямо в main в отдельном клоне. Исходники Go и продуктовые контракты не менялись.

## Результаты

| Пункт | До | После | Основание |
|---|---|---|---|
| 1. Рабочее дерево | ❌ | ⚠️ | Исходная папка на Mac содержит 209 изменённых и 274 новых файла. Чистый клон отделяет опубликованное состояние от локальных копий. |
| 1. Remote | ⚠️ | ✅ | origin — github.com/skosovsky/okf. Локальная main на Mac была 0d01adc, GitHub уже содержал 19a8fb3. Для публикации используется свежая main. |
| 1. Пути | ⚠️ | ⚠️ | В go.mod нет replace. Единственная отслеживаемая ссылка fixtures/link/symlink-ignored/alias.md ведёт на real.md. В docs/_tasks/okf-v03/acceptance.md есть временные пути исторических проверок, они не нужны для сборки. |
| 1. Игнор | ❌ | ✅ | .gitignore покрывает bin, dist, .tools, .env, IDE, кэши и ОС. .env.example включён явно. |
| 1. Артефакты | ✅ | ✅ | git ls-tree -rl, максимум около 1,1 МБ у docs/images/01-hero.png. Дампов и готовых программ не выявлено. Логи evidence — история проверок. |
| 1. Секреты | ⚠️ | ⚠️ | Поиск в рабочем дереве и git log --all -p чистого клона по token, secret, password, api_key и BEGIN PRIVATE KEY. Подтверждённых секретов нет. Похожее на ключ значение в internal/mcpserver/actionable_errors_test.go синтетическое. Поиск по словам не гарантирует полноту. |
| 2. Инструкции | ❌ | ✅ | Корневой AGENTS.md и 14 локальных инструкций. Карта команд, соглашения и ограничения. |
| 2. Запуск | ❌ | ✅ | make setup, build, fmt, lint, test, check, run. make run проверил 12 файлов knowledge без ошибок и предупреждений. |
| 3. Сборка | ❌ | ✅ | Makefile собирает пять команд в bin/ и все пакеты. До появления Makefile два вызова make check возвращали No rule to make target. |
| 3. Линтер | ❌ | ⚠️ | gofmt и vet для всего проекта, .golangci.yml для изменений от 19a8fb3. make lint-full на macOS выявил 127 unused и 17 ineffassign. Рекомендуется отдельный разбор до удаления кода. |
| 4. Версии | ⚠️ | ✅ | go.mod задаёт минимум 1.25.5, go.sum фиксирует модули. scripts/setup.sh проверяет SHA-256 Go 1.27.5 и golangci-lint 2.14.0. |
| 4. Установка | ❌ | ✅ | Чистый Debian bookworm-slim arm64, без предустановленного Go. Node 18.20.4 из Debian, версия системного пакета зависит от обновлений дистрибутива. |
| 4. Переменные и сервисы | ⚠️ | ✅ | .env.example, локальная файловая система и Git. Базы, очереди, токены и генерация исходников не нужны. |
| 5. Скорость и порядок | ⚠️ | ⚠️ | Полный набор занимает минуты. Для короткого цикла запускай go test по пакету. Независимость всех перестановок не доказана. |
| 5. Интеграция | ⚠️ | ✅ | make integration для race и проверок навыков. Локальные сценарии с Git и CLI входят в go test. GitHub Action отдельно в .github/workflows/action-integration.yml. |
| 5. Диагностика | ✅ | ✅ | Команды сохраняют вывод Go, линтер показывает файл, строку и правило, проверка формата печатает пути. |
| 6. Навигация | ⚠️ | ✅ | docs/README.md, docs/architecture.md, docs/decisions/0004-agent-workflow.md. ADR 0001–0003 остались в docs/adr для сохранения ссылок. |
| 6. Задачи | ❌ | ✅ | 50 карточек в docs/tasks. Формат и допущения по датам, статусам и приоритетам в docs/README.md. Архив, переводы и промежуточные отчёты обозначены отдельно. |
| 7. Пакеты | ⚠️ | ⚠️ | cmd, internal и публичные пакеты в корне модуля. Карта потоков добавлена. Находки unused требуют проверки по платформам. |
| 7. Точки входа | ✅ | ✅ | cmd/okf, okf-mcp, okf-action, okf-backfill, okf-upkeep. MCP использует stdio. |
| 8. CI | ⚠️ | ✅ | .github/workflows/ci.yml выполняет make setup и make check. Отдельные проверки платформ, снимков, race и модулей сохранены. |

## Что осталось на Mac

Сравнение blob SHA с GitHub подтвердило совпадение 284 файлов без суффикса копии. Среди 199 новых путей с суффиксом « 2» у 151 совпало содержимое, 45 отличаются, у трёх нет пары при простом снятии суффикса. В исходной .git есть некорректные имена refs с таким же суффиксом. Для работы нужен свежий клон. Решение о локальных копиях остаётся владельцу.

Файлы не удалялись, из индекса ничего не исключалось. Из Linux job убраны отдельные вызовы vet, test и build, поскольку они входят в make check. Восемь локальных заданий, скрытых глобальным игнором .cursor, перенесены с нормализацией конечных пробелов. Полные исходники остальных задач сохранены по старым адресам.

## Коммиты

- c8a2781 chore: ignore local build outputs and document optional caches
- e61ea6e build: bootstrap pinned tools and unify offline Go checks
- b29c285 docs: add repository and package guidance for agents
- c189fc9 docs: index architecture and migrate 50 historical tasks without moving sources
- f1d3b08 docs: correct uncapped lint baseline
- fef3dfc ci: run make check and guard explicit patch tagging from main
- ebfa571 docs: explain each archived task and point to acceptance sections
- f150ce7 Проверка CI по SHA перед публикацией и лимит 25 минут на пакет для медленных дисков.
- Коммит отчёта и последующие уточнения доступны через git log --oneline -- docs/ai-native-audit.md.

## Проверки и публикация

Первая проверка исходной версии на нагруженном Mac превысила стандартные 10 минут на пакет в bundle, internal/mcpserver и store/fs. Таймаут относится к пакету целиком. В Makefile он увеличен до 25 минут. Один промежуточный Linux-запуск столкнулся с параллельным экземпляром golangci-lint. Не запускай два make check одновременно в одном окружении.

Проверка документации прошла отдельно. В Debian после установки отключена сеть. Статус проверок конкретного коммита доступен в [CI](https://github.com/skosovsky/okf/actions/workflows/ci.yml). Для релиза нужны права Git на публикацию тега и авторизованный gh для чтения Actions. Проверка на грязной main отклонила публикацию. Команда make release patch требует успешных CI и Action integration на том же SHA. Команда опубликована в Makefile. После успешных [CI](https://github.com/skosovsky/okf/actions/runs/50958062875) и [Action integration](https://github.com/skosovsky/okf/actions/runs/50958063102) команда make release patch опубликовала аннотированный тег [v0.3.1](https://github.com/skosovsky/okf/releases/tag/v0.3.1) на bdd1dfc. На момент публикации удалённая main и тег совпадали. Следующая правка уточняет инструкции облака. Отдельный GitHub Release не запрашивался.

На Debian с полными правами root автономный make check выявил одну ошибку в TestTraversalErrors. Каталог с правами 000 оставался доступным. С отключёнными DAC_OVERRIDE и DAC_READ_SEARCH тот же тест прошёл. Для обычного пользователя достаточно make check. Если агент продолжает работать под root, запускай проверки через setpriv, как ниже. Никакие тесты не пропускаются.

## Облачная среда

| Поле | Что вписать | Почему |
|---|---|---|
| Название | OKF Go toolkit | Одна среда на модуль |
| Описание | Разработка библиотеки, CLI, MCP и документации OKF на Linux | Для задач docs/tasks и проверок изменений |
| Репозиторий | skosovsky/okf, main, полный клон | Нужна история до 19a8fb3 для линтера |
| Установка | Bash ниже, из корня Debian 12 под root | Повторная установка проверяет версии |
| Навык запуска | Прочитать AGENTS.md и локальные инструкции, проверить git status -sb, выполнить проверку из скрипта ниже с учётом прав, открыть docs/README.md | Отдельный навык не требуется |
| Git | Ограничить skosovsky/okf, по умолчанию чтение | Запись только при поручении на публикацию |
| Сеть установки | deb.debian.org и security.debian.org для apt, go.dev и dl.google.com для Go, proxy.golang.org и storage.googleapis.com для модулей, sum.golang.org для сумм, github.com и release-assets.githubusercontent.com для линтера | Произвольный интернет не нужен. Политика Git должна допускать HTTPS-загрузку архива линтера |
| Сеть работы | Отключить после установки | make check использует локальные модули с GOPROXY=off |
| Переменные | GOPROXY для прокси, GOCACHE для сборки, GOMODCACHE для модулей. Все можно оставить пустыми | Работают значения по умолчанию |
| HTTP-секреты | Нет | Публичные зависимости. Публикация отдельно через авторизованный Git |
| HTTP-превью | Нет | Viewer создаёт HTML, MCP работает по stdio |
| SSH, VPN/Tailscale, OIDC | Не нужны | Нет закрытых сервисов |

```bash
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y --no-install-recommends bash ca-certificates curl git make tar gzip nodejs gcc libc6-dev util-linux
make setup
setpriv --bounding-set=-dac_override,-dac_read_search make check
```

Для непривилегированного пользователя подготовь образ с этими пакетами и выполни make setup && make check. Рабочая папка и домашние кэши должны сохраняться между установкой и запуском.

## Итоговая проверка

[CI тега v0.3.1](https://github.com/skosovsky/okf/actions/runs/50959669646) прошёл. В отдельном клоне Debian ARM64 без сети после установки инструментов и модулей прошли повторный make setup, make check через setpriv и make run. Go повторно использовал кэш уже успешных пакетов. В knowledge проверено 12 файлов, ошибок и предупреждений нет.

Для временных файлов оставь обычный дисковый /tmp. В дополнительном эксперименте tmpfs на 4 ГБ не вместил одновременно инструменты, кэши, сборку и данные тестов bundle. Точный минимум не измерялся. После тега менялись только инструкции и этот отчёт (1b0d033 и настоящее уточнение).

### Повторная проверка после релиза

На d2319fa при повторе автономного make check в том же Debian ARM64 упал тест отмены AttributionsContext. Отдельный прогон воспроизвёл один сбой за 20 повторов. Это ограничивает воспроизводимость даже при успешном CI. Код и тесты не менялись. Подробности и команда для диагностики в [задаче 0051](tasks/0051-attribution-cancellation.md). В дополнение к 50 архивным карточкам появилась одна открытая задача.
