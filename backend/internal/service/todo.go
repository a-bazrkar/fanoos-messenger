package service

// TODO(auth): when delete-user exists, soft-delete the user and hard-delete
// their tokens first, then their devices, in one transaction.
// Revoke all of that user's sessions through revokeAndKick after the commit.

// TODO(auth): optional later: new-login alert and an auth_events history table.
