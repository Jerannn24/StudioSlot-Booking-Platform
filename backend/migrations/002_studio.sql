-- +goose Up
CREATE TABLE IF NOT EXISTS studios (
    studio_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT UNIQUE NOT NULL,
    description TEXT,
    location TEXT,
    image_url TEXT DEFAULT '/images/studio-default.jpg',
    is_open BOOLEAN DEFAULT TRUE,
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS rooms (
    room_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_name TEXT UNIQUE NOT NULL,
    image_url TEXT DEFAULT '/images/room-default.jpg',
    capacity INTEGER NOT NULL,
    studio_id UUID NOT NULL REFERENCES studios(studio_id) ON DELETE CASCADE,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE (studio_id, room_name)
);

CREATE INDEX IF NOT EXISTS idx_rooms_studio_id
    ON rooms(studio_id);

CREATE TABLE IF NOT EXISTS equipment (
    equipment_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT UNIQUE NOT NULL,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS room_equipment (
    room_id UUID NOT NULL REFERENCES rooms(room_id) ON DELETE CASCADE,
    equipment_id UUID NOT NULL REFERENCES equipment(equipment_id) ON DELETE CASCADE,
    quantity INTEGER NOT NULL DEFAULT 1,

    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    PRIMARY KEY (room_id, equipment_id),
    CONSTRAINT quantity_positive CHECK (quantity > 0)
);

CREATE TABLE IF NOT EXISTS staff_studios (
    staff_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    studio_id UUID NOT NULL REFERENCES studios(studio_id) ON DELETE CASCADE,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    PRIMARY KEY (staff_id, studio_id)
);

    
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION check_staff_studio_group()
RETURNS TRIGGER AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM user_groups ug
        JOIN groups g ON ug.group_id = g.id
        WHERE ug.user_id = NEW.staff_id
          AND g.name = 'staff'
    ) THEN
        RAISE EXCEPTION 'User % must belong to the staff group', NEW.staff_id
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_check_staff_studio_group
    BEFORE INSERT OR UPDATE OF staff_id ON staff_studios
    FOR EACH ROW
    EXECUTE FUNCTION check_staff_studio_group();

CREATE TABLE IF NOT EXISTS studio_schedules (
    schedule_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    studio_id UUID NOT NULL REFERENCES studios(studio_id) ON DELETE CASCADE,
    day_of_week INTEGER NOT NULL CHECK (day_of_week >= 0 AND day_of_week <= 6),
    open_time TIME NOT NULL,
    close_time TIME NOT NULL,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    CONSTRAINT open_before_close CHECK (open_time < close_time),
    UNIQUE (studio_id, day_of_week)
);

CREATE TABLE IF NOT EXISTS studio_unavailable_times (
    unavailable_time_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    studio_id UUID NOT NULL REFERENCES studios(studio_id) ON DELETE CASCADE,
    close_date TIMESTAMP WITH TIME ZONE NOT NULL,
    reason TEXT,
  
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS room_unavailable_times (
    unavailable_time_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id UUID NOT NULL REFERENCES rooms(room_id) ON DELETE CASCADE,
    close_date TIMESTAMP WITH TIME ZONE NOT NULL,
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    reason TEXT,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    CONSTRAINT start_before_end CHECK (start_time < end_time)
);

-- +goose Down
DROP TABLE IF EXISTS room_unavailable_times;
DROP TABLE IF EXISTS studio_unavailable_times;
DROP TABLE IF EXISTS studio_schedules;
DROP TRIGGER IF EXISTS trg_check_staff_studio_group ON staff_studios;
DROP FUNCTION IF EXISTS check_staff_studio_group();
DROP TABLE IF EXISTS staff_studios;
DROP TABLE IF EXISTS room_equipment;
DROP TABLE IF EXISTS equipment;
DROP INDEX IF EXISTS idx_rooms_studio_id;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS studios;