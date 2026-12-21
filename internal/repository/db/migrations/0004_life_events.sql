-- +goose Up
CREATE TABLE
    life_events (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        person_id UUID NOT NULL REFERENCES people (id) ON DELETE CASCADE,
        year INT NOT NULL,
        description TEXT NOT NULL,
        order_number INT NOT NULL DEFAULT 0,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        CONSTRAINT life_events_order_non_negative CHECK (order_number >= 0)
    );

CREATE INDEX idx_life_events_person_id ON life_events (person_id);

CREATE INDEX idx_life_events_order ON life_events (person_id, order_number);

-- +goose StatementBegin
CREATE TRIGGER life_events_updated_at BEFORE
UPDATE ON life_events FOR EACH ROW
EXECUTE FUNCTION set_updated_at ();

-- +goose StatementEnd
-- +goose Down
DROP TABLE IF EXISTS life_events;