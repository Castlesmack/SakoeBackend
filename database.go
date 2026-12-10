package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ensureSchema(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE EXTENSION IF NOT EXISTS pgcrypto;

		CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			username VARCHAR(255) NOT NULL UNIQUE,
			email VARCHAR(255) NOT NULL UNIQUE,
			password_hash VARCHAR(255) NOT NULL,
			role VARCHAR(25) NOT NULL DEFAULT 'USER',
			is_merchant BOOLEAN NOT NULL DEFAULT FALSE,
			balance BIGINT NOT NULL DEFAULT 0,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			last_access_at TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);

		CREATE TABLE IF NOT EXISTS update_saldo (
			adjustment_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			admin_id UUID REFERENCES users(id) ON DELETE SET NULL,
			payment_method VARCHAR,
			proof_url VARCHAR,
			amount BIGINT NOT NULL CHECK (amount > 0),
			balance_before BIGINT NOT NULL,
			balance_after BIGINT NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_update_saldo_user ON update_saldo (user_id);
		CREATE INDEX IF NOT EXISTS idx_update_saldo_created ON update_saldo (created_at DESC);

		CREATE TABLE IF NOT EXISTS transactions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			sender_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
			receiver_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
			amount BIGINT NOT NULL CHECK (amount > 0),
			type VARCHAR(50) NOT NULL CHECK (type = 'DIRECT_PAYMENT'),
			note TEXT,
			status VARCHAR(20) NOT NULL CHECK (status = 'SUCCESS'),
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			CHECK (sender_id <> receiver_id)
		);

		CREATE INDEX IF NOT EXISTS idx_transactions_sender_created
			ON transactions (sender_id, created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_transactions_receiver_created
			ON transactions (receiver_id, created_at DESC);
	`)
	return err
}
