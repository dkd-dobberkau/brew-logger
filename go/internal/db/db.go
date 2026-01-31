package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	conn *sql.DB
}

type Session struct {
	ID               int64
	Filename         string
	StartedAt        time.Time
	CompletedAt      *time.Time
	FormulaeUpgraded int
	CasksUpgraded    int
	Errors           int
	CreatedAt        time.Time
}

type Upgrade struct {
	ID          int64
	SessionID   int64
	PackageName string
	PackageType string // "formula" or "cask"
	OldVersion  string
	NewVersion  string
}

func New(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return db, nil
}

func (db *DB) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY,
		filename TEXT UNIQUE NOT NULL,
		started_at DATETIME NOT NULL,
		completed_at DATETIME,
		formulae_upgraded INTEGER DEFAULT 0,
		casks_upgraded INTEGER DEFAULT 0,
		errors INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS upgrades (
		id INTEGER PRIMARY KEY,
		session_id INTEGER NOT NULL,
		package_name TEXT NOT NULL,
		package_type TEXT NOT NULL,
		old_version TEXT NOT NULL,
		new_version TEXT NOT NULL,
		FOREIGN KEY (session_id) REFERENCES sessions(id)
	);

	CREATE INDEX IF NOT EXISTS idx_upgrades_session ON upgrades(session_id);
	CREATE INDEX IF NOT EXISTS idx_upgrades_package ON upgrades(package_name);
	CREATE INDEX IF NOT EXISTS idx_sessions_started ON sessions(started_at);
	`

	_, err := db.conn.Exec(schema)
	return err
}

func (db *DB) HasFile(filename string) (bool, error) {
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM sessions WHERE filename = ?", filename).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (db *DB) InsertSession(session *Session, upgrades []Upgrade) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var completedAt interface{}
	if session.CompletedAt != nil {
		completedAt = session.CompletedAt.Format(time.RFC3339)
	}

	result, err := tx.Exec(`
		INSERT INTO sessions (filename, started_at, completed_at, formulae_upgraded, casks_upgraded, errors)
		VALUES (?, ?, ?, ?, ?, ?)
	`, session.Filename, session.StartedAt.Format(time.RFC3339), completedAt,
		session.FormulaeUpgraded, session.CasksUpgraded, session.Errors)
	if err != nil {
		return fmt.Errorf("failed to insert session: %w", err)
	}

	sessionID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare(`
		INSERT INTO upgrades (session_id, package_name, package_type, old_version, new_version)
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, u := range upgrades {
		_, err = stmt.Exec(sessionID, u.PackageName, u.PackageType, u.OldVersion, u.NewVersion)
		if err != nil {
			return fmt.Errorf("failed to insert upgrade: %w", err)
		}
	}

	return tx.Commit()
}

func (db *DB) Close() error {
	return db.conn.Close()
}
