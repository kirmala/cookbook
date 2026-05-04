-- +goose Up
ALTER TABLE dishes ADD COLUMN manual_kbju BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE dishes DROP COLUMN manual_kbju;