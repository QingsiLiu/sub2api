-- Reject empty, duplicate, missing and stale selections. Only numeric IDs
-- from a separately approved, owner-reviewed incident manifest are allowed.
BEGIN;
SET LOCAL lock_timeout = '2s';
SET LOCAL statement_timeout = '30s';
DO $$
DECLARE
  approved_ids bigint[];
  changed bigint;
BEGIN
  IF current_setting('geili.key_retirement', true) IS DISTINCT FROM 'approved' THEN
    RAISE EXCEPTION 'Explicit credential retirement approval required';
  END IF;
  approved_ids := string_to_array(current_setting('geili.retire_ids', true), ',')::bigint[];
  IF coalesce(cardinality(approved_ids),0) = 0 THEN
    RAISE EXCEPTION 'Empty credential selection';
  END IF;
  UPDATE api_keys
     SET key = '~r1:' || geili_api_key_cache_id(key) || ':****',
         status = 'inactive', deleted_at = now(), updated_at = now()
   WHERE id = ANY(approved_ids) AND deleted_at IS NULL
     AND key NOT LIKE '~r1:%'
     AND EXISTS (SELECT 1 FROM users u WHERE u.id = api_keys.user_id
                 AND u.role = 'user' AND u.id <> 1 AND u.deleted_at IS NULL);
  GET DIAGNOSTICS changed = ROW_COUNT;
  IF changed <> cardinality(approved_ids) THEN
    RAISE EXCEPTION 'Retirement selection changed. Reconcile and approve a new manifest';
  END IF;
END;
$$;
COMMIT;
