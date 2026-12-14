-- ---------------------------- USERS ---------------------------------------

CREATE TABLE users (
    id                   INTEGER PRIMARY KEY AUTOINCREMENT,

    -- user credentials
    username             TEXT NOT NULL COLLATE NOCASE,
    email                TEXT NOT NULL COLLATE NOCASE,
    password_hash        TEXT NOT NULL,

    -- user profile
    display_name         TEXT NOT NULL,
    avatar_file_id       INTEGER REFERENCES files(id),
    status               TEXT NOT NULL DEFAULT 'online' CHECK (status IN ('online', 'dnd', 'offline')),
    last_seen_at         INTEGER,

    -- common
    created_at           INTEGER NOT NULL,
    updated_at           INTEGER NOT NULL,
    deleted_at           INTEGER

) STRICT;

CREATE UNIQUE INDEX users_username_uq ON users (username) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX users_email_uq    ON users (email)    WHERE deleted_at IS NULL;
CREATE INDEX users_avatar_idx ON users (avatar_file_id) WHERE avatar_file_id IS NOT NULL;


-- ---------------------------- REFRESH TOKENS --------------------------------

CREATE TABLE user_refresh_tokens (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id     INTEGER NOT NULL REFERENCES users(id),
    token_hash  TEXT NOT NULL UNIQUE,
    device_name TEXT,
    created_at  INTEGER NOT NULL,
    expires_at  INTEGER NOT NULL,
    revoked_at  INTEGER

) STRICT;

CREATE INDEX user_refresh_tokens_user_idx    ON user_refresh_tokens (user_id);
CREATE INDEX user_refresh_tokens_expires_idx ON user_refresh_tokens (expires_at);
CREATE INDEX user_refresh_tokens_active_idx  ON user_refresh_tokens (expires_at, id) WHERE revoked_at IS NULL;


-- ---------------------------- FRIENDSHIPS --------------------------------

CREATE TABLE user_friendships (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    requester_id INTEGER NOT NULL REFERENCES users(id),
    addressee_id INTEGER NOT NULL REFERENCES users(id),
    status       TEXT NOT NULL CHECK (status IN ('pending', 'accepted')),
    created_at   INTEGER NOT NULL,
    updated_at   INTEGER NOT NULL,

    CHECK (requester_id <> addressee_id)

) STRICT;

CREATE UNIQUE INDEX user_friendships_pair_uq
    ON user_friendships (min(requester_id, addressee_id), max(requester_id, addressee_id));
CREATE INDEX user_friendships_requester_idx ON user_friendships (requester_id);
CREATE INDEX user_friendships_addressee_idx ON user_friendships (addressee_id);


-- ---------------------------- BLOCKS --------------------------------------

CREATE TABLE user_blocks (
    blocker_id INTEGER NOT NULL REFERENCES users(id),
    blocked_id INTEGER NOT NULL REFERENCES users(id),
    blocked_at INTEGER NOT NULL,

    PRIMARY KEY (blocker_id, blocked_id),
    CHECK (blocker_id <> blocked_id)

) STRICT, WITHOUT ROWID;

CREATE INDEX user_blocks_blocked_idx ON user_blocks (blocked_id);


-- ---------------------------- FILES ---------------------------------------

CREATE TABLE files (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    uploader_id  INTEGER NOT NULL REFERENCES users(id),
    storage_key  TEXT NOT NULL UNIQUE,

    -- file metadata
    file_name    TEXT NOT NULL,
    mime_type    TEXT NOT NULL,
    size_bytes   INTEGER NOT NULL CHECK (size_bytes > 0),
    sha256       BLOB NOT NULL CHECK (length(sha256) = 32),

    -- image / video
    width        INTEGER,
    height       INTEGER,

    -- video / audio
    duration_ms  INTEGER,

    -- common
    status       TEXT NOT NULL CHECK (status IN ('pending', 'verified')),
    created_at   INTEGER NOT NULL,
    updated_at   INTEGER NOT NULL
) STRICT;

CREATE INDEX files_pending_idx ON files (created_at) WHERE status = 'pending';
CREATE INDEX files_uploader_idx ON files (uploader_id, id);


-- ---------------------------- CONVERSATIONS --------------------------------

CREATE TABLE conversations (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    type            TEXT NOT NULL CHECK (type IN ('self', 'direct', 'group')),
    created_by      INTEGER NOT NULL REFERENCES users(id),
    idempotency_key TEXT,
    created_at      INTEGER NOT NULL,
    updated_at      INTEGER NOT NULL,
    deleted_at      INTEGER

) STRICT;

CREATE UNIQUE INDEX conversations_self_uq
    ON conversations (created_by) WHERE type = 'self' AND deleted_at IS NULL;
