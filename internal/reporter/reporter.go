package reporter

import (
	"fmt"
	"time"

	"github.com/anisimov-anthony/vibector/internal/detector"
	"github.com/anisimov-anthony/vibector/internal/metrics"
)

type ReportData struct {
	Indicated  []*detector.IndicatedCommit
	Stats      *metrics.RepositoryStats
	Thresholds *detector.Thresholds
	Window     *WindowInfo // nil = full history analyzed
}

// WindowInfo describes the time window the analysis was limited to, if any.
type WindowInfo struct {
	Spec  string    // the original spec, e.g. "6m"
	Since time.Time // earliest commit time included
}

type Reporter interface {
	Generate(data *ReportData) (string, error)
}

func NewReporter(format string) (Reporter, error) {
	switch format {
	case "text":
		return &TextReporter{}, nil
	case "json":
		return &JSONReporter{}, nil
	default:
		return nil, fmt.Errorf("unsupported report format: %s", format)
	}
}
