# Banking Microservice (MEPHI)

REST API банковского сервиса на Go. PostgreSQL, JWT, PGP-шифрование карт, интеграция с ЦБ РФ через SOAP, SMTP-уведомления, планировщик списания кредитных платежей.

## Запуск

```bash
docker-compose up --build
```

Сервис поднимется на `http://localhost:8080`. База данных инициализируется автоматически.

## Переменные окружения

Настраиваются в `.env`. Основные:

| Переменная | Описание |
|---|---|
| `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_PASSWORD` / `DB_NAME` | Подключение к PostgreSQL |
| `JWT_SECRET` | Секрет для подписи JWT-токенов |
| `PGP_PASSPHRASE` | Пароль для PGP-шифрования номеров карт |
| `HMAC_SECRET` | Ключ для HMAC-подписи данных карт |
| `SMTP_HOST` / `SMTP_PORT` / `SMTP_USER` / `SMTP_PASS` | SMTP-сервер для email-уведомлений |
| `SCHEDULER_INTERVAL_HOURS` | Как часто (в часах) планировщик проверяет просроченные платежи |

## Эндпоинты

**Публичные:**
- `POST /register` — регистрация
- `POST /login` — вход, возвращает JWT-токен

**Защищённые** (заголовок `Authorization: Bearer <token>`):
- `POST /accounts` / `GET /accounts` / `GET /accounts/{id}` — управление счетами
- `POST /accounts/{id}/deposit` / `POST /accounts/{id}/withdraw` — пополнение и снятие
- `GET /accounts/{id}/transactions` — история операций
- `GET /accounts/{id}/predict?days=N` — прогноз баланса
- `POST /transfer` — перевод между счетами
- `POST /cards` / `GET /cards` / `GET /cards/{id}` — карты (Луна, PGP)
- `POST /credits` / `GET /credits` / `GET /credits/{id}/schedule` — кредиты
- `GET /analytics` — аналитика по счетам и кредитной нагрузке

## Примеры запросов

Все примеры ниже — реальные запросы и ответы, полученные при локальном запуске сервиса.

---

### POST /register

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"username":"ivan","email":"ivan@example.com","password":"secret123"}'
```

```json
{
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
        "id": "fe03258f-023a-46b3-8b68-7498bb8dd214",
        "username": "ivan",
        "email": "ivan@example.com",
        "created_at": "2026-05-10T11:18:18.49059Z"
    }
}
```

---

### POST /login

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"ivan@example.com","password":"secret123"}'
```

```json
{
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
        "id": "fe03258f-023a-46b3-8b68-7498bb8dd214",
        "username": "ivan",
        "email": "ivan@example.com",
        "created_at": "2026-05-10T11:18:18.49059Z"
    }
}
```

Токен нужно передавать во все последующие запросы в заголовке:
```
Authorization: Bearer <token>
```

---

### POST /accounts — создать счёт

```bash
curl -X POST http://localhost:8080/accounts \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"currency":"RUB"}'
```

```json
{
    "id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
    "user_id": "fe03258f-023a-46b3-8b68-7498bb8dd214",
    "balance": 0,
    "currency": "RUB",
    "created_at": "2026-05-10T11:18:37.325102Z"
}
```

---

### GET /accounts — список счетов

```bash
curl http://localhost:8080/accounts \
  -H "Authorization: Bearer <token>"
```

```json
[
    {
        "id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
        "user_id": "fe03258f-023a-46b3-8b68-7498bb8dd214",
        "balance": 0,
        "currency": "RUB",
        "created_at": "2026-05-10T11:18:37.325102Z"
    },
    {
        "id": "f9cf6eaa-46d4-405a-bbba-85706436c1c0",
        "user_id": "fe03258f-023a-46b3-8b68-7498bb8dd214",
        "balance": 0,
        "currency": "RUB",
        "created_at": "2026-05-10T11:18:37.41068Z"
    }
]
```

---

### GET /accounts/{id} — конкретный счёт

```bash
curl http://localhost:8080/accounts/fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f \
  -H "Authorization: Bearer <token>"
```

```json
{
    "id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
    "user_id": "fe03258f-023a-46b3-8b68-7498bb8dd214",
    "balance": 0,
    "currency": "RUB",
    "created_at": "2026-05-10T11:18:37.325102Z"
}
```

---

### POST /accounts/{id}/deposit — пополнение

```bash
curl -X POST http://localhost:8080/accounts/fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f/deposit \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"amount":50000}'
```

