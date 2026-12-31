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

    -- common
    created_at           INTEGER NOT NULL,
    updated_at           INTEGER NOT NULL,
    deleted_at           INTEGER

) STRICT;

CREATE UNIQUE INDEX users_username_uq ON users (username) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX users_email_uq    ON users (email)    WHERE deleted_at IS NULL;
CREATE INDEX users_avatar_idx ON users (avatar_file_id) WHERE avatar_file_id IS NOT NULL;


-- ---------------------------- USER SETTINGS -------------------------------

CREATE TABLE user_settings (
    user_id                INTEGER PRIMARY KEY REFERENCES users(id),

    -- presence
    presence_mode          TEXT NOT NULL
        CHECK (presence_mode IN ('online', 'dnd', 'offline')),
    presence_visibility    TEXT NOT NULL
        CHECK (presence_visibility IN ('everyone', 'friends', 'nobody')),
    last_seen_visibility   TEXT NOT NULL
        CHECK (last_seen_visibility IN ('everyone', 'friends', 'nobody')),

    -- who can reach me
    who_can_message               TEXT NOT NULL
        CHECK (who_can_message IN ('everyone', 'friends')),
    who_can_send_friend_requests  TEXT NOT NULL
        CHECK (who_can_send_friend_requests IN ('everyone', 'nobody')),
    who_can_add_to_groups         TEXT NOT NULL
        CHECK (who_can_add_to_groups IN ('everyone', 'friends', 'nobody')),

    updated_at                    INTEGER NOT NULL

) STRICT;


-- ---------------------------- USER PRESENCE -------------------------------

CREATE TABLE user_presence (
    user_id      INTEGER PRIMARY KEY REFERENCES users(id),
    last_seen_at INTEGER

) STRICT;


-- ---------------------------- SESSIONS ------------------------------------

CREATE TABLE user_sessions (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id      INTEGER NOT NULL REFERENCES users(id),
    session_key  TEXT NOT NULL,
    name         TEXT,
    user_agent   TEXT,
    platform     TEXT,
    app_version  TEXT,
    ip           TEXT,
    country      TEXT,
    city         TEXT,
    created_at   INTEGER NOT NULL,
    last_seen_at INTEGER NOT NULL,
    revoked_at   INTEGER

) STRICT;

CREATE UNIQUE INDEX user_sessions_active_session_key_uq ON user_sessions (user_id, session_key) WHERE revoked_at IS NULL;
CREATE INDEX user_sessions_user_idx ON user_sessions (user_id);
CREATE INDEX user_sessions_revoked_idx ON user_sessions (revoked_at) WHERE revoked_at IS NOT NULL;


-- ---------------------------- SESSION TOKENS ------------------------------

CREATE TABLE user_session_tokens (
    session_id         INTEGER PRIMARY KEY REFERENCES user_sessions(id),
    refresh_token_hash TEXT NOT NULL UNIQUE,
    created_at         INTEGER NOT NULL,
    expires_at         INTEGER NOT NULL,   -- refresh expiry, slides on rotation, clamped by SESSION_MAX_LIFETIME
    rotated_at         INTEGER

) STRICT;

CREATE INDEX user_session_tokens_expiry_idx ON user_session_tokens (expires_at);


-- ---------------------------- USER SESSION LOGS ---------------------------

CREATE TABLE user_session_logs (
    id         INTEGER PRIMARY KEY,
    session_id INTEGER NOT NULL,          -- no FK, purging sessions must not cascade
    user_id    INTEGER NOT NULL,
    event      TEXT NOT NULL CHECK (event IN ('login', 'rotate', 'revoke', 'expire')),
    reason_key TEXT CHECK (reason_key IS NULL OR reason_key IN (
        'logout', 'replaced', 'password_changed', 'refresh_token_reuse', 'admin_action'
    )),
    token_hash TEXT,                      -- refresh token hash at this event
    ip         TEXT,
    country    TEXT,
    city       TEXT,
    user_agent TEXT,
    created_at INTEGER NOT NULL

) STRICT;

CREATE UNIQUE INDEX user_session_logs_token_hash_uq ON user_session_logs (token_hash) WHERE event = 'rotate' AND token_hash IS NOT NULL;
CREATE UNIQUE INDEX user_session_logs_expire_uq ON user_session_logs (session_id) WHERE event = 'expire';
CREATE INDEX user_session_logs_user_idx ON user_session_logs (user_id, created_at);
CREATE INDEX user_session_logs_created_idx ON user_session_logs (created_at);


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


-- ---------------------------- MEMBER MESSAGE DELETES --------------------

