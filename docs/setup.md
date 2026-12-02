# Локальный запуск

Нужны Docker Compose и версия Go из `go.mod`. В корне репозитория создайте `.env` для локального запуска:

```dotenv
DATABASE_URL=postgres://users:users@localhost:5434/users?sslmode=disable
PUBLIC_ORIGIN=http://localhost:8081
JWT_SECRET=local-development-jwt-secret-32-bytes
```

```sh
docker compose up -d --wait
go run ./cmd/migrate
go run ./cmd/service
```

API по умолчанию слушает `127.0.0.1:8081`. Чтобы остановить сервис, нажмите Ctrl+C. `docker compose down` останавливает PostgreSQL и сохраняет том базы.

Сервис и мигратор читают `.env` и `.env.override` из текущей папки. Приоритет от высшего к низшему: окружение процесса, `.env.override`, `.env`. Для мигратора достаточно `DATABASE_URL` или флага `-dsn`. Для сервиса также обязательны `PUBLIC_ORIGIN` и ключ `JWT_SECRET` длиной от 32 байт. Ключ в примере предназначен для локального запуска.

| Настройка | Значение по умолчанию |
| --- | --- |
| `HTTP_ADDR` | `127.0.0.1:8081` |
| `ACCESS_TTL` | `15m` (от `1s` до `1h`) |
| `REFRESH_TTL` | `720h` (от `1m` до `2160h`) |
| `JWT_ISSUER` / `JWT_AUDIENCE` | `hedgehog-users` / `hedgehog-pm` |

`PUBLIC_ORIGIN` определяет флаг `Secure` у refresh-cookie по схеме HTTP/HTTPS. Если frontend работает на другом порту, укажите его адрес (например, `http://localhost:5173`) и проксируйте `/auth/*` и `/users/*` на API. HTTP разрешён для `localhost` и loopback-адресов. Для внешнего origin нужен HTTPS на прокси перед сервисом.
