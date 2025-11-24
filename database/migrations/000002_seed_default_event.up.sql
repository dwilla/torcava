-- Seed default TorChestra event
-- Only insert if no events exist yet
INSERT INTO events (
    created_at,
    updated_at,
    name,
    description,
    venue,
    event_date,
    doors_open,
    price_advance,
    price_door,
    active
)
SELECT
    datetime('now'),
    datetime('now'),
    'TorChestra',
    'Live at the El Cortez - An unforgettable night of instrumental music and visuals',
    'El Cortez Theater, Truth or Consequences, NM',
    '2025-01-17 19:00:00',
    '2025-01-17 18:30:00',
    800,  -- $8.00 in cents
    1000, -- $10.00 in cents
    1     -- active = true
WHERE NOT EXISTS (SELECT 1 FROM events);
