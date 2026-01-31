package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/olivier/brew-logger/internal/db"
	"github.com/olivier/brew-logger/internal/watcher"
)

func main() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("Failed to get home directory: %v", err)
	}

	defaultLogsDir := filepath.Join(homeDir, ".brew_update_logs")
	defaultDBPath := filepath.Join(homeDir, "Versioncontrol/local/brew-logger/data/brew_updates.db")

	logsDir := flag.String("logs-dir", defaultLogsDir, "Directory containing brew update logs")
	dbPath := flag.String("db", defaultDBPath, "Path to SQLite database")
	importOnly := flag.Bool("import-only", false, "Only import existing logs, don't watch")
	flag.Parse()

	log.Printf("Brew Logger starting...")
	log.Printf("Logs directory: %s", *logsDir)
	log.Printf("Database: %s", *dbPath)

	// Ensure data directory exists
	if err := os.MkdirAll(filepath.Dir(*dbPath), 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	// Open database
	database, err := db.New(*dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	// Create watcher
	w, err := watcher.New(*logsDir, database)
	if err != nil {
		log.Fatalf("Failed to create watcher: %v", err)
	}
	defer w.Close()

	// Import existing logs
	log.Printf("Importing existing logs...")
	if err := w.ImportExisting(); err != nil {
		log.Fatalf("Failed to import existing logs: %v", err)
	}

	if *importOnly {
		log.Printf("Import complete. Exiting (--import-only specified).")
		return
	}

	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Printf("Shutting down...")
		w.Close()
		database.Close()
		os.Exit(0)
	}()

	// Start watching
	if err := w.Watch(); err != nil {
		log.Fatalf("Watcher error: %v", err)
	}
}
