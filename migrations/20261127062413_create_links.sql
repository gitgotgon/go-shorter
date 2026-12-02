-- +goose Up
CREATE TABLE links (
	-- Using BIGINT instead of UUID for now, it's sufficient for a single PostgreSQL database, it's compact, easy for indexing.
	-- `id` is NOT visible to users.
	id BIGINT GENERATED ALWAYS AS IDENTITY,
	short_code VARCHAR(16) NOT NULL UNIQUE,
	original_url TEXT NOT NULL, -- url length is capped at app level, not database level
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	expires_at TIMESTAMPTZ,
	active BOOLEAN NOT NULL DEFAULT TRUE,
	PRIMARY KEY(id)
);

-- +goose Down
DROP TABLE links;
