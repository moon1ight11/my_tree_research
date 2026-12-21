-- +goose Up
CREATE TABLE
    person_positions (
        person_id UUID PRIMARY KEY REFERENCES people (id) ON DELETE CASCADE,
        x DOUBLE PRECISION NOT NULL,
        y DOUBLE PRECISION NOT NULL,
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

-- +goose StatementBegin
CREATE TRIGGER person_positions_updated_at BEFORE
UPDATE ON person_positions FOR EACH ROW
EXECUTE FUNCTION set_updated_at ();

-- +goose StatementEnd

-- +goose Down
DROP TABLE IF EXISTS person_positions;
