package service

// TODO(auth): when delete-user exists, soft-delete the user and hard-delete
// their tokens first, then their devices, in one transaction.

// TODO(auth): after a device logout, its open websocket stays connected until
// the access token expires, because the hub is keyed by user, not device.

// TODO(auth): optional later: new-login alert and an auth_events history table.
