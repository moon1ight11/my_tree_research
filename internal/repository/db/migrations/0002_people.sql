-- +goose Up
CREATE TABLE
    people (
        id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
        user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
        first_name VARCHAR(100) NOT NULL,
        last_name VARCHAR(100) NOT NULL,
        middle_name VARCHAR(100) NULL,
        maiden_name VARCHAR(100) NULL,
        gender VARCHAR(10) NOT NULL DEFAULT 'unknown' CHECK (gender IN ('male', 'female', 'unknown')),
        birth_year INT NULL,
        birth_place TEXT NULL,
        death_year INT NULL,
        death_cause TEXT NULL,
        death_place TEXT NULL,
        burial_place TEXT NULL,
        occupation TEXT NULL,
        spouse_info TEXT NULL,
        is_alive VARCHAR(10) NOT NULL DEFAULT 'unknown' CHECK (is_alive IN ('alive', 'dead', 'unknown')),
        photo_path VARCHAR(255) NULL,
        search_info TEXT NULL,
        father_id UUID NULL REFERENCES people (id) ON DELETE SET NULL,
        mother_id UUID NULL REFERENCES people (id) ON DELETE SET NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        CONSTRAINT people_death_after_birth CHECK (
            death_year IS NULL
            OR birth_year IS NULL
            OR death_year >= birth_year
        ),
        CONSTRAINT people_father_not_mother CHECK (
            father_id IS NULL
            OR mother_id IS NULL
            OR father_id <> mother_id
        ),
        CONSTRAINT people_father_not_self CHECK (
            father_id IS NULL
            OR father_id <> id
        ),
        CONSTRAINT people_mother_not_self CHECK (
            mother_id IS NULL
            OR mother_id <> id
        )
    );

CREATE INDEX idx_people_user_id ON people (user_id);

CREATE INDEX idx_people_father_id ON people (father_id);

CREATE INDEX idx_people_mother_id ON people (mother_id);

CREATE INDEX idx_people_last_name ON people (last_name);

CREATE INDEX idx_people_first_name ON people (first_name);

-- +goose StatementBegin
CREATE TRIGGER people_updated_at BEFORE
UPDATE ON people FOR EACH ROW
EXECUTE FUNCTION set_updated_at ();

-- +goose StatementEnd
-- +goose Down
DROP TABLE IF EXISTS people;