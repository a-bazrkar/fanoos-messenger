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

// SQLite result codes used to classify driver failures.
const (
	SQLiteError      = 1
	SQLitePerm       = 3
	SQLiteBusy       = 5
	SQLiteLocked     = 6
	SQLiteReadOnly   = 8
	SQLiteIOErr      = 10
	SQLiteCorrupt    = 11
	SQLiteFull       = 13
	SQLiteCantOpen   = 14
	SQLiteProtocol   = 15
	SQLiteConstraint = 19
	SQLiteMismatch   = 20
	SQLiteRange      = 25
	SQLiteNotADB     = 26

	SQLitePrimaryKey = 1555
	SQLiteUnique     = 2067
)

// LogLevel selects GORM SQL verbosity when Debug is off.
type LogLevel string

const (
	LogSilent LogLevel = "silent"
	LogError  LogLevel = "error"
	LogWarn   LogLevel = "warn"
	LogInfo   LogLevel = "info"
)
