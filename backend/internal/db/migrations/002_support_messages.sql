CREATE TABLE IF NOT EXISTS support_messages (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         INTEGER REFERENCES users(id) ON DELETE SET NULL,
    sender_name     TEXT NOT NULL,
    sender_contact  TEXT NOT NULL,
    category        TEXT NOT NULL DEFAULT 'general' CHECK (category IN ('general', 'listing', 'complaint', 'technical')),
    subject         TEXT NOT NULL,
    message         TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'in_progress', 'resolved')),
    admin_reply     TEXT NOT NULL DEFAULT '',
    replied_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,
    replied_at      TEXT,
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX IF NOT EXISTS idx_support_messages_user ON support_messages(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_support_messages_status ON support_messages(status, created_at DESC);
