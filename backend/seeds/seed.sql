-- Insert groups first
INSERT INTO groups (name)
VALUES
    ('admin'),
    ('members'),
    ('staff')
ON CONFLICT (name) DO NOTHING;

-- Insert users
INSERT INTO users (email, password_hash)
VALUES
    ('admin', 'admin'),
    ('user', 'user'),
    ('staff', 'staff')
ON CONFLICT (email) DO NOTHING;

-- Assign users to groups
INSERT INTO user_groups (user_id, group_id)
SELECT u.id, g.id
FROM users u
JOIN groups g ON
    (u.email = 'admin' AND g.name = 'admin')
    OR (u.email = 'user' AND g.name = 'members')
    OR (u.email = 'staff' AND g.name = 'staff')
ON CONFLICT (user_id, group_id) DO NOTHING;