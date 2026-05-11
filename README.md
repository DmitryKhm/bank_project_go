# Bank API на Go

REST API банковского сервиса по ТЗ: регистрация, JWT, счета, пополнение, переводы, карты с pgcrypto PGP + HMAC, кредиты, график платежей, аналитика, прогноз баланса, SMTP и интеграция с ЦБ РФ.

## Стек

- Go 1.23+
- gorilla/mux
- PostgreSQL 17 + pgcrypto
- lib/pq
- JWT golang-jwt/jwt/v5
- bcrypt
- HMAC-SHA256
- logrus
- gomail.v2
- beevik/etree

## Быстрый запуск

```bash
cp .env.example .env
docker compose up -d
go mod tidy
go run ./cmd
```

Проверка:

```bash
curl http://localhost:8080/health
```

## Основные endpoint'ы

### Регистрация

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"username":"ivan","email":"ivan@test.com","password":"123456"}'
```

### Логин

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"ivan@test.com","password":"123456"}'
```

Скопируйте token и используйте:

```bash
export TOKEN="PASTE_TOKEN_HERE"
```

### Создать счет

```bash
curl -X POST http://localhost:8080/accounts \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"currency":"RUB"}'
```

### Пополнить счет

```bash
curl -X POST http://localhost:8080/accounts/deposit \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"account_id":"ACCOUNT_ID","amount":10000}'
```

### Перевод

```bash
curl -X POST http://localhost:8080/transfer \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"from_account_id":"FROM_ID","to_account_id":"TO_ID","amount":1000}'
```

### Выпустить карту

```bash
curl -X POST http://localhost:8080/cards \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"account_id":"ACCOUNT_ID"}'
```

### Оформить кредит

```bash
curl -X POST http://localhost:8080/credits \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"account_id":"ACCOUNT_ID","principal":100000,"months":12}'
```

### Аналитика

```bash
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/analytics
```

### Прогноз баланса

```bash
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8080/accounts/ACCOUNT_ID/predict?days=30"
```