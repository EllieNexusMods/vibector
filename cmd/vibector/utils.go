package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func detectFormatFromExtension(filePath string) (string, error) {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".json":
		return "json", nil
	case ".txt", ".text":
		return "text", nil
	case "":
		return "text", nil
	default:
		return "", fmt.Errorf("unsupported file extension: %s", ext)
	}
}

// parseSince converts a human window spec into the earliest commit time to include,
// relative to the current date. An empty spec means "no filter" (zero time).
func parseSince(spec string) (time.Time, error) {
	return parseSinceFrom(time.Now(), spec)
}

// parseSinceFrom is the testable core of parseSince: it resolves the window against a
// supplied reference time. Spec syntax is <n><unit> where n is a positive integer and
// unit is one of d (days), w (weeks), m (months), y (years). Note m means months, not
// minutes — sub-day windows are not meaningful for commit-history analysis.
func parseSinceFrom(now time.Time, spec string) (time.Time, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return time.Time{}, nil
	}

	unit := spec[len(spec)-1]
	n, err := strconv.Atoi(spec[:len(spec)-1])
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid time window %q: expected <number><unit>, e.g. 30d, 4w, 6m, 1y", spec)
	}
	if n <= 0 {
		return time.Time{}, fmt.Errorf("invalid time window %q: amount must be a positive integer", spec)
	}

	switch unit {
	case 'd':
		return now.AddDate(0, 0, -n), nil
	case 'w':
		return now.AddDate(0, 0, -7*n), nil
	case 'm':
		return now.AddDate(0, -n, 0), nil
	case 'y':
		return now.AddDate(-n, 0, 0), nil
	default:
		return time.Time{}, fmt.Errorf("invalid time window %q: unknown unit %q (use d=days, w=weeks, m=months, y=years)", spec, string(unit))
	}
}
