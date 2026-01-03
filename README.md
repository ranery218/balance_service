# balance-service

Сервис для работы с балансами пользователей и заказами: списание при создании заказа, отмена с возвратом средств, завершение заказа с записью в отчёт, получение баланса.

## Стек
- Go 1.21+
- PostgreSQL
- Chi (HTTP-роутер)
- goose (миграции)
- pgx/stdlib (`database/sql`)

## Запуск
1. Поднять БД (docker):
   ```bash
   docker compose up -d
   ```
   Убедись, что креды в `config/config.yaml` совпадают с docker-compose (по умолчанию db/db/db на localhost:5432).
2. Прогнать миграции:
   ```bash
   goose -dir migration/balance postgres "postgres://db:db@localhost:5432/db?sslmode=disable" up
   ```
3. Собрать/запустить:
   ```bash
   go run ./cmd
   ```
   или
   ```bash
   go build -o bin/balance-service ./cmd
   ./bin/balance-service
   ```

## Эндпоинты (HTTP, JSON)

### Заказы
- `POST /orders`
  - Тело: `{ "user_id": "...", "service_id": "...", "order_id": "...", "cost": number }`
  - Действие: списать `cost` с баланса, создать запись заказа.
  - Ответ: `{ "user_id": "...", "balance": number }`
- `POST /orders/cancel`
  - Тело: `{ "user_id": "...", "service_id": "...", "order_id": "..." }`
  - Действие: найти заказ, вернуть стоимость на баланс, удалить запись заказа.
  - Ответ: `{ "user_id": "...", "balance": number }`
- `POST /orders/finish`
  - Тело: `{ "user_id": "...", "service_id": "...", "order_id": "..." }`
  - Действие: найти заказ, перенести в отчёт, удалить запись заказа.
  - Ответ: `{ "user_id": "...", "service_id": "...", "order_id": "...", "cost": number }`

### Баланс
- `GET /user-balance/{user_id}`
  - Ответ: `{ "user_id": "...", "balance": number }`
- `POST /user-balance`
  - Тело: `{ "user_id": "...", "value": number }` (положительное — пополнение, отрицательное — списание)
  - Ответ: `{ "user_id": "...", "balance": number }`

## Примечания
- Конфиг: `config/config.yaml`.
- Миграции: каталог `migration/balance` (goose).
- Graceful shutdown по Ctrl+C/SIGTERM поддерживается.
