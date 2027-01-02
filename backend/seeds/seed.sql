CREATE EXTENSION IF NOT EXISTS pgcrypto;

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
    ('admin@admin.com', crypt('admin123', gen_salt('bf', 10))),
    ('user@user.com', crypt('user123', gen_salt('bf', 10))),
    ('staffdago@staff.com', crypt('staff123', gen_salt('bf', 10))),
    ('staffbuahbatu@staff.com', crypt('staff123', gen_salt('bf', 10))),
    ('staffantapani@staff.com', crypt('staff123', gen_salt('bf', 10)))
ON CONFLICT (email) DO NOTHING;

-- Assign users to groups
INSERT INTO user_groups (user_id, group_id)
SELECT u.id, g.id
FROM users u
JOIN groups g ON
    (u.email = 'admin@admin.com' AND g.name = 'admin')
    OR (u.email = 'user@user.com' AND g.name = 'members')
    OR (u.email = 'staffdago@staff.com' AND g.name = 'staff')
    OR (u.email = 'staffbuahbatu@staff.com' AND g.name = 'staff')
    OR (u.email = 'staffantapani@staff.com' AND g.name = 'staff')
ON CONFLICT (user_id, group_id) DO NOTHING;

-- Insert studios
INSERT INTO studios (name, description, location, image_url, is_open)
VALUES
    ('Studio Dago', 'A spacious studio with modern equipment.', 'Dago', '/images/studio-default.jpg', TRUE),
    ('Studio Buah Batu', 'A cozy studio perfect for small groups.', 'Buah Batu', '/images/studio-default.jpg', TRUE),
    ('Studio Antapani', 'A professional studio with excellent acoustics.', 'Antapani', '/images/studio-default.jpg', TRUE)
ON CONFLICT (name) DO NOTHING;

-- Insert rooms
INSERT INTO rooms (room_name, image_url, capacity, studio_id)
SELECT
    v.room_name,
    '/images/room-default.jpg',
    v.capacity,
    s.studio_id
FROM (
    VALUES
        ('Studio Dago', 'Dago Room 1', 10),
        ('Studio Dago', 'Dago Room 2', 15),
        ('Studio Dago', 'Dago Room 3', 20),
        ('Studio Dago', 'Dago Room 4', 15),

        ('Studio Buah Batu', 'Buah Batu Room 1', 8),
        ('Studio Buah Batu', 'Buah Batu Room 2', 10),
        ('Studio Buah Batu', 'Buah Batu Room 3', 10),
        ('Studio Buah Batu', 'Buah Batu Room 4', 8),

        ('Studio Antapani', 'Antapani Room 1', 12),
        ('Studio Antapani', 'Antapani Room 2', 15),
        ('Studio Antapani', 'Antapani Room 3', 20),
        ('Studio Antapani', 'Antapani Room 4', 15)
) AS v(studio_name, room_name, capacity)
JOIN studios s ON s.name = v.studio_name
ON CONFLICT (studio_id, room_name) DO NOTHING;

-- Insert equipment
INSERT INTO equipment (name)
VALUES
    ('Guitar'),
    ('Drum Set'),
    ('Microphone'),
    ('Keyboard')
ON CONFLICT (name) DO NOTHING;

-- Insert room_equipment
INSERT INTO room_equipment (room_id, equipment_id, quantity)
SELECT r.room_id, e.equipment_id, 1
FROM rooms r
JOIN equipment e ON e.name IN ('Guitar', 'Drum Set', 'Microphone', 'Keyboard')
WHERE r.capacity >= 10
ON CONFLICT (room_id, equipment_id) DO NOTHING;

-- Insert staff_studios
INSERT INTO staff_studios (staff_id, studio_id)
SELECT u.id, s.studio_id
FROM users u
JOIN studios s ON s.name = 'Studio Dago'
WHERE u.email = 'staffdago@staff.com'
ON CONFLICT (staff_id, studio_id) DO NOTHING;

INSERT INTO staff_studios (staff_id, studio_id)
SELECT u.id, s.studio_id
FROM users u
JOIN studios s ON s.name = 'Studio Buah Batu'
WHERE u.email = 'staffbuahbatu@staff.com' 
ON CONFLICT (staff_id, studio_id) DO NOTHING;

INSERT INTO staff_studios (staff_id, studio_id)
SELECT u.id, s.studio_id
FROM users u
JOIN studios s ON s.name = 'Studio Antapani'
WHERE u.email = 'staffantapani@staff.com'
ON CONFLICT (staff_id, studio_id) DO NOTHING;

