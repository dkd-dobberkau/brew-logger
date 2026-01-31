# Brew Logger

Monitor and track Homebrew update logs with a Go watcher and Flask web dashboard.

## Features

- **Go Watcher**: Monitors `~/.brew_update_logs/` for new update logs, parses them, and stores in SQLite
- **Flask Dashboard**: Web UI to browse update sessions, package history, and statistics
- **REST API**: JSON endpoints for integration with other tools

## Quick Start

### 1. Import existing logs & start watcher

```bash
cd go
go build -o brewlogger ./cmd/brewlogger
./brewlogger --watch
```

### 2. Start web dashboard

```bash
cd flask
uv sync
uv run flask run
# Open http://127.0.0.1:5001
```

## Project Structure

```
brew-logger/
├── go/                     # Go log watcher
│   ├── cmd/brewlogger/     # CLI entry point
│   └── internal/
│       ├── parser/         # Log file parser
│       ├── watcher/        # Directory watcher (fsnotify)
│       └── db/             # SQLite operations
├── flask/                  # Flask web app
│   ├── app/
│   │   ├── api.py          # REST API endpoints
│   │   ├── views.py        # Web UI routes
│   │   └── models.py       # SQLAlchemy models
│   └── templates/          # Jinja2 templates
└── data/
    └── brew_updates.db     # SQLite database
```

## CLI Options

```bash
brewlogger --watch              # Import existing + watch for new (default)
brewlogger --import-only        # Just import existing logs
brewlogger --db <path>          # Custom database path
brewlogger --logs-dir <path>    # Custom logs directory
```

## API Endpoints

| Endpoint | Description |
|----------|-------------|
| `GET /api/sessions` | List sessions (supports `?limit=`, `?offset=`, `?from=`, `?to=`) |
| `GET /api/sessions/<id>` | Session details with all upgrades |
| `GET /api/packages` | All packages with upgrade counts |
| `GET /api/packages/<name>/history` | Version history for a package |
| `GET /api/stats` | Summary statistics |

## Requirements

- Go 1.21+
- Python 3.10+
- [uv](https://github.com/astral-sh/uv) (Python package manager)

## License

MIT License - see [LICENSE](LICENSE)
