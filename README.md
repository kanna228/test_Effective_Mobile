# Subscription Aggregation Service

REST service for CRUDL operations over user online subscriptions and calculating total monthly cost for a selected period.

## Run

Create a local env file:

```bash
cp .env.example .env
```

Start the service, PostgreSQL, migrations, and Swagger UI:

```bash
docker compose up --build
```

API: `http://localhost:8080`

Swagger UI: `http://localhost:8081`

If default ports are busy, override them before starting compose:

```bash
API_PORT=18080 SWAGGER_PORT=18081 POSTGRES_PORT=15432 docker compose up --build
```

## Endpoints

- `POST /api/v1/subscriptions`
- `GET /api/v1/subscriptions`
- `GET /api/v1/subscriptions/{id}`
- `PUT /api/v1/subscriptions/{id}`
- `DELETE /api/v1/subscriptions/{id}`
- `GET /api/v1/subscriptions/sum?period_from=07-2025&period_to=12-2025`

Dates use `MM-YYYY` format. The sum endpoint counts every active subscription month inside the inclusive period.

## Example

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

```bash
curl "http://localhost:8080/api/v1/subscriptions/sum?period_from=07-2025&period_to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Yandex%20Plus"
```

## Smoke Test

After `docker compose up --build` starts the stack, run the end-to-end API check:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\smoke.ps1
```

The script checks health, Swagger, create, list, get, sum, update, delete, and 404 after delete. It creates a temporary subscription with unique data and removes it at the end.