```json
{
    "id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
    "user_id": "fe03258f-023a-46b3-8b68-7498bb8dd214",
    "balance": 50000,
    "currency": "RUB",
    "created_at": "2026-05-10T11:18:37.325102Z"
}
```

---

### POST /accounts/{id}/withdraw — снятие

```bash
curl -X POST http://localhost:8080/accounts/fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f/withdraw \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"amount":5000}'
```

```json
{
    "id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
    "user_id": "fe03258f-023a-46b3-8b68-7498bb8dd214",
    "balance": 45000,
    "currency": "RUB",
    "created_at": "2026-05-10T11:18:37.325102Z"
}
```

При недостатке средств возвращается `422 Unprocessable Entity`:
```json
{"error": "Insufficient funds"}
```

---

### POST /transfer — перевод между счетами

```bash
curl -X POST http://localhost:8080/transfer \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "from_account_id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
    "to_account_id":   "f9cf6eaa-46d4-405a-bbba-85706436c1c0",
    "amount": 3000
  }'
```

```json
{"message": "Transfer completed"}
```

---

### GET /accounts/{id}/transactions — история операций

```bash
curl http://localhost:8080/accounts/fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f/transactions \
  -H "Authorization: Bearer <token>"
```

```json
[
    {
        "id": "525d321b-a3cc-45bd-8d31-a9e2aa17e6d0",
        "from_account_id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
        "to_account_id": "f9cf6eaa-46d4-405a-bbba-85706436c1c0",
        "amount": 3000,
        "type": "transfer",
        "description": "Перевод между счетами",
        "created_at": "2026-05-10T11:19:00.84494Z"
    },
    {
        "id": "83b0abbb-c69b-4658-a318-5405601fa0d2",
        "from_account_id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
        "amount": 5000,
        "type": "withdrawal",
        "description": "Списание средств",
        "created_at": "2026-05-10T11:19:00.803543Z"
    },
    {
        "id": "852cf219-7658-469c-b22d-af028323c261",
        "to_account_id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
        "amount": 50000,
        "type": "deposit",
        "description": "Пополнение баланса",
        "created_at": "2026-05-10T11:18:53.466706Z"
    }
]
```

---

### POST /cards — выпустить карту

```bash
curl -X POST http://localhost:8080/cards \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"account_id":"fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f"}'
```

```json
{
    "id": "657a904d-e70b-41c1-a7ac-a54cf8f1205e",
    "account_id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
    "card_number": "4000008262630869",
    "expiry": "05/29",
    "created_at": "2026-05-10T11:19:14.499389Z"
}
```

Номер карты генерируется по алгоритму Луна, в базе хранится зашифрованным (PGP) с HMAC-подписью.

---

### GET /cards — список карт

```bash
curl http://localhost:8080/cards \
  -H "Authorization: Bearer <token>"
```

```json
[
    {
        "id": "657a904d-e70b-41c1-a7ac-a54cf8f1205e",
        "account_id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
        "card_number": "4000008262630869",
        "expiry": "05/29",
        "created_at": "2026-05-10T11:19:14.499389Z"
    }
]
```

---

### GET /cards/{id} — конкретная карта

```bash
curl http://localhost:8080/cards/657a904d-e70b-41c1-a7ac-a54cf8f1205e \
  -H "Authorization: Bearer <token>"
```

```json
{
    "id": "657a904d-e70b-41c1-a7ac-a54cf8f1205e",
    "account_id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
    "card_number": "4000008262630869",
    "expiry": "05/29",
    "created_at": "2026-05-10T11:19:14.499389Z"
}
```

---

### POST /credits — оформить кредит

Ставка берётся из API ЦБ РФ (SOAP) и прибавляется маржа банка (+5%). В данном примере ЦБ вернул 14.5%, итоговая ставка 19.5%.

```bash
curl -X POST http://localhost:8080/credits \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "account_id":  "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
    "amount":      100000,
    "term_months": 12
  }'
```

```json
{
    "id": "b45a1786-1a03-4460-95c6-fefe21cd5775",
    "user_id": "fe03258f-023a-46b3-8b68-7498bb8dd214",
    "account_id": "fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f",
    "amount": 100000,
    "interest_rate": 19.5,
    "term_months": 12,
    "monthly_payment": 9239.54,
    "remaining_debt": 100000,
    "status": "active",
    "created_at": "2026-05-10T11:19:39.110609Z"
}
```

---

### GET /credits — список кредитов

```bash
curl http://localhost:8080/credits \
  -H "Authorization: Bearer <token>"
```

