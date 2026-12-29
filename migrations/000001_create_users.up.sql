-- Tên cột và index khớp với model User; IF NOT EXISTS để chạy được trên DB đã tạo bằng AutoMigrate.
CREATE TABLE IF NOT EXISTS users (
    id         bigserial PRIMARY KEY,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    username   text NOT NULL,
    email      text NOT NULL,
    password   text NOT NULL,
    bio        text,
    image      text
);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users (deleted_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username ON users (username);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users (email);