CREATE UNIQUE INDEX conversations_idempotency_uq
    ON conversations (created_by, idempotency_key) WHERE idempotency_key IS NOT NULL AND deleted_at IS NULL;


-- ---------------------------- DIRECT CONVERSATIONS ------------------------

CREATE TABLE conversation_directs (
    conversation_id INTEGER PRIMARY KEY REFERENCES conversations(id),
    user_a_id       INTEGER NOT NULL REFERENCES users(id),
    user_b_id       INTEGER NOT NULL REFERENCES users(id),

    CHECK (user_a_id < user_b_id)

) STRICT;

CREATE UNIQUE INDEX conversation_directs_pair_uq
    ON conversation_directs (user_a_id, user_b_id);
CREATE INDEX conversation_directs_user_b_idx
    ON conversation_directs (user_b_id);


-- ---------------------------- GROUP CONVERSATIONS -------------------------

CREATE TABLE conversation_groups (
    conversation_id INTEGER PRIMARY KEY REFERENCES conversations(id),
    name            TEXT NOT NULL,
    description     TEXT,
    avatar_file_id  INTEGER REFERENCES files(id),
    is_history_visible    INTEGER NOT NULL CHECK (is_history_visible IN (0, 1))

) STRICT;

CREATE INDEX conversation_groups_avatar_idx
    ON conversation_groups (avatar_file_id) WHERE avatar_file_id IS NOT NULL;
CREATE INDEX conversation_groups_name_idx ON conversation_groups (name);


-- ---------------------------- MEMBERS -------------------------------------

CREATE TABLE members (
    id                        INTEGER PRIMARY KEY AUTOINCREMENT,
    conversation_id           INTEGER NOT NULL REFERENCES conversations(id),
    user_id                   INTEGER NOT NULL REFERENCES users(id),
    last_read_at              INTEGER NOT NULL,
    last_read_message_id      INTEGER REFERENCES messages(id),
    cleared_before_message_id INTEGER REFERENCES messages(id),
    updated_at                INTEGER NOT NULL,

    UNIQUE (conversation_id, user_id)

) STRICT;

CREATE INDEX members_user_idx ON members (user_id, conversation_id);


-- ---------------------------- DIRECT MEMBERS ------------------------------

CREATE TABLE member_directs (
    member_id  INTEGER PRIMARY KEY REFERENCES members(id),
    is_closed INTEGER NOT NULL CHECK (is_closed IN (0, 1)),
    is_muted  INTEGER NOT NULL CHECK (is_muted IN (0, 1))

) STRICT;


-- ---------------------------- GROUP MEMBERS -------------------------------

CREATE TABLE member_groups (
    member_id                 INTEGER PRIMARY KEY REFERENCES members(id),
    role                      TEXT NOT NULL CHECK (role IN ('owner', 'admin', 'member')),
    notification_level        TEXT NOT NULL CHECK (notification_level IN ('all', 'mentions', 'none')),
    notifications_muted_until INTEGER,
    joined_at                 INTEGER NOT NULL,
    left_at                   INTEGER,
    left_reason               TEXT CHECK (left_reason IN ('left', 'kicked', 'banned')),
    is_silenced           INTEGER NOT NULL CHECK (is_silenced IN (0, 1)),
    silenced_until        INTEGER,

    CHECK ((left_at IS NULL) = (left_reason IS NULL)),
    CHECK (is_silenced = 1 OR silenced_until IS NULL)

) STRICT;


-- ---------------------------- MESSAGES ------------------------------------

CREATE TABLE messages (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    conversation_id INTEGER NOT NULL REFERENCES conversations(id),
    sender_id       INTEGER NOT NULL REFERENCES users(id),
    idempotency_key TEXT,
    kind            TEXT NOT NULL CHECK (kind IN ('text', 'system')),
    created_at      INTEGER NOT NULL,
    updated_at      INTEGER NOT NULL,
    deleted_at      INTEGER

) STRICT;

-- history paging, unread counts
CREATE INDEX messages_conv_id_idx
    ON messages (conversation_id, id);
-- client sync
CREATE INDEX messages_conv_updated_idx
    ON messages (conversation_id, updated_at, id);
CREATE UNIQUE INDEX messages_idempotency_uq
    ON messages (sender_id, idempotency_key) WHERE idempotency_key IS NOT NULL;
CREATE INDEX messages_sender_idx ON messages (sender_id, id);


-- ---------------------------- SYSTEM MESSAGES -----------------------------

CREATE TABLE message_systems (
    message_id INTEGER PRIMARY KEY REFERENCES messages(id),
    event      TEXT NOT NULL,
    data       TEXT

) STRICT;


-- ---------------------------- TEXT MESSAGES -------------------------------

