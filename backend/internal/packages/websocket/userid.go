package websocket

// UserID is the authenticated user attached to a connection.
type UserID int64

// UserIDFromInt64 converts an int64 user id into UserID.
func UserIDFromInt64(v int64) UserID {
	return UserID(v)
}

// Int64 returns the underlying int64 value.
func (id UserID) Int64() int64 {
	return int64(id)
}
