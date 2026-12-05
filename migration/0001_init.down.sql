PRAGMA foreign_keys = OFF;

DROP TABLE IF EXISTS join_requests;
DROP TABLE IF EXISTS pinned_messages;
DROP TABLE IF EXISTS message_mentions;
DROP TABLE IF EXISTS reactions;
DROP TABLE IF EXISTS attachments;
DROP TABLE IF EXISTS invites;
DROP TABLE IF EXISTS group_members;
DROP TABLE IF EXISTS direct_members;
DROP TABLE IF EXISTS members;
DROP TABLE IF EXISTS text_messages;
DROP TABLE IF EXISTS system_messages;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS group_conversations;
DROP TABLE IF EXISTS direct_conversations;
DROP TABLE IF EXISTS conversations;
DROP TABLE IF EXISTS friendships;
DROP TABLE IF EXISTS blocks;
DROP TABLE IF EXISTS tokens;
DROP TABLE IF EXISTS files;
DROP TABLE IF EXISTS users;

PRAGMA foreign_keys = ON;
