package hashid

// Config selects the salt and padding. Callers fill it; this package does not read the environment.
type Config struct {
	Salt      string
	MinLength int
}