CREATE TABLE message_texts (
    message_id               INTEGER PRIMARY KEY REFERENCES messages(id),
    content                  TEXT,
    reply_to_message_text_id INTEGER REFERENCES message_texts(message_id),
    forwarded_from_user_id   INTEGER REFERENCES users(id),
    edited_at                INTEGER

) STRICT;


-- ---------------------------- MEMBER MESSAGE DELETES --------------------

CREATE TABLE message_text_member_deletes (
    message_text_id INTEGER NOT NULL REFERENCES message_texts(message_id),
    member_id       INTEGER NOT NULL REFERENCES members(id),
    deleted_at      INTEGER NOT NULL,

    PRIMARY KEY (message_text_id, member_id)

) STRICT, WITHOUT ROWID;

CREATE INDEX message_text_member_deletes_member_idx
    ON message_text_member_deletes (member_id, message_text_id);


-- ---------------------------- ATTACHMENTS ---------------------------------

CREATE TABLE message_text_attachments (
    message_text_id INTEGER NOT NULL REFERENCES message_texts(message_id),
    file_id         INTEGER NOT NULL REFERENCES files(id),
    position        INTEGER NOT NULL CHECK (position >= 0),

    PRIMARY KEY (message_text_id, file_id)

) STRICT, WITHOUT ROWID;

CREATE UNIQUE INDEX message_text_attachments_position_uq ON message_text_attachments (message_text_id, position);
CREATE INDEX message_text_attachments_file_idx ON message_text_attachments (file_id);


-- ---------------------------- REACTIONS -----------------------------------

CREATE TABLE message_reactions (
    message_id INTEGER NOT NULL REFERENCES messages(id),
    user_id    INTEGER NOT NULL REFERENCES users(id),
    emoji      TEXT NOT NULL,
    created_at INTEGER NOT NULL,

    PRIMARY KEY (message_id, user_id, emoji)

) STRICT, WITHOUT ROWID;


-- ---------------------------- MESSAGE MENTIONS ----------------------------

CREATE TABLE message_text_mentions (
    message_text_id INTEGER NOT NULL REFERENCES message_texts(message_id),
    user_id         INTEGER NOT NULL REFERENCES users(id),

    PRIMARY KEY (message_text_id, user_id)

) STRICT, WITHOUT ROWID;

CREATE INDEX message_text_mentions_user_idx ON message_text_mentions (user_id, message_text_id);


-- ---------------------------- PINNED MESSAGES -----------------------------

CREATE TABLE message_text_pins (
    conversation_id INTEGER NOT NULL REFERENCES conversations(id),
    message_text_id INTEGER NOT NULL REFERENCES message_texts(message_id),
    pinned_by       INTEGER NOT NULL REFERENCES users(id),
    pinned_at       INTEGER NOT NULL,

    PRIMARY KEY (conversation_id, message_text_id)

) STRICT, WITHOUT ROWID;

CREATE INDEX message_text_pins_message_text_idx ON message_text_pins (message_text_id);


-- ---------------------------- INVITES -------------------------------------

CREATE TABLE conversation_group_invites (
    code                  TEXT PRIMARY KEY,
    conversation_group_id INTEGER NOT NULL REFERENCES conversation_groups(conversation_id),
    created_by            INTEGER NOT NULL REFERENCES users(id),
    max_uses              INTEGER CHECK (max_uses IS NULL OR max_uses > 0),
    use_count             INTEGER NOT NULL CHECK (use_count >= 0),
    expires_at            INTEGER,
    revoked_at            INTEGER,
    created_at            INTEGER NOT NULL,

    CHECK (max_uses IS NULL OR use_count <= max_uses)

) STRICT, WITHOUT ROWID;

CREATE INDEX conversation_group_invites_conversation_group_idx ON conversation_group_invites (conversation_group_id);


-- ---------------------------- MEMBERSHIP REQUESTS ------------------------

CREATE TABLE conversation_group_membership_requests (
    id                    INTEGER PRIMARY KEY AUTOINCREMENT,
    conversation_group_id INTEGER NOT NULL REFERENCES conversation_groups(conversation_id),
    user_id               INTEGER NOT NULL REFERENCES users(id),
    status                TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')),
    created_at            INTEGER NOT NULL,
    updated_at            INTEGER NOT NULL

) STRICT;

CREATE UNIQUE INDEX conversation_group_membership_requests_pending_uq ON conversation_group_membership_requests (conversation_group_id, user_id) WHERE status = 'pending';
CREATE INDEX conversation_group_membership_requests_conversation_group_idx ON conversation_group_membership_requests (conversation_group_id, status);
CREATE INDEX conversation_group_membership_requests_user_idx ON conversation_group_membership_requests (user_id, status);
