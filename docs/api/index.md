# HTTP API

Зарегистрируйте email в нижнем регистре и пароль через `POST /auth/register`. При регистрации пароль должен содержать не менее 12 символов Unicode и занимать не более 72 байт UTF-8. После успешного входа `POST /auth/login` возвращает `204` и устанавливает cookie `session` с `HttpOnly` и `SameSite=Strict`. Для HTTPS сервис также устанавливает `Secure`.

- `GET /users/me` возвращает профиль пользователя по cookie сессии.
- `POST /auth/logout` завершает текущую сессию и очищает cookie.
- Внутренний `GET /internal/auth/session` возвращает `204` с заголовком `X-UserId` или `401`, если действующей сессии нет.

По умолчанию сессия действует 30 дней с момента входа. Ошибки API содержат поля `code` и `error`.

[Скачать OpenAPI](server/auth/openapi.yaml)

<swagger-ui src="server/auth/openapi.yaml"/>
