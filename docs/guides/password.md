---
title: Смена пароля
---

# Смена пароля

Нужны действующий access-токен, текущий пароль и новый пароль.
Новый пароль проходит ту же проверку, что при регистрации: минимум 12
Unicode-символов, максимум 1024 байта.

```sh title="POST /auth/change-password"
curl http://localhost:8081/auth/change-password \
  -H 'Authorization: Bearer <access_token>' \
  -H 'X-CSRF-Protection: 1' -b cookies.txt -c cookies.txt \
  --json '{
    "current_password": "a long password 123",
    "new_password": "another long password 456"
  }'
```

После `204 No Content` сервис сохраняет новый хеш пароля, отзывает все
refresh-сессии пользователя и удаляет refresh cookie в ответе.
Эти изменения в БД выполняются в одной транзакции.

Войдите заново с новым паролем. Старый пароль больше не подходит.
Уже выданные access JWT не отзываются немедленно и действуют до истечения.

| Ответ | Что делать |
| --- | --- |
| `400 invalid_input` | Проверить поля и требования к новому паролю |
| `401 unauthorized` | Проверить access-токен и текущий пароль |
| `403 csrf_rejected` | Проверить Origin и CSRF-заголовок |

Восстановления забытого пароля в MVP нет. Этот endpoint требует знания текущего
пароля и не заменяет восстановление доступа.
