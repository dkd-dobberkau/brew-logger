package watcher

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/olivier/brew-logger/internal/db"
	"github.com/olivier/brew-logger/internal/parser"
)

type Watcher struct {
	logsDir string
	db      *db.DB
	watcher *fsnotify.Watcher

	// Debounce map for new files
	pending   map[string]time.Time
	pendingMu sync.Mutex
}

func New(logsDir string, database *db.DB) (*Watcher, error) {
	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &Watcher{
		logsDir: logsDir,
		db:      database,
		watcher: fsWatcher,
		pending: make(map[string]time.Time),
	}, nil
}

func (w *Watcher) ImportExisting() error {
	entries, err := os.ReadDir(w.logsDir)
	if err != nil {
		return err
	}

	var imported, skipped int
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".log") {
			continue
		}
		if !strings.HasPrefix(entry.Name(), "update_") {
			continue
		}

		exists, err := w.db.HasFile(entry.Name())
		if err != nil {
			log.Printf("Error checking file %s: %v", entry.Name(), err)
			continue
		}
		if exists {
			skipped++
			continue
		}

		path := filepath.Join(w.logsDir, entry.Name())
		if err := w.processFile(path); err != nil {
			log.Printf("Error processing %s: %v", entry.Name(), err)
			continue
		}
		imported++
	}

	log.Printf("Import complete: %d imported, %d skipped (already in database)", imported, skipped)
	return nil
}

func (w *Watcher) Watch() error {
	if err := w.watcher.Add(w.logsDir); err != nil {
		return err
	}

	log.Printf("Watching directory: %s", w.logsDir)

	// Start debounce processor
	go w.processDebounced()

	for {
		select {
		case event, ok := <-w.watcher.Events:
			if !ok {
				return nil
			}

			if event.Op&fsnotify.Create == fsnotify.Create {
				if strings.HasSuffix(event.Name, ".log") && strings.Contains(filepath.Base(event.Name), "update_") {
					w.pendingMu.Lock()
					w.pending[event.Name] = time.Now()
					w.pendingMu.Unlock()
					log.Printf("New file detected: %s (waiting for completion)", filepath.Base(event.Name))
				}
			}

		case err, ok := <-w.watcher.Errors:
			if !ok {
				return nil
			}
			log.Printf("Watcher error: %v", err)
		}
	}
}

func (w *Watcher) processDebounced() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	debounceDelay := 5 * time.Second

	for range ticker.C {
		w.pendingMu.Lock()
		now := time.Now()
		var toProcess []string

		for path, addedAt := range w.pending {
			if now.Sub(addedAt) >= debounceDelay {
				toProcess = append(toProcess, path)
				delete(w.pending, path)
			}
		}
		w.pendingMu.Unlock()

		for _, path := range toProcess {
			if err := w.processFile(path); err != nil {
				log.Printf("Error processing %s: %v", filepath.Base(path), err)
			}
		}
	}
}

func (w *Watcher) processFile(path string) error {
	filename := filepath.Base(path)

	exists, err := w.db.HasFile(filename)
	if err != nil {
		return err
	}
	if exists {
		log.Printf("Skipping %s (already in database)", filename)
		return nil
	}

	result, err := parser.ParseFile(path)
	if err != nil {
		return err
	}

	if err := w.db.InsertSession(&result.Session, result.Upgrades); err != nil {
		return err
	}

	log.Printf("Imported %s: %d formulae, %d casks",
		filename, result.Session.FormulaeUpgraded, result.Session.CasksUpgraded)
	return nil
}

func (w *Watcher) Close() error {
	return w.watcher.Close()
}
