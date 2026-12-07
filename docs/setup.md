# Локальный запуск

Нужны Docker Compose и версия Go из `go.mod`. В корне репозитория создайте `.env` для локального запуска:

```dotenv
DATABASE_URL=postgres://users:users@localhost:5434/users?sslmode=disable
PUBLIC_ORIGIN=http://localhost:8081
REDIS_URL=redis://localhost:6381/0
```

```sh
docker compose up -d --wait
go run ./cmd/migrate
go run ./cmd/service
```

API по умолчанию слушает `127.0.0.1:8081`. Чтобы остановить сервис, нажмите Ctrl+C. `docker compose down` останавливает PostgreSQL и Redis. Данные PostgreSQL сохраняются в томе.

Сервис и мигратор читают `.env` и `.env.override` из текущей папки. Приоритет от высшего к низшему: окружение процесса, `.env.override`, `.env`. Для мигратора достаточно `DATABASE_URL` или флага `-dsn`. Для сервиса также обязательны `PUBLIC_ORIGIN` и `REDIS_URL`.

| Настройка | Значение по умолчанию |
| --- | --- |
| `HTTP_ADDR` | `127.0.0.1:8081` |
| `SESSION_TTL_SECONDS` | `2592000` (30 дней) |

`PUBLIC_ORIGIN` определяет флаг `Secure` у cookie сессии по схеме HTTP/HTTPS. Если frontend работает на другом порту, укажите его адрес (например, `http://localhost:5173`) и проксируйте `/auth/*` и `/users/*` на API. При работе через HTTPS-прокси укажите его публичный origin.
