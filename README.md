# Users Service

Сервис аутентификации Hedgehog PM: регистрация, вход по email и паролю,
JWT access-токены, refresh-сессии, выход и смена пароля. Стек: Go, Echo, PostgreSQL.

## Запуск

Нужны Go версии из `go.mod` и запущенный Docker Desktop (Linux containers). Из каталога `users-service`
выполните в PowerShell:

```powershell
docker compose up -d --wait
$env:DATABASE_URL = 'postgres://users:users@localhost:5434/users?sslmode=disable'
$env:PUBLIC_ORIGIN = 'http://localhost:8081'
$env:JWT_SECRET = 'local-development-jwt-secret-32-bytes'
go run ./cmd/migrate
go run ./cmd/service
```

Compose запускает только PostgreSQL на `localhost:5434`. Локальные креды
`users/users`, база `users`, заранее заданы в `compose.yaml`.
Go читает переменные окружения, без загрузки `.env` и скриптов запуска.
JWT_SECRET в примере — фиксированный ключ только для локальной разработки.
API доступен на `http://localhost:8081`.
Локально можно работать по HTTP. Для фронтенда на другом порту настройте proxy
в dev-server и PUBLIC_ORIGIN — см. [настройку окружения](docs/setup.md).

```sh
docker compose logs -f postgres
docker compose down
```

API останавливается по Ctrl+C в терминале запуска. Остановка Compose сохраняет данные БД.

## Проверки

Нужны Go версии из `go.mod` и `make`. Команды выполняются из `users-service`:

```sh
make fmt                  # форматирование
make lint                 # линтер и проверка архитектуры
go test ./...             # тесты
go build ./cmd/...        # сборка сервиса и мигратора
make check-generated      # проверка сгенерированного кода
make docs-build           # строгая сборка документации
```

Для интеграционных тестов задайте `TEST_DATABASE_URL` на отдельную БД
с применёнными миграциями; без переменной PostgreSQL-тесты пропускаются.
Инструкции по миграциям, race-проверке, генерации SQL/OpenAPI и особенностям
линтера в Windows — в [руководстве разработчика](docs/development.md).

## Документация

`make docs` запускает документацию на `http://127.0.0.1:8000`.
В Windows без make: `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/docs.ps1`.

[Настройки](docs/setup.md) · [Быстрый старт](docs/quick-start.md) ·
[API](docs/api/index.md) · [Архитектура](docs/architecture.md) ·
[Ограничения](docs/limitations.md)
