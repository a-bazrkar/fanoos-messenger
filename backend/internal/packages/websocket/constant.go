package websocket

const (
	maxNameLen    = 128
	maxRoomLen    = 128
	eventClosing  = "connection.closing"
	EventClosing  = eventClosing // server shutdown notice type
	closeShutdown = "server shutting down"
)
