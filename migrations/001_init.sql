CREATE TABLE IF NOT EXISTS "files"(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    original_name TEXT NOT NULL,
    stored_name TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    size_bytes BIGINT NOT NULL,

    status TEXT NOT NULL DEFAULT 'PENDING',
    error_message TEXT,

    total_rows INT DEFAULT 0,
    valid_rows INT DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()

)