---
title: Проверки и генерация
---

# Проверки и генерация

Команды выполняются из корня репозитория. Go-код проверяется штатными командами:

```sh
make fmt
make lint
go test ./...
go build ./cmd/...
```

## Интеграционные тесты

Создайте отдельную PostgreSQL-базу и примените миграции. Не используйте рабочую БД.

```powershell
$env:DATABASE_URL = '<connection-string-to-test-database>'
go run ./cmd/migrate
$env:TEST_DATABASE_URL = $env:DATABASE_URL
go test ./...
```

Без TEST_DATABASE_URL тесты с PostgreSQL пропускаются. С переменной проверяются
регистрация, целочисленный ID в HTTP, вход, refresh, смена пароля и отзыв сессий,
а также конкурентная ротация, истечение токена и защита от входа со старым хешем.

Для детектора гонок нужны CGo и совместимый C-компилятор:

```sh
go test -race ./internal/api/... ./internal/usecase/... ./internal/repository/...
```

`make lint` запускает исходные команды golangci-lint и go-arch-lint v1.19.0
напрямую, без Docker-обёртки. Конфигурация и правила линтера не изменяются.
У go-arch-lint v1.19.0 остаётся проблема сопоставления путей в Windows:
он может отклонять разрешённые конфигурацией зависимости. Для проверки
архитектуры без этой ошибки используйте Linux; локальная команда не скрывает сбой.

## Генерация SQL и HTTP

SQL редактируется в `internal/repository/user/queries.sql`, API — в
`api/server/auth/openapi.yaml`. Сгенерированные Go-файлы вручную не правятся.

После миграции тестовой БД задайте PSQL_DSN:

```powershell
$env:PSQL_DSN = $env:TEST_DATABASE_URL
./scripts/generate.ps1
```

В POSIX shell используйте `make generate`. Bob читает схему БД,
oapi-codegen создаёт строгие Echo-обработчики и DTO. После генерации выполните
форматирование, линтер и тесты.

## Документация {#documentation}

Как в service-tracker, используются MkDocs Material, поиск ru/en и Swagger UI.
Версии Python-пакетов закреплены в `requirements-docs.txt`.

```sh
make docs
```

Сайт доступен на `http://127.0.0.1:8000`. Остановка — Ctrl+C.
В Windows команда скачивает uv и Python 3.12 в `.docs-tools` внутри users-service, создаёт `.venv-docs` и устанавливает зависимости. Системный Python не требуется; сломанное окружение восстанавливается автоматически. Кеш также хранится в `.docs-tools/cache`. В Linux/macOS нужен Python 3
(в CI — 3.12) и доступ к индексу Python-пакетов при первой установке.

В Windows без make:

```powershell
./scripts/docs.ps1
./scripts/docs.ps1 -Action build
```

Для строгой сборки без сервера используйте `make docs-build`.
Результат находится в `site/`; этот каталог, `.venv-docs` и `.docs-tools` исключены из Git. Для установки без запуска сервера используйте `make docs-install`. Первая установка требует доступа к GitHub и индексу Python-пакетов.

Навигация и оформление задаются в `mkdocs.yml`, страницы лежат в `docs/`.
Hook `scripts/docs.py` добавляет исходные OpenAPI-файлы в сборку, поэтому
Swagger не требует ручного копирования контракта. Ресурсы Swagger UI входят
в собранный сайт; тема отдельно загружает шрифты Google Fonts.

## Публикация

Workflow `.github/workflows/docs.yml` повторяет механизм tracker: установка
Python 3.12, `mkdocs build --strict`, upload Pages artifact и deploy Pages.
Он запускается при push в main или вручную через workflow_dispatch.

В настройках репозитория GitHub Pages выберите источник GitHub Actions.
`site_url` в mkdocs.yml рассчитан на
`https://hedgehog-pm.github.io/users-service/`; при другом имени репозитория
или домене измените его. Добавление workflow не означает, что сайт уже опубликован.
