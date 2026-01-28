-- 000002_create_personal_access_tokens_table.down.sql

DROP INDEX IF EXISTS idx_personal_access_tokens_expires_at;
DROP INDEX IF EXISTS idx_personal_access_tokens_token;
DROP INDEX IF EXISTS idx_personal_access_tokens_user_id;
DROP TABLE IF EXISTS personal_access_tokens;
