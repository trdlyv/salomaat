PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS users (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    login           TEXT NOT NULL UNIQUE,
    password_hash   TEXT NOT NULL,
    full_name       TEXT NOT NULL DEFAULT '',
    phone           TEXT NOT NULL DEFAULT '',
    role            TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('admin', 'user')),
    is_blocked      INTEGER NOT NULL DEFAULT 0 CHECK (is_blocked IN (0, 1)),
    block_reason    TEXT NOT NULL DEFAULT '',
    rating_avg      REAL NOT NULL DEFAULT 0.0,
    rating_count    INTEGER NOT NULL DEFAULT 0,
    extra_data      TEXT NOT NULL DEFAULT '{}',
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_users_login ON users(login);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

CREATE TABLE IF NOT EXISTS user_privileges (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    privilege_key   TEXT NOT NULL,
    granted_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,
    note            TEXT NOT NULL DEFAULT '',
    expires_at      TEXT,
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    UNIQUE (user_id, privilege_key)
);

CREATE TABLE IF NOT EXISTS regions (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    name            TEXT NOT NULL UNIQUE,
    slug            TEXT NOT NULL UNIQUE,
    description     TEXT NOT NULL DEFAULT '',
    center_lat      REAL NOT NULL,
    center_lng      REAL NOT NULL,
    radius_km       REAL NOT NULL DEFAULT 5.0,
    polygon_geojson TEXT NOT NULL DEFAULT '',
    is_active       INTEGER NOT NULL DEFAULT 1,
    created_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS properties (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    region_id       INTEGER REFERENCES regions(id) ON DELETE SET NULL,
    owner_id        INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_by      INTEGER NOT NULL REFERENCES users(id),
    type            TEXT NOT NULL CHECK (type IN ('apartment', 'hotel')),
    title           TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    address         TEXT NOT NULL,
    latitude        REAL NOT NULL,
    longitude       REAL NOT NULL,
    price_amount    REAL NOT NULL DEFAULT 0.0,
    price_currency  TEXT NOT NULL DEFAULT 'UZS',
    price_period    TEXT NOT NULL DEFAULT 'night' CHECK (price_period IN ('night', 'day', 'month')),
    rooms_count     INTEGER NOT NULL DEFAULT 1,
    max_guests      INTEGER NOT NULL DEFAULT 2,
    contact_phone   TEXT NOT NULL DEFAULT '',
    is_available    INTEGER NOT NULL DEFAULT 1,
    is_published    INTEGER NOT NULL DEFAULT 1,
    rating_avg      REAL NOT NULL DEFAULT 0.0,
    rating_count    INTEGER NOT NULL DEFAULT 0,
    extra_data      TEXT NOT NULL DEFAULT '{}',
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_properties_geo ON properties(latitude, longitude);
CREATE INDEX IF NOT EXISTS idx_properties_region ON properties(region_id);
CREATE INDEX IF NOT EXISTS idx_properties_type ON properties(type);
CREATE INDEX IF NOT EXISTS idx_properties_owner ON properties(owner_id);

CREATE TABLE IF NOT EXISTS property_media (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    property_id     INTEGER NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    media_type      TEXT NOT NULL CHECK (media_type IN ('image', 'video')),
    file_path       TEXT NOT NULL,
    original_name   TEXT NOT NULL DEFAULT '',
    mime_type       TEXT NOT NULL,
    file_size       INTEGER NOT NULL DEFAULT 0,
    sort_order      INTEGER NOT NULL DEFAULT 0,
    is_cover        INTEGER NOT NULL DEFAULT 0,
    uploaded_by     INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_property_media_prop ON property_media(property_id, sort_order);

CREATE TABLE IF NOT EXISTS features (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    key             TEXT NOT NULL UNIQUE,
    name            TEXT NOT NULL,
    icon            TEXT NOT NULL DEFAULT 'chip',
    category        TEXT NOT NULL DEFAULT 'general',
    value_type      TEXT NOT NULL DEFAULT 'boolean' CHECK (value_type IN ('boolean', 'text', 'number')),
    is_active       INTEGER NOT NULL DEFAULT 1,
    created_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS property_features (
    property_id     INTEGER NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    feature_id      INTEGER NOT NULL REFERENCES features(id) ON DELETE CASCADE,
    value           TEXT NOT NULL DEFAULT 'true',
    PRIMARY KEY (property_id, feature_id)
);

CREATE TABLE IF NOT EXISTS ratings (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    rater_id        INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    target_type     TEXT NOT NULL CHECK (target_type IN ('user', 'landlord', 'property')),
    target_user_id  INTEGER REFERENCES users(id) ON DELETE CASCADE,
    property_id     INTEGER REFERENCES properties(id) ON DELETE CASCADE,
    score           REAL NOT NULL CHECK (
                        score >= 0.1 AND score <= 5.0 AND
                        ABS(ROUND(score * 10) - (score * 10)) < 0.0001
                    ),
    comment         TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    CHECK (target_user_id IS NOT NULL OR property_id IS NOT NULL)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_ratings_unique_user
    ON ratings(rater_id, target_type, target_user_id)
    WHERE target_user_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_ratings_unique_property
    ON ratings(rater_id, target_type, property_id)
    WHERE property_id IS NOT NULL;
