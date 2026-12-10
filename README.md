# Sakoe Backend

Go HTTP backend for user registration and login using PostgreSQL.

## Environment

Copy `.env.example` to `.env` and set the database URL and JWT secret:

```env
DATABASE_URL=postgresql://postgres:password@localhost:5432/sakoe
JWT_SECRET=replace-with-a-long-random-secret
PORT=8080
```

Start the server:

```powershell
go mod tidy
go run .
```

The server creates the required `pgcrypto` extension and database tables on startup.

## API

### Health

`GET /api/health`

### Register

`POST /api/auth/register`

```json
{
  "username": "aldi",
  "email": "aldi@example.com",
  "password": "password123",
  "role": "USER",
  "is_merchant": false
}
```

### Login

`POST /api/auth/login`

```json
{
  "email": "aldi@example.com",
  "password": "password123"
}
```

Both authentication endpoints return a JWT and the public user profile.

## Admin API

All admin endpoints require:

```http
Authorization: Bearer <jwt-token>
```

The JWT user must have `role: ADMIN`.

- `GET /api/admin/stats` - total, merchant, admin, and user-account counts
- `GET /api/admin/users` - list all users
- `GET /api/admin/users/{id}` - get one user
- `PATCH /api/admin/users/{id}` - update `role` and/or `is_merchant`
- `POST /api/admin/users/{id}/topup` - add balance and record an audit adjustment
- `DELETE /api/admin/users/{id}` - delete a user

Top-up request:

```json
{
  "amount": 50000,
  "payment_method": "BANK_TRANSFER",
  "proof_url": "https://example.com/payment-proof.jpg"
}
```

The amount must be greater than zero. The balance update and `update_saldo` audit record are committed atomically.

Public registration accepts only `USER` or `MERCHANT`; `ADMIN` role assignment is restricted to authenticated admin operations.

## Payments API

Payment endpoints require a valid JWT:

```http
Authorization: Bearer <token>
```

Payments may be made to any existing user, including merchants. Identify the receiver using exactly one of `receiver_id`, `receiver_username`, or `email`.

### Create a direct payment

`POST /api/payments`

```json
{
  "receiver_username": "merchant-shop",
  "amount": 2500,
  "note": "Lunch"
}
```

Alternatively, use `"receiver_id": "<user-uuid>"` or `"email": "merchant@example.com"` in place of `receiver_username`.

Successful payments return `201 Created`:

```json
{
  "payment": {
    "id": "uuid",
    "sender_id": "uuid",
    "receiver_id": "uuid",
    "amount": 2500,
    "type": "DIRECT_PAYMENT",
    "note": "Lunch",
    "status": "SUCCESS",
    "created_at": "2026-01-01T12:00:00Z"
  },
  "sender_balance": 7500
}
```

The sender's balance is deducted, the receiver's balance is credited, and the transaction is recorded atomically. Amounts must be positive, sender and receiver must differ, and the sender must have sufficient balance. Error responses use `{"error":"..."}`:

- `400 Bad Request` - invalid JSON, missing/multiple receiver selectors, non-positive amount, or self-payment
- `401 Unauthorized` - missing/invalid/expired JWT, or the authenticated account no longer exists
- `404 Not Found` - receiver does not exist
- `409 Conflict` - insufficient funds or receiver balance overflow
- `500 Internal Server Error` - database/transaction failure

### Payment history

`GET /api/payments/history`

Returns all direct payments sent and received by the authenticated user, newest first. Each payment includes a `direction` of `SENT` or `RECEIVED`.

```json
{
  "payments": [
    {
      "id": "uuid",
      "sender_id": "uuid",
      "receiver_id": "uuid",
      "amount": 2500,
      "type": "DIRECT_PAYMENT",
      "note": "Lunch",
      "status": "SUCCESS",
      "created_at": "2026-01-01T12:00:00Z",
      "direction": "SENT"
    }
  ]
}
```
