package hashid

// Config is the salt and padding for public ids.
type Config struct {
	Salt      string
	MinLength int    // 0 means 10
	Alphabet  string // Alphabet is required. Changing it changes every encoded id.
}
