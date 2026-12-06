ALTER TABLE api_key_table
    DROP COLUMN IF EXISTS image_expires_in_seconds,
    DROP COLUMN IF EXISTS expires_at,
    DROP COLUMN IF EXISTS scope;
