# TEST Wallet API

### Запуск:
- два контейнера PostrgeSQL и Go Runtime v1.27 поднимается через Docker Сompose.

```sh
docker compose --env-file config.env up --build
```

### Архитектура
- MVC http-сервер на Go v1.27
- БД: PostrgeSQL
- Swagger-схема лежит в `view/openapi.json`
- Переменные среды в `config.env`

### БД
- Структура БД описана в `db/migrate.sql`.

### Тесты:
1) Тест логики на одном кошельке `test/logic.test.go`.
2) Тест нагрузки, замер RPS (1000 валидных изменений на один, и 1000 на другой) `max-load-green.test.go`.
3) Тест нагрузки с ошибочными запросами (800 валидных, 200 невалидных) `max-load-red.test.go`.