CREATE TABLE member_message_deletes (
    message_id INTEGER NOT NULL REFERENCES messages(id),
    member_id  INTEGER NOT NULL REFERENCES members(id),
    deleted_at INTEGER NOT NULL,

    PRIMARY KEY (message_id, member_id)

) STRICT, WITHOUT ROWID;

CREATE INDEX member_message_deletes_member_idx
    ON member_message_deletes (member_id, message_id);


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
    reply_to_message_id      INTEGER REFERENCES messages(id),
    edited_at                INTEGER

) STRICT;


-- ---------------------------- ATTACHMENTS ---------------------------------

CREATE TABLE message_attachments (
    message_id INTEGER NOT NULL REFERENCES messages(id),
    file_id    INTEGER NOT NULL REFERENCES files(id),
    position   INTEGER NOT NULL CHECK (position >= 0),

    PRIMARY KEY (message_id, file_id)

) STRICT, WITHOUT ROWID;

CREATE UNIQUE INDEX message_attachments_position_uq ON message_attachments (message_id, position);
CREATE INDEX message_attachments_file_idx ON message_attachments (file_id);


-- ---------------------------- REACTIONS -----------------------------------

CREATE TABLE message_reactions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    message_id INTEGER NOT NULL REFERENCES messages(id),
    user_id    INTEGER NOT NULL REFERENCES users(id),
    emoji      TEXT NOT NULL,
    created_at INTEGER NOT NULL

) STRICT;

CREATE UNIQUE INDEX message_reactions_pair_uq
    ON message_reactions (message_id, user_id);


-- ---------------------------- MEMBER UNREAD MENTIONS ----------------------

CREATE TABLE member_unread_mentions (
    member_id  INTEGER NOT NULL REFERENCES members(id),
    message_id INTEGER NOT NULL REFERENCES messages(id),

    PRIMARY KEY (member_id, message_id)

) STRICT, WITHOUT ROWID;

CREATE INDEX member_unread_mentions_message_idx
    ON member_unread_mentions (message_id, member_id);


-- ---------------------------- MEMBER UNREAD REACTIONS ---------------------

CREATE TABLE member_unread_reactions (
    reaction_id INTEGER PRIMARY KEY REFERENCES message_reactions(id),
    member_id   INTEGER NOT NULL REFERENCES members(id),
    message_id  INTEGER NOT NULL REFERENCES messages(id)

) STRICT;

CREATE INDEX member_unread_reactions_member_idx
    ON member_unread_reactions (member_id, message_id);
CREATE INDEX member_unread_reactions_message_idx
    ON member_unread_reactions (message_id);


-- ---------------------------- PINNED MESSAGES -----------------------------

CREATE TABLE message_text_pins (
    conversation_id INTEGER NOT NULL REFERENCES conversations(id),
    message_text_id INTEGER NOT NULL REFERENCES message_texts(message_id),
    pinned_by       INTEGER NOT NULL REFERENCES users(id),
    pinned_at       INTEGER NOT NULL,

    PRIMARY KEY (conversation_id, message_text_id)

) STRICT, WITHOUT ROWID;

CREATE INDEX message_text_pins_message_text_idx ON message_text_pins (message_text_id);


-- ---------------------------- MEMBER TEXT PINS ----------------------------

CREATE TABLE member_message_text_pins (
    message_text_id INTEGER NOT NULL REFERENCES message_texts(message_id),
    member_id       INTEGER NOT NULL REFERENCES members(id),
    pinned_at       INTEGER NOT NULL,

    PRIMARY KEY (message_text_id, member_id)

) STRICT, WITHOUT ROWID;

CREATE INDEX member_message_text_pins_member_idx
    ON member_message_text_pins (member_id, pinned_at);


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


-- ---------------------------- JOIN REQUESTS ------------------------------

CREATE TABLE conversation_group_join_requests (
    id                    INTEGER PRIMARY KEY AUTOINCREMENT,
    conversation_group_id INTEGER NOT NULL REFERENCES conversation_groups(conversation_id),
    user_id               INTEGER NOT NULL REFERENCES users(id),
    status                TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')),
    created_at            INTEGER NOT NULL,
    updated_at            INTEGER NOT NULL

) STRICT;

CREATE UNIQUE INDEX conversation_group_join_requests_pending_uq ON conversation_group_join_requests (conversation_group_id, user_id) WHERE status = 'pending';
CREATE INDEX conversation_group_join_requests_conversation_group_idx ON conversation_group_join_requests (conversation_group_id, status);
CREATE INDEX conversation_group_join_requests_user_idx ON conversation_group_join_requests (user_id, status);
