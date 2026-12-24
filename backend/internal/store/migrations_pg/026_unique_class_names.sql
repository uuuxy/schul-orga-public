-- +goose Up
-- Deduplicate classes
-- 1. Create a temp table of ID mapping (keep the MIN(id) as the canonical one)
CREATE TEMP TABLE class_mapping AS
SELECT id as old_id, 
       FIRST_VALUE(id) OVER (PARTITION BY name ORDER BY id) as new_id
FROM classes;

-- 2. Resolve conflicts in 'wishes' before updating
-- If multiple rows would result in the same (user_id, new_class_id, subject_id),
-- keep only one (the one with the lowest priority value, e.g. 1 over 3).
DELETE FROM wishes w1
USING (
    SELECT w.id, 
           ROW_NUMBER() OVER (PARTITION BY w.user_id, m.new_id, w.subject_id ORDER BY w.priority ASC, w.id ASC) as rn
    FROM wishes w
    JOIN class_mapping m ON w.class_id = m.old_id
) w2
WHERE w1.id = w2.id AND w2.rn > 1;

-- 3. Update wishes to point to the canonical class ID
UPDATE wishes 
SET class_id = m.new_id
FROM class_mapping m
WHERE wishes.class_id = m.old_id
AND m.old_id != m.new_id;

-- 4. Delete the non-canonical classes
DELETE FROM classes
WHERE id NOT IN (SELECT new_id FROM class_mapping);

-- 5. Add the UNIQUE constraint on name
ALTER TABLE classes DROP CONSTRAINT IF EXISTS classes_name_key;
ALTER TABLE classes ADD CONSTRAINT classes_name_key UNIQUE (name);

-- +goose Down
ALTER TABLE classes DROP CONSTRAINT IF EXISTS classes_name_key;
