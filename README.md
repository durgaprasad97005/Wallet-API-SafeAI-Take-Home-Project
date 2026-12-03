# Account API

Run the API with MongoDB available at the configured URI:

```sh
cp .env.example .env
go run .
```

The API listens on the port in `APP_PORT` (the example uses `3000`). Amounts are integer paise.

Endpoints: `POST /accounts`, `POST /accounts/:id/deposit`, `POST /transfers`, and `GET /accounts/:id/balance`.

Accounts are stored in MongoDB using `MONGO_URI` and `MONGO_DATABASE`, so data survives application restarts. With more time, I would add idempotency keys for transfers.

If I had more time, I would add idempotency keys and an integration test that runs concurrent transfers against MongoDB.
