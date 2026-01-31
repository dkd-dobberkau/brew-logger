package parser

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/olivier/brew-logger/internal/db"
)

var (
	// Session header: === macOS Software Update gestartet: Sat Jan 31 13:36:44 CET 2026 ===
	sessionStartRe = regexp.MustCompile(`=== macOS Software Update gestartet: (.+) ===`)

	// Structured log: [2026-01-31 13:36:44] [INFO] message
	structuredLogRe = regexp.MustCompile(`\[(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})\] \[(\w+)\] (.+)`)

	// Package upgrade: minikube 1.37.0 -> 1.38.0
	upgradeRe = regexp.MustCompile(`^([a-zA-Z0-9_/-]+)\s+(\S+)\s+->\s+(\S+)$`)

	// Completion: [INFO] Update completed. Total: 19, Errors: 0
	completionRe = regexp.MustCompile(`Update completed\. Total: (\d+), Errors: (\d+)`)
)

type ParseResult struct {
	Session  db.Session
	Upgrades []db.Upgrade
}

func ParseFile(path string) (*ParseResult, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	result := &ParseResult{
		Session: db.Session{
			Filename: filepath.Base(path),
		},
	}

	scanner := bufio.NewScanner(file)
	var lastTimestamp time.Time
	var inFormulaeSection, inCasksSection bool
	var errors int

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Parse session start
		if matches := sessionStartRe.FindStringSubmatch(line); matches != nil {
			if t, err := parseSessionDate(matches[1]); err == nil {
				result.Session.StartedAt = t
			}
			continue
		}

		// Track structured log timestamps and section changes
		if matches := structuredLogRe.FindStringSubmatch(line); matches != nil {
			if t, err := time.Parse("2006-01-02 15:04:05", matches[1]); err == nil {
				lastTimestamp = t
			}

			msg := matches[3]

			// Check for completion message
			if compMatches := completionRe.FindStringSubmatch(msg); compMatches != nil {
				errors, _ = strconv.Atoi(compMatches[2])
				result.Session.Errors = errors
			}

			// Detect section changes from structured log messages
			if strings.Contains(msg, "outdated formulae found") {
				inFormulaeSection = true
				inCasksSection = false
			} else if strings.Contains(msg, "outdated casks found") {
				inFormulaeSection = false
				inCasksSection = true
			}
			continue
		}

		// Detect section changes from brew output (fallback)
		if strings.HasPrefix(line, "==> Upgrading") && strings.Contains(line, "outdated packages") {
			if !inFormulaeSection && !inCasksSection {
				inFormulaeSection = true
			}
			continue
		}

		// Parse upgrade lines
		if matches := upgradeRe.FindStringSubmatch(line); matches != nil {
			packageType := "formula"
			if inCasksSection {
				packageType = "cask"
			}

			result.Upgrades = append(result.Upgrades, db.Upgrade{
				PackageName: matches[1],
				PackageType: packageType,
				OldVersion:  matches[2],
				NewVersion:  matches[3],
			})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Set completion time
	if !lastTimestamp.IsZero() {
		result.Session.CompletedAt = &lastTimestamp
	}

	// Count upgrades by type
	for _, u := range result.Upgrades {
		if u.PackageType == "formula" {
			result.Session.FormulaeUpgraded++
		} else {
			result.Session.CasksUpgraded++
		}
	}

	return result, nil
}

func parseSessionDate(s string) (time.Time, error) {
	// Format: Sat Jan 31 13:36:44 CET 2026
	// Go layout: Mon Jan 2 15:04:05 MST 2006
	return time.Parse("Mon Jan 2 15:04:05 MST 2006", s)
}
