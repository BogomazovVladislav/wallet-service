# Wallet Service

REST API сервис для управления балансами кошельков с поддержкой высокой нагрузки (1000+ RPS).

## Технологический стек

- **Golang** 1.25.4
- **PostgreSQL** 16
- **Docker** & **Docker Compose**
- **pgx/v5** - драйвер PostgreSQL

## Архитектура

Проект использует Clean Architecture с разделением на слои:

```
wallet-service/
├── cmd/                    # Точка входа приложения
├── internal/
│   ├── domain/            # Доменные сущности
│   ├── application/       # Бизнес-логика (сервисы)
│   └── infrastructure/    # Внешние зависимости (DB, HTTP, конфиг)
├── migrations/            # SQL миграции
└── config.env             # Переменные окружения
```

## Функциональность

### API Endpoints

#### 1. Обновление баланса кошелька
```http
POST /api/v1/wallet
Content-Type: application/json

{
  "walletId": "550e8400-e29b-41d4-a716-446655440000",
  "operationType": "DEPOSIT",  // или "WITHDRAW"
  "amount": 1000
}
```

**Ответы:**
- `200 OK` - операция успешна
- `400 Bad Request` - недостаточно средств или неверные данные
- `404 Not Found` - кошелек не найден
- `503 Service Unavailable` - временная ошибка (retry limit exceeded)

#### 2. Получение баланса кошелька
```http
GET /api/v1/wallets/{WALLET_UUID}
```

**Ответ:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "balance": 1000
}
```

## Установка и запуск

### Требования

- Docker и Docker Compose
- Go 1.25+ (для локальной разработки)

### Запуск через Docker Compose

1. Создайте файл `config.env`:
```env
POSTGRES_USER=wallet
POSTGRES_PASSWORD=wallet
POSTGRES_DB=wallet
POSTGRES_HOST=db
POSTGRES_PORT=5432
APP_PORT=8080
APP_HOST=localhost
```

2. Запустите все сервисы:
```bash
docker-compose up -d
```

Это запустит:
- PostgreSQL базу данных
- Миграции (автоматически)
- Wallet Service приложение

3. Сервис будет доступен по адресу: `http://localhost:8080`

### Локальная разработка

1. Установите зависимости:
```bash
go mod download
```

2. Запустите PostgreSQL (через Docker):
```bash
docker-compose up -d db
```

3. Примените миграции:
```bash
docker run --rm -v ${PWD}/migrations:/migrations migrate/migrate \
  -path /migrations \
  -database "postgres://wallet:wallet@localhost:5432/wallet?sslmode=disable" \
  up
```

4. Запустите приложение:
```bash
go run cmd/main.go
```

## Тестирование

### Быстрый запуск (через Docker)
```bash
docker-compose up test
```

### Локальный запуск
```bash
# Запустите БД и миграции
docker-compose up -d db migrate

# Запустите тесты
go test ./... -v
```
