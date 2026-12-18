package websocket

// UserID is the authenticated user attached to a connection.
type UserID int64

func (id UserID) Int64() int64 { return int64(id) }
