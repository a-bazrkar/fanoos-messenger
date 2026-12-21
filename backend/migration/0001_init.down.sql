PRAGMA foreign_keys = OFF;

DROP TABLE IF EXISTS conversation_group_membership_requests;
DROP TABLE IF EXISTS member_message_deletes;
DROP TABLE IF EXISTS member_message_text_pins;
DROP TABLE IF EXISTS message_text_pins;
DROP TABLE IF EXISTS member_unread_reactions;
DROP TABLE IF EXISTS member_unread_mentions;
DROP TABLE IF EXISTS message_reactions;
DROP TABLE IF EXISTS message_attachments;
DROP TABLE IF EXISTS conversation_group_invites;
DROP TABLE IF EXISTS member_groups;
DROP TABLE IF EXISTS member_directs;
DROP TABLE IF EXISTS members;
DROP TABLE IF EXISTS message_texts;
DROP TABLE IF EXISTS message_systems;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversation_groups;
DROP TABLE IF EXISTS conversation_directs;
DROP TABLE IF EXISTS conversations;
DROP TABLE IF EXISTS user_friendships;
DROP TABLE IF EXISTS user_blocks;
DROP TABLE IF EXISTS user_refresh_tokens;
DROP TABLE IF EXISTS user_devices;
DROP TABLE IF EXISTS files;
DROP TABLE IF EXISTS users;

PRAGMA foreign_keys = ON;
