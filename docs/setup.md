---
title: Запуск и конфигурация
---

# Запуск и конфигурация

Нужны Go версии из `go.mod` и запущенный Docker Desktop (Linux containers).
База работает в Docker, миграции и API — локально. Из корня проекта:

```powershell
docker compose up -d --wait
$env:DATABASE_URL = 'postgres://users:users@localhost:5434/users?sslmode=disable'
$env:PUBLIC_ORIGIN = 'http://localhost:8081'
$env:JWT_SECRET = 'local-development-jwt-secret-32-bytes'
go run ./cmd/migrate
go run ./cmd/service
```

Как в service-tracker, Compose содержит фиксированные локальные креды БД:
пользователь `users`, пароль `users`, база `users`, порт хоста `5434`.
Сервис и мигратор читают DATABASE_URL из окружения. `.env` не загружается.
Пример JWT_SECRET предназначен только для локальной разработки; для другого
окружения установите свой ключ длиной не менее 32 байт.

В Makefile задан локальный DATABASE_URL по умолчанию для команд `make`,
например `make migrate`. Это не устанавливает переменные в терминале:
для прямого `go run` нужны переменные, показанные выше, или настройки запуска IDE.
Миграции выполняются отдельно перед запуском. API останавливается по Ctrl+C,
БД — командой `docker compose down`, без удаления тома.

| Переменная | По умолчанию | Требования |
| --- | --- | --- |
| `DATABASE_URL` | Нет | Строка подключения PostgreSQL |
| `PUBLIC_ORIGIN` | Нет | Origin приложения без пути и завершающего `/` |
| `JWT_SECRET` | Нет | Устанавливается вручную, не менее 32 байт |
| `HTTP_ADDR` | `127.0.0.1:8081` | Адрес локального API |
| `JWT_ISSUER` | `hedgehog-users` | Issuer JWT |
| `JWT_AUDIENCE` | `hedgehog-pm` | Audience JWT |
| `ACCESS_TTL` | `15m` | От `1s` до `1h` |
| `REFRESH_TTL` | `720h` | От `1m` до `2160h` |

Длительности задаются в формате Go: `30m`, `720h`, не `30d`.
Смена JWT_SECRET делает прежние access-токены недействительными.

## Локальный frontend по HTTP

HTTP разрешён для localhost и loopback-адресов (127.0.0.1, ::1).
Например, для Vite на `http://localhost:5173` задайте в терминале:

```powershell
$env:PUBLIC_ORIGIN = 'http://localhost:5173'
```

Остановите API по Ctrl+C и снова выполните `go run ./cmd/service`.
В существующий конфиг Vite добавьте:

```javascript
server: {
  proxy: {
    '/auth': { target: 'http://127.0.0.1:8081' },
    '/users': { target: 'http://127.0.0.1:8081' },
  },
}
```

Браузер вызывает относительные `/auth/*` и `/users/*` на origin dev-server.
Клиент использует `credentials: 'same-origin'` и `X-CSRF-Protection: 1` для POST.
CORS не нужен при этой схеме. Не смешивайте localhost и 127.0.0.1 в браузере.

Cookie называется `refresh_token`: HttpOnly, SameSite=Strict, Path=/, без Domain.
При локальном HTTP флаг Secure отсутствует. При HTTPS PUBLIC_ORIGIN он включён;
TLS завершает внешний proxy. Для нелокального origin обязателен HTTPS.
При переходе со старой версии нужно войти заново: имя cookie изменилось.
Встроенных ограничений частоты и параллельности запросов нет.

## База данных

Данные сохраняются в именованном томе; `docker compose down` его не удаляет.
POSTGRES_USER/PASSWORD/DB применяются при первой инициализации пустого тома.
Изменение Compose не меняет пароль уже существующего пользователя PostgreSQL.
`sslmode=disable` предназначен для локальной БД, удалённое подключение требует TLS.
TEST_DATABASE_URL должен указывать на отдельную тестовую базу с хоста.

[Быстрый старт](quick-start.md) · [Проверки](development.md)
