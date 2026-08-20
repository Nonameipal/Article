CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    login VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT users_login_not_empty CHECK (length(btrim(login)) > 0),
    CONSTRAINT users_role_check CHECK (role IN ('user', 'admin'))
);
