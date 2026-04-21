package main

import (
	"database/sql"
)

// EnsureUsersSchema creates or updates the users table and indexes. Safe to call
// multiple times (idempotent). Used at startup and when handlers see a missing
// relation after Postgres was recreated without restarting authservice.
func EnsureUsersSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		user_id        VARCHAR(36) PRIMARY KEY,
		username       VARCHAR(32) NOT NULL,
		username_lower VARCHAR(32) NOT NULL UNIQUE,
		created_at     BIGINT NOT NULL,
		updated_at     BIGINT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_users_username_lower ON users(username_lower);
	`
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	legacyDefaults := `
DO $$
BEGIN
	IF EXISTS (
		SELECT 1 FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'users' AND column_name = 'auth_method'
	) THEN
		ALTER TABLE users ALTER COLUMN auth_method SET DEFAULT 'username';
	END IF;
	IF EXISTS (
		SELECT 1 FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'users' AND column_name = 'is_active'
	) THEN
		ALTER TABLE users ALTER COLUMN is_active SET DEFAULT TRUE;
	END IF;
	IF EXISTS (
		SELECT 1 FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'users' AND column_name = 'password_hash'
	) THEN
		ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;
	END IF;
	IF EXISTS (
		SELECT 1 FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'users' AND column_name = 'email'
	) THEN
		ALTER TABLE users ALTER COLUMN email DROP NOT NULL;
	END IF;
END $$;
`
	if _, err := db.Exec(legacyDefaults); err != nil {
		return err
	}
	return nil
}
