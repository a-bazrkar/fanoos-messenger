package database

const (
	// MemoryPath opens a shared in-memory SQLite database.
	MemoryPath = ":memory:"

	// DirMode is the permission used when creating the database parent directory.
	DirMode = 0o755

	// SchemaMigrationsSQL creates the version tracking table.
	SchemaMigrationsSQL = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version BIGINT NOT NULL PRIMARY KEY,
    dirty BOOLEAN NOT NULL
)`
)
