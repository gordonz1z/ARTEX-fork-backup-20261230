-- Rename the seeded break-glass account with the product. Keep the same row,
-- password hash, sessions and every reference by user id. If an operator has
-- already created GDLLMAgent, leave both accounts alone rather than violating
-- the case-insensitive username index.
UPDATE users
SET username = 'GDLLMAgent',
    display_name = CASE
        WHEN display_name = 'ARTEX' THEN 'GDLLMAgent'
        ELSE display_name
    END,
    updated_at = now()
WHERE lower(username) = 'artex'
  AND source = 'local'
  AND is_break_glass
  AND NOT EXISTS (
      SELECT 1
      FROM users AS existing
      WHERE lower(existing.username) = 'gdllmagent'
  );
