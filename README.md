# Users Service

HTTP API для регистрации, входа по email и паролю и управления сессиями. Сервис написан на Go и хранит пользователей в PostgreSQL, а сессии — в Redis.

[Локальный запуск и настройки](docs/setup.md) · [API](docs/api/index.md) · [Схема базы](docs/architecture.md)

## Запуск

Нужны Go версии из `go.mod` и запущенный Docker Desktop с Linux containers.
Все команды выполняются из папки `users-service`.

Создайте в ней файл `.env` с локальными настройками:

```dotenv
DATABASE_URL=postgres://users:users@localhost:5434/users?sslmode=disable
PUBLIC_ORIGIN=http://localhost:8081
REDIS_URL=redis://localhost:6381/0
```

Запустите PostgreSQL и Redis, примените миграции и запустите API.

```sh
docker compose up -d --wait
go run ./cmd/migrate
go run ./cmd/service
```

API доступен на `http://localhost:8081`. Compose запускает PostgreSQL на порту
`5434`, база и пользователь — `users`, пароль — `users`. Мигратор и сервис
автоматически читают `.env` из текущей папки. Приоритет настроек от высшего
к низшему: окружение процесса, `.env.override`, `.env`.

API останавливается по Ctrl+C. Для остановки PostgreSQL и Redis выполните
`docker compose down`; данные сохранятся в Docker-томе.

## Проверки

Из корня репозитория выполните `go build ./cmd/...` для сборки и `make lint` для проверки кода. После изменения OpenAPI выполните `make generate-api`. Команда `make test-e2e` собирает Docker-образ и запускает миграции, API, PostgreSQL и Redis в отдельных контейнерах.

## Документация

Для документации установите зависимости в окружение Python командой `python -m pip install -r requirements-docs.txt`. Команда `python -m mkdocs serve` открывает локальный сервер, `python -m mkdocs build --strict` собирает сайт. По образцу [service-tracker](https://github.com/hedgehog-pm/service-tracker/blob/main/scripts/docs.py) короткий хук MkDocs добавляет в сайт исходный OpenAPI-контракт.
