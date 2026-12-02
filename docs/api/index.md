# HTTP API

Зарегистрируйте email и пароль через `/auth/register`, затем вызовите `/auth/login`. Пароль при регистрации и смене должен содержать не менее 12 символов Unicode и занимать не более 1024 байт UTF-8. Вход возвращает `access_token` в JSON и устанавливает HttpOnly cookie `refresh_token` с `SameSite=Strict`. При HTTPS в `PUBLIC_ORIGIN` сервис также устанавливает флаг `Secure`.

- Для `/users/me` и `/auth/change-password` передавайте `Authorization: Bearer <access_token>`.
- Для `/auth/refresh` и `/auth/logout` передавайте cookie. После успешного refresh используйте новую cookie. Ошибки API содержат поля `code` и `error`.

[Скачать OpenAPI](server/auth/openapi.yaml)

<swagger-ui src="server/auth/openapi.yaml"/>
