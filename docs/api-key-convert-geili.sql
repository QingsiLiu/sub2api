-- PostgreSQL post-cutover operation, intentionally outside automatic migrations.
-- Run after all readers understand ~k1: and older binaries cannot be started.
BEGIN;
SET LOCAL lock_timeout = '2s';
SET LOCAL statement_timeout = '90s';
DO $$
BEGIN
  IF current_setting('geili.key_conversion', true) IS DISTINCT FROM 'approved' THEN
    RAISE EXCEPTION 'Explicit post-cutover conversion approval required';
  END IF;
  IF EXISTS (SELECT 1 FROM api_keys WHERE key LIKE '~%' AND
             key !~ '^~[kr]1:[0-9a-f]{64}:.{4}$') THEN
    RAISE EXCEPTION 'Unknown API key encoding';
  END IF;
END;
$$;
UPDATE api_keys
   SET key = '~k1:' || encode(sha256(convert_to(key,'UTF8')), 'hex') || ':' ||
             CASE WHEN length(key) < 12 THEN '****' ELSE right(key,4) END
 WHERE key NOT LIKE '~%' AND left(key,11) <> '__deleted__';

-- Old successful create replays must not disclose credentials.
UPDATE idempotency_records
   SET response_body = jsonb_set(nullif(response_body,'')::jsonb, '{key}', '"***"', false)::text
 WHERE scope = 'user.api_keys.create' AND nullif(response_body,'') IS NOT NULL
   AND nullif(response_body,'')::jsonb ? 'key' AND nullif(response_body,'')::jsonb->>'key' <> '***';
COMMIT;
