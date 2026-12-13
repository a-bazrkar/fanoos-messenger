package websocket

const (
	maxNameLen        = 128
	eventClosing      = "connection.closing"
	EventClosing      = eventClosing // server shutdown notice type
	closeShutdown     = "server shutting down"
	closeKicked       = "connection closed"
	closeFrameLimit   = "frame rate exceeded"
	closeTokenExpired = "token expired"
)
