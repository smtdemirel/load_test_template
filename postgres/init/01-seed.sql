-- init.sql
-- PostgreSQL demo kullanıcı tablosu + 1000 kullanıcı

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

INSERT INTO users (username, password)
SELECT
    'user' || LPAD(gs::text, 4, '0'),
    'pass' || LPAD(gs::text, 4, '0')
FROM generate_series(1, 1000) AS gs
ON CONFLICT (username) DO NOTHING;