-- +goose Up
CREATE TABLE links (
	-- Using BIGINT instead of UUID for now, it's sufficient for a single PostgreSQL database, it's compact, easy for indexing.
	-- `id` is NOT visible to users.
	id BIGINT GENERATED ALWAYS AS IDENTITY,
	short_code VARCHAR(16) NOT NULL UNIQUE,
	original_url TEXT NOT NULL,

	-- created_at and updated_at aren't storage metadata like id, they should be supplied by the application code.
	created_at TIMESTAMPTZ NOT NULL,
	updated_at TIMESTAMPTZ NOT NULL,
	expires_at TIMESTAMPTZ,
	active BOOLEAN NOT NULL DEFAULT TRUE,
	
	PRIMARY KEY(id),
	CONSTRAINT links_short_code_not_blank
		CHECK (TRIM(short_code) <> ''),
	CONSTRAINT links_expires_after_created
		CHECK (expires_at IS NULL OR expires_at > created_at)
);

-- +goose Down
DROP TABLE links;
