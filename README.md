# Account API

Run the API with:

```sh
cp .env.example .env
go run .
```

The API listens on the port in `APP_PORT` (the example uses `3000`). Amounts are integer paise.

Endpoints: `POST /accounts`, `POST /accounts/:id/deposit`, `POST /transfers`, and `GET /accounts/:id/balance`.

Accounts are stored in MongoDB using `MONGO_URI` and `MONGO_DATABASE`. With more time, I would add idempotency keys for transfers.
