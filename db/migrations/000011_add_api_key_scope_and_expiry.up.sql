-- scope limits what a key can do: 'full' allows every API intention,
-- 'upload' only createImages and createAlbum.
-- expires_at, when set, is when the key stops working.
-- image_expires_in_seconds, when set, is how long images uploaded with the
-- key live when the request does not say.
ALTER TABLE api_key_table
    ADD COLUMN scope VARCHAR(16) NOT NULL DEFAULT 'full' CHECK (scope IN ('full', 'upload')),
    ADD COLUMN expires_at TIMESTAMP WITH TIME ZONE NULL DEFAULT NULL,
    ADD COLUMN image_expires_in_seconds INTEGER NULL DEFAULT NULL CHECK (image_expires_in_seconds > 0);
