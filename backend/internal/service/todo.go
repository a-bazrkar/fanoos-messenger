package service

// TODO(auth): when delete-user exists, soft-delete the user and hard-delete
// their tokens first, then their devices, in one transaction.
// Revoke all of that user's sessions through revokeAndKick after the commit.

// TODO(auth): per-device last-seen update on websocket disconnect.

// TODO(auth): optional new-login alert using the logs.

// TODO(auth): IPs are personal data. Keep retention short and delete a
// user's logs on account deletion.
