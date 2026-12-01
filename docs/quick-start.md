---
title: Зарегистрироваться и войти
---

# Зарегистрироваться и войти

Сначала [запустите сервис](setup.md). Примеры используют
локальный HTTP API `http://localhost:8081`. Команды ниже рассчитаны на
POSIX shell; в PowerShell вызывайте `curl.exe` и переносите команду в одну строку.

## Зарегистрируйтесь

```sh title="POST /auth/register"
curl http://localhost:8081/auth/register \
  -H 'X-CSRF-Protection: 1' \
  --json '{"email":"user@example.com","password":"a long password 123"}'
```

Пароль должен содержать не менее 12 Unicode-символов и занимать не более 1024 байт.
Email должен быть адресом без отображаемого имени. Подтверждение email не требуется.

```json title="Пример ответа · 201 Created"
{
  "id": 1,
  "email": "user@example.com",
  "created_at": "2026-11-24T10:00:00Z"
}
```

Значения ID и времени в примере условные. Повторная регистрация того же адреса,
включая другой регистр букв, возвращает `409 Conflict`.
Регистрация сама по себе не выдаёт токены.

## Войдите

```sh title="POST /auth/login"
curl http://localhost:8081/auth/login \
  -c cookies.txt \
  -H 'X-CSRF-Protection: 1' \
  --json '{"email":"user@example.com","password":"a long password 123"}'
```

```json title="Форма ответа · 200 OK"
{
  "access_token": "<signed-jwt>",
  "token_type": "Bearer"
}
```

Скопируйте `access_token` из ответа. Refresh-токен находится в заголовке
`Set-Cookie`; curl сохранит его в `cookies.txt`. Файл содержит секрет сессии,
поэтому не добавляйте его в репозиторий и удалите после проверки.

При неизвестном email и неверном пароле ответ одинаков: `401 unauthorized`.

## Получите свои данные

```sh title="GET /users/me"
curl http://localhost:8081/users/me \
  -H 'Authorization: Bearer <access_token>'
```

В ответе `200 OK` будут `id`, `email` и `created_at`, без паролей и токенов.

Далее можно [обновить сессию или выйти](guides/sessions.md),
[сменить пароль](guides/password.md) или [подключить frontend](guides/browser.md).
