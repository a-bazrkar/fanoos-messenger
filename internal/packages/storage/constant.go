package storage

const (
	// DirMode is used for shard and temp directories.
	DirMode = 0o755
	// FileMode is used for stored objects and temp files.
	FileMode = 0o600
	// TempDir is the relative directory for in-progress uploads.
	TempDir = "tmp"
	// ShardPrefixLen is how many hex characters form the shard directory.
	ShardPrefixLen = 2
	// SHA256HexLen is the hex length of a SHA-256 digest.
	SHA256HexLen = 64
	// KeyLen is the full content-addressed key length (shard + '/' + digest).
	KeyLen = ShardPrefixLen + 1 + SHA256HexLen
)
