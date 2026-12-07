package errcore

// Code is the numeric identifier sent to clients.
type Code int

// Key is the stable, lowercase, dot-separated identifier.
// Call sites match on a key. They must not branch on the public message.
type Key string
