---
title: API и Swagger
hide:
  - toc
---

# API и Swagger

Контракт копируется при сборке из `api/server/auth/openapi.yaml`, без отдельной
ручной копии. Swagger ниже предназначен для просмотра; отправка запросов из него
отключена, как в service-tracker.

Все POST дополнительно требуют `X-CSRF-Protection: 1`; переданный Origin должен
совпадать с PUBLIC_ORIGIN. Эти проверки выполняются middleware и не описаны
параметрами текущего OpenAPI. Требования к паролю и ограничения частоты описаны
в [быстром старте](../quick-start.md) и [ограничениях](../limitations.md).

[Скачать OpenAPI](server/auth/openapi.yaml)

<swagger-ui src="server/auth/openapi.yaml"/>