```json
[
    {
        "id": "b45a1786-1a03-4460-95c6-fefe21cd5775",
        "amount": 100000,
        "interest_rate": 19.5,
        "term_months": 12,
        "monthly_payment": 9239.54,
        "remaining_debt": 100000,
        "status": "active",
        "created_at": "2026-05-10T11:19:39.110609Z"
    }
]
```

---

### GET /credits/{id}/schedule — график платежей

```bash
curl http://localhost:8080/credits/b45a1786-1a03-4460-95c6-fefe21cd5775/schedule \
  -H "Authorization: Bearer <token>"
```

```json
[
    {"payment_date": "2026-06-10T00:00:00Z", "amount": 9239.54, "status": "pending"},
    {"payment_date": "2026-07-10T00:00:00Z", "amount": 9239.54, "status": "pending"},
    {"payment_date": "2026-08-10T00:00:00Z", "amount": 9239.54, "status": "pending"},
    {"payment_date": "2026-09-10T00:00:00Z", "amount": 9239.54, "status": "pending"},
    {"payment_date": "2026-10-10T00:00:00Z", "amount": 9239.54, "status": "pending"},
    {"payment_date": "2026-11-10T00:00:00Z", "amount": 9239.54, "status": "pending"},
    {"payment_date": "2026-12-10T00:00:00Z", "amount": 9239.54, "status": "pending"},
    {"payment_date": "2027-01-10T00:00:00Z", "amount": 9239.54, "status": "pending"},
    {"payment_date": "2027-02-10T00:00:00Z", "amount": 9239.54, "status": "pending"},
    {"payment_date": "2027-03-10T00:00:00Z", "amount": 9239.54, "status": "pending"},
    {"payment_date": "2027-04-10T00:00:00Z", "amount": 9239.54, "status": "pending"},
    {"payment_date": "2027-05-10T00:00:00Z", "amount": 9239.51, "status": "pending"}
]
```

Последний платёж чуть меньше — корректировка на копейки из-за округления.

---

### GET /analytics — аналитика

```bash
curl http://localhost:8080/analytics \
  -H "Authorization: Bearer <token>"
```

```json
{
    "credit_load": {
        "total_debt": 100000,
        "monthly_obligations": 9239.54,
        "active_credits": 1
    },
    "monthly_stats": [
        {"period": "2026-05", "income": 160000, "expenses": 5000, "net": 155000},
        {"period": "2026-04", "income": 0, "expenses": 0, "net": 0},
        {"period": "2026-03", "income": 0, "expenses": 0, "net": 0}
    ]
}
```

---

### GET /accounts/{id}/predict?days=N — прогноз баланса

```bash
curl "http://localhost:8080/accounts/fa3e9ceb-22e9-48c0-9b36-18cad73a7c7f/predict?days=60" \
  -H "Authorization: Bearer <token>"
```

```json
{
    "days": 60,
    "current_balance": 142000,
    "forecast_balance": 132760.46,
    "scheduled_events": [
        {
            "date": "2026-06-10",
            "amount": -9239.54,
            "type": "credit_payment",
            "description": "Платеж по кредиту #b45a1786"
        }
    ]
}
```

---

### Ошибки

| Ситуация | Код | Ответ |
|---|---|---|
| Запрос без токена | `401` | `{"error": "Authorization header required"}` |
| Email уже зарегистрирован | `409` | `{"error": "email already registered"}` |
| Недостаточно средств | `422` | `{"error": "Insufficient funds"}` |
| Чужой счёт/карта/кредит | `403` | `{"error": "access denied"}` |

---

## Почему не использована библиотека go-mail/v2

В методических материалах курса для SMTP рекомендовалась библиотека `github.com/go-mail/mail/v2`. Я попробовал её подключить, но при `go mod download` упала ошибка:

```
gopkg.in/alexcesaro/quotedprintable.v3@v3.0.0-20150716080143-d3f45b150f27:
invalid version: unknown revision d3f45b150f27
```

Это транзитивная зависимость go-mail — библиотека для quoted-printable кодирования. Она ссылается на конкретный коммит в репозитории, которого больше не существует (либо репозиторий переехал, либо история была переписана). Проблема не в коде — это сломанный граф зависимостей самой go-mail/v2, который нельзя починить со стороны пользователя.

Вместо этого SMTP реализован через стандартную библиотеку Go `net/smtp`. Она входит в стандартную поставку Go, не требует сторонних зависимостей и делает всё то же самое. Сначала пробуется TLS-соединение, при неудаче — plain TCP с STARTTLS. Никакой функциональности при этом не потеряно.
