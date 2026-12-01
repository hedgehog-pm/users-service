---
title: Пример API-клиента
---

# Пример API-клиента

[Скачать auth-client.mjs](../examples/auth-client.mjs). Это ES module без зависимости
от React/Vue, предназначенный для одного экземпляра приложения в одной вкладке.
Скопируйте его в исходники frontend; это пример интеграции, не официальный SDK.

## Что делает пример

- Хранит access только в памяти замыкания; не читает refresh cookie.
- Добавляет заголовки JSON, CSRF и Bearer в нужные запросы.
- Не парсит 204 как JSON, сохраняет HTTP-статус ошибки при HTML от proxy.
- Ставит все обращения к Users Service в одну очередь. Это небольшой API, поэтому
  последовательное выполнение упрощает refresh, login и logout.
- Повторяет только GET /users/me: после 401 делает один refresh и один повтор.
- Не повторяет изменяющие POST и не запускает refresh после ошибочного login
  или change-password. Не повторяет изменяющие запросы автоматически.
- После logout очищает локальный токен даже при ошибке сервера, но саму ошибку
  возвращает вызывающему коду — отзыв сессии мог не состояться.

Очередь действует только в этом экземпляре клиента. Создайте его **один раз**
в browser entrypoint, а не в каждом компоненте. Пример не содержит SSR-адаптера,
синхронизации вкладок, route guards, state manager, отмены запросов и UI.
Другие запросы бизнес-сервисов не должны автоматически попадать в эту очередь.

## Инициализация приложения

```javascript
import { createAuthClient, APIError } from './auth-client.mjs';

export const auth = createAuthClient();

// setSession — функция вашего state manager.
export async function initializeSession(setSession) {
  setSession({ status: 'checking' });
  try {
    const user = await auth.bootstrap();
    setSession({ status: 'authenticated', user });
  } catch (error) {
    if (error instanceof APIError && [401, 404].includes(error.status)) {
      setSession({ status: 'guest' });
    } else {
      setSession({ status: 'unavailable', message: 'Не удалось проверить сессию' });
    }
  }
}
```

Вызывайте initializeSession один раз, а повтор — явно кнопкой пользователя.
Фреймворк может повторно запускать effect в dev-режиме: храните общую Promise
инициализации на уровне приложения, а не создавайте новый bootstrap в каждом effect.

## Вход, чтение профиля и выход

```javascript
// Вызывается обработчиками формы/кнопок; pending и catch относятся к UI.
const user = await auth.login(email, password);
setSession({ status: 'authenticated', user });

// При истёкшем access будет один refresh и повтор GET.
const currentUser = await auth.getMe();

try {
  await auth.logout();
  showMessage('Вы вышли из аккаунта');
} catch {
  showMessage('Локальный вход сброшен, но выход на сервере не подтверждён. Повторите выход.');
} finally {
  clearPrivateCache();
  setSession({ status: 'guest' });
}
```

Функции setSession, showMessage и clearPrivateCache — точки подключения вашего UI,
их нет в файле клиента. При ошибке login на этапе GET /users/me сессия уже могла
создаться. Для 500/ошибки сети предложите `auth.getMe()`, а не новый login.

## Регистрация и смена пароля

```javascript
await auth.register(email, password); // Только регистрация, без входа.
// UI: «Аккаунт создан»; открыть форму входа.

await auth.changePassword(currentPassword, newPassword);
clearPrivateCache();
setSession({ status: 'guest' });
// UI: «Пароль изменён. Войдите заново».
```

При 401 changePassword пример не стирает токен и не повторяет POST:
причина может быть в текущем пароле. При необходимости вызовите getMe отдельно,
обработайте результат и предложите повторно отправить форму.

## Ошибки и очередь

APIError содержит status, code, message и retryAfterSeconds (число или null).
Сообщения для пользователя сопоставляйте по status/code. Сетевые сбои fetch
остаются отдельными исключениями, а не превращаются в 401.
[Поведение fetch при HTTP-ошибках описано в MDN](https://developer.mozilla.org/en-US/docs/Web/API/Fetch_API/Using_Fetch).

Если два getMe стартуют одновременно с истёкшим токеном, первый обновит его,
а второй начнёт работу с новым access. Если refresh закончится 401, второй
не станет снова ротировать cookie: локальный токен уже очищен.
Logout ждёт начатое обновление, затем отзывает актуальную cookie; завершившийся
позднее refresh не вернёт токен в память после logout в рамках этой очереди.

Это не защита от другой вкладки или другого экземпляра клиента. Для них нужна
[отдельная координация](../guides/browser.md).
