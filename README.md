# Subscription Service

REST сервис для агрегации данных об онлайн подписках пользователей.

## Стек

- Go 1.21
- PostgreSQL 16
- Gin
- sqlx + lib/pq
- golang-migrate
- logrus
- Docker Compose

## Запуск

```bash
cp .env.example .env
docker compose up --build
```

Сервис будет доступен по адресу `http://localhost:8080`.

Swagger-документация находится в файле `docs/swagger.yaml`.  
Для удобного просмотра можно открыть его на [editor.swagger.io](https://editor.swagger.io).

## Примеры запросов

**Создать подписку:**
```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

**Получить сумму за период:**
```bash
curl "http://localhost:8080/api/v1/subscriptions/total?from=01-2025&to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"
```

## API

| Метод  | Путь                              | Описание                          |
|--------|-----------------------------------|-----------------------------------|
| POST   | /api/v1/subscriptions             | Создать подписку                  |
| GET    | /api/v1/subscriptions             | Список подписок                   |
| GET    | /api/v1/subscriptions/:id         | Получить подписку по ID           |
| PUT    | /api/v1/subscriptions/:id         | Обновить подписку                 |
| DELETE | /api/v1/subscriptions/:id         | Удалить подписку                  |
| GET    | /api/v1/subscriptions/total       | Сумма подписок за период          |

### Параметры ручки /total

| Параметр     | Обязательный | Описание                        |
|--------------|--------------|---------------------------------|
| from         | да           | Начало периода (MM-YYYY)        |
| to           | да           | Конец периода (MM-YYYY)         |
| user_id      | нет          | Фильтр по пользователю          |
| service_name | нет          | Фильтр по названию сервиса      |

Сумма считается как `цена × количество_месяцев_активности` для каждой подходящей подписки.

## Локальный запуск без Docker

```bash
# Запустить только PostgreSQL
docker compose up postgres -d

# В .env указать DB_HOST=localhost
go run ./cmd/main.go
```
