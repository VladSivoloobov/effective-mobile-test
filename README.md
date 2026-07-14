# Effective Mobile Test

REST API для управления подписками на сервисы. Написано на Go с использованием [Gin](https://github.com/gin-gonic/gin) и [go-pg](https://github.com/go-pg/pg).

## Стек

| Компонент | Технология |
|-----------|------------|
| Язык | Go 1.26 |
| Фреймворк | Gin |
| ORM | go-pg (v10) |
| База данных | PostgreSQL 18 |
| Конфигурация | cleanenv (env-переменные) |

## Быстрый старт

### Через Docker Compose (рекомендуется)

```bash
docker compose up --build
```

Сервер запустится на `http://localhost:8080`, PostgreSQL — на порту `5432`.

### Локально

1. Убедись, что PostgreSQL запущен с параметрами из `local.env`:
   - **Пользователь:** `vlad`
   - **База:** `Subscriptions`
   - **Пароль:** `2280`

2. Запусти приложение:

```bash
go mod download
go run ./cmd/effective-mobile-test/
```

## Переменные окружения

| Переменная | Описание | По умолчанию |
|------------|----------|-------------|
| `APP_PORT` | Порт HTTP-сервера | `5432` |
| `POSTGRES_PASSWORD` | Пароль БД | — |
| `POSTGRES_USER` | Пользователь БД | — |
| `POSTGRES_DB` | Имя БД | — |
| `POSTGRES_HOST` | Хост БД | — |
| `POSTGRES_PORT` | Порт БД | — |

Файл `local.env` содержит значения по умолчанию для локальной разработки.

## API

### CRUD подписок

| Метод | Маршрут | Описание |
|-------|---------|----------|
| `GET` | `/subscriptions` | Список всех подписок |
| `GET` | `/subscriptions/:id` | Подписка по ID |
| `POST` | `/subscriptions` | Создать подписку |
| `PUT` | `/subscriptions/:id` | Обновить подписку |
| `DELETE` | `/subscriptions/:id` | Удалить подписку |

### Агрегация

| Метод | Маршрут | Описание |
|-------|---------|----------|
| `GET` | `/subscriptions/sum?year=2025&month=7&user_id=...&service_name=...` | Сумма цен за период |

### Swagger

| Метод | Маршрут | Описание |
|-------|---------|----------|
| `GET` | `/swagger` | Редирект на документацию |
| `GET` | `/swagger/doc.json` | JSON-спецификация |

## Формат данных

### Создание подписки (`POST /subscriptions`)

```json
{
  "service_name": "Netflix",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "price": 15,
  "date_start": "2025-01",
  "date_end": "2025-12"
}
```

- `date_start` / `date_end` — формат `YYYY-MM`
- `user_id` — UUID v4
- `price` — неотрицательное целое число

### Обновление подписки (`PUT /subscriptions/:id`)

Все поля опциональны:

```json
{
  "service_name": "Netflix Premium",
  "price": 20
}
```

### Сумма за период (`GET /subscriptions/sum`)

**Обязательные параметры:** `year`, `month`

**Необязательные:** `user_id`, `service_name` (частичное совпадение, case-insensitive)

Пример:

```
GET /subscriptions/sum?year=2025&month=7&user_id=550e8400-e29b-41d4-a716-446655440000
```

Ответ:

```json
{
  "year": 2025,
  "month": 7,
  "total": 45
}
```

## Структура проекта

```
├── cmd/effective-mobile-test/main.go   # Точка входа
├── internal/
│   ├── config/config.go                # Конфигурация
│   ├── database/
│   │   ├── database.go                 # Подключение к БД, миграции
│   │   └── migrations.sql              # DDL-схема
│   ├── endpoints/
│   │   ├── endpoints.go                # HTTP-маршруты и обработчики
│   │   └── swagger.json                # Swagger-спецификация
│   └── services/subscription/
│       ├── subscription-model.go       # Модель подписки
│       └── subscription-service.go     # Бизнес-логика
├── docker-compose.yml
├── dockerfile
└── local.env
```

## Схема БД

```sql
subscriptions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(100) NOT NULL,
    price       INTEGER NOT NULL CHECK (price >= 0),
    user_id     UUID NOT NULL,
    date_start  DATE NOT NULL,
    date_end    DATE
)
```

Индексы: `user_id`, `name`, `date_start`.

## Логика агрегации

`SumByPeriod` суммирует `price` всех подписок, которые **активны** в заданном месяце:

```
date_start < первого_дня_следующего_месяца AND (date_end IS NULL OR date_end >= первого_дня_месяца)
```

Это означает, что подписка без `date_end` считается активной всегда.
