# Brew Logger Design

**Date:** 2026-01-31
**Status:** Approved

## Overview

A system to monitor Homebrew update logs, parse them into a SQLite database, and provide a Flask web app for viewing update history.

## Project Structure

```
brew-logger/
├── go/
│   ├── cmd/
│   │   └── brewlogger/
│   │       └── main.go          # Entry point
│   ├── internal/
│   │   ├── parser/
│   │   │   └── parser.go        # Log file parsing
│   │   ├── watcher/
│   │   │   └── watcher.go       # Directory monitoring
│   │   └── db/
│   │       └── db.go            # SQLite operations
│   ├── go.mod
│   └── go.sum
├── flask/
│   ├── app/
│   │   ├── __init__.py          # Flask app factory
│   │   ├── models.py            # SQLAlchemy models
│   │   ├── api.py               # REST API routes
│   │   └── views.py             # Web UI routes
│   ├── templates/
│   │   └── index.html           # Dashboard template
│   ├── static/
│   │   └── style.css
│   ├── pyproject.toml
│   └── requirements.txt
├── data/
│   └── brew_updates.db          # Shared SQLite database
└── README.md
```

## Database Schema

```sql
CREATE TABLE sessions (
    id INTEGER PRIMARY KEY,
    filename TEXT UNIQUE NOT NULL,
    started_at DATETIME NOT NULL,
    completed_at DATETIME,
    formulae_upgraded INTEGER DEFAULT 0,
    casks_upgraded INTEGER DEFAULT 0,
    errors INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE upgrades (
    id INTEGER PRIMARY KEY,
    session_id INTEGER NOT NULL,
    package_name TEXT NOT NULL,
    package_type TEXT NOT NULL,  -- 'formula' or 'cask'
    old_version TEXT NOT NULL,
    new_version TEXT NOT NULL,
    FOREIGN KEY (session_id) REFERENCES sessions(id)
);

CREATE INDEX idx_upgrades_session ON upgrades(session_id);
CREATE INDEX idx_upgrades_package ON upgrades(package_name);
CREATE INDEX idx_sessions_started ON sessions(started_at);
```

## Go Program

### Parser

Extracts data from log files using these patterns:

- Session start: `=== macOS Software Update gestartet: <date> ===`
- Structured logs: `[YYYY-MM-DD HH:MM:SS] [LEVEL] message`
- Formula upgrades: `name old_version -> new_version`
- Completion: `[INFO] Update completed. Total: X, Errors: Y`

### Watcher

Uses `fsnotify` to watch `~/.brew_update_logs/`:

- On startup: batch import all existing `.log` files not in database
- On new file: wait 5 seconds (debounce), then parse and insert
- Idempotent: uses filename as unique key to avoid duplicates

### CLI

```bash
brewlogger --watch              # Batch import + watch (default)
brewlogger --import-only        # Just import existing logs
brewlogger --db <path>          # Custom database path
brewlogger --logs-dir <path>    # Custom logs directory
```

## Flask Web App

### REST API

| Endpoint | Description |
|----------|-------------|
| `GET /api/sessions` | List sessions (paginated, filterable by date) |
| `GET /api/sessions/<id>` | Session details with upgrades |
| `GET /api/packages` | List unique packages with stats |
| `GET /api/packages/<name>/history` | Version history for package |
| `GET /api/stats` | Summary statistics |

### Web Dashboard

Single-page dashboard at `/` using HTMX:

- Summary cards (total sessions, recent upgrades)
- Session list with expandable package details
- Package search/filter
- Bootstrap 5 styling

## Dependencies

### Go
- `github.com/fsnotify/fsnotify` - File system notifications
- `github.com/mattn/go-sqlite3` - SQLite driver

### Python
- Flask
- Flask-SQLAlchemy
- HTMX (via CDN)
- Bootstrap 5 (via CDN)
