CREATE TABLE IF NOT EXISTS diary_snapshots (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    revision BIGINT NOT NULL CHECK (revision > 0),
    entries JSONB NOT NULL CHECK (jsonb_typeof(entries) = 'array')
);
