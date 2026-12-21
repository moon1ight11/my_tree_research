-- +goose Up
ALTER TABLE users
ADD COLUMN root_person_id UUID NULL REFERENCES people (id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE users
DROP COLUMN IF EXISTS root_person_id;