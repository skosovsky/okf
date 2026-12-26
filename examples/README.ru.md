# Примеры OKF

## Первое правило с источником

[Русские файлы](project-knowledge/ru/index.md) показывают изменение с 24 до **48 часов**. Перейдите от [прежнего правила](project-knowledge/ru/retry-policy.md) к [действующему](project-knowledge/ru/retry-policy-current.md) и [требованиям](project-knowledge/ru/source-material.md). Пример вымышленный. ID в обоих языках совпадают.

[Открыть автономный пример](https://skosovsky.github.io/okf/demo/project-ru.html#retry-policy) · [Выполнить команды локально](https://skosovsky.github.io/okf/ru/quickstart/)

Из корня репозитория выполните `go run ./cmd/okf impact examples/project-knowledge/ru --id source-material`. Третья найденная заметка, [инструкция для оператора](project-knowledge/ru/operator-handoff.md), ссылается на действующее правило. Срок хранится в самом правиле.

## Сверить версию модели

В [заметке о метрике](model-review/jobs.md) указан хеш [модели доставки](model-review/models/delivery.ossie.yaml). Выполните команды из корня репозитория. Сначала увидите `match`. После добавления пустой строки во временную копию получите `changed` и код выхода 2. Сравните определения перед тем, как менять хеш проверенной версии. [Поля и коды выхода](https://skosovsky.github.io/okf/ru/reference/#models).

```sh
model_demo=$(mktemp -d)
go build -o "$model_demo/okf" ./cmd/okf
cp -R examples/model-review "$model_demo/knowledge"
"$model_demo/okf" check-models "$model_demo/knowledge"
printf '\n' >> "$model_demo/knowledge/models/delivery.ossie.yaml"
"$model_demo/okf" check-models "$model_demo/knowledge" --json
```

## Архитектура репозитория

[knowledge/](../knowledge/index.md) описывает устройство этого репозитория и ссылается на реальные исходники. Заметки остаются на английском языке. Начните с [Package boundaries](https://skosovsky.github.io/okf/demo/knowledge.html#architecture). [Руководство по чтению и обновлению](https://skosovsky.github.io/okf/ru/knowledge/).

## Данные для проверки реализации

[fixtures/v02/corpus.yaml](../fixtures/v02/corpus.yaml) перечисляет:

- `positive/minimal`: минимальные обязательные поля.
- `positive/canonical`, `positive/appendix-a`: источники, проверку, жизненный цикл и вычисления.
- `compat/*`: чтение 0.1, смешанных сведений об источниках и будущих версий.
- `adversarial/optional-shapes`: неправильные формы необязательных полей.

Эти наборы проверяют реализацию; они не заменяют пользовательское руководство. URL вроде `example.invalid` — условные тестовые адреса. Ресурсы computation, executor и attester — неисполняемые тестовые данные. Для преобразования старых документов используйте [руководство миграции](https://skosovsky.github.io/okf/ru/migration/).
