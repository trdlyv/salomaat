CREATE TABLE IF NOT EXISTS taxi_rides (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         INTEGER REFERENCES users(id) ON DELETE SET NULL,
    passenger_name  TEXT NOT NULL,
    passenger_phone TEXT NOT NULL,
    pickup_address  TEXT NOT NULL,
    pickup_lat      REAL NOT NULL DEFAULT 41.311081,
    pickup_lng      REAL NOT NULL DEFAULT 69.279737,
    dropoff_address TEXT NOT NULL,
    dropoff_lat     REAL NOT NULL DEFAULT 41.311081,
    dropoff_lng     REAL NOT NULL DEFAULT 69.279737,
    property_id     INTEGER REFERENCES properties(id) ON DELETE SET NULL,
    tariff          TEXT NOT NULL DEFAULT 'comfort' CHECK (tariff IN ('start', 'comfort', 'cyber_vip', 'van')),
    distance_km     REAL NOT NULL DEFAULT 3.5,
    estimated_price REAL NOT NULL DEFAULT 18000,
    driver_name     TEXT NOT NULL DEFAULT '',
    car_model       TEXT NOT NULL DEFAULT '',
    car_plate       TEXT NOT NULL DEFAULT '',
    eta_minutes     INTEGER NOT NULL DEFAULT 4,
    status          TEXT NOT NULL DEFAULT 'searching' CHECK (status IN ('searching', 'assigned', 'arriving', 'in_ride', 'completed', 'cancelled')),
    notes           TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_taxi_rides_user ON taxi_rides(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_taxi_rides_status ON taxi_rides(status, created_at DESC);

CREATE TABLE IF NOT EXISTS ai_logs (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER REFERENCES users(id) ON DELETE SET NULL,
    question   TEXT NOT NULL,
    answer     TEXT NOT NULL,
    intent     TEXT NOT NULL DEFAULT 'general',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
