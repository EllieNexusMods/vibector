package reporter

import (
	"encoding/json"
	"time"

	"github.com/anisimov-anthony/vibector/internal/detector"
)

type JSONReporter struct{}

type JSONReport struct {
	Statistics      JSONStats      `json:"statistics"`
	Thresholds      JSONThresholds `json:"thresholds"`
	IndicatedCount  int            `json:"indicated_count"`
	AnalyzedAuthors int            `json:"analyzed_authors"`
	Authors         []JSONAuthor   `json:"authors"`
}

type JSONStats struct {
	TotalCommits         int              `json:"total_commits"`
	CommitPairs          int              `json:"commit_pairs"`
	UniqueAuthors        int              `json:"unique_authors"`
	TimeSpanSeconds      float64          `json:"time_span_seconds"`
	TotalLOCAdded        int64            `json:"total_loc_added_filtered"`
	TotalLOCDeleted      int64            `json:"total_loc_deleted_filtered"`
	UnfilteredLOCAdded   int64            `json:"total_loc_added_unfiltered"`
	UnfilteredLOCDeleted int64            `json:"total_loc_deleted_unfiltered"`
	AverageVelocity      float64          `json:"average_velocity_loc_per_min"`
	MedianVelocity       float64          `json:"median_velocity_loc_per_min"`
	VelocityPercentiles  *JSONPercentiles `json:"velocity_percentiles,omitempty"`
	Window               *JSONWindow      `json:"window,omitempty"`
}

type JSONWindow struct {
	Spec  string `json:"spec"`
	Since string `json:"since"`
}

type JSONAuthor struct {
	Email              string                `json:"email"`
	Name               string                `json:"name"`
	CommitCount        int                   `json:"commit_count"`
	LOCAdded           int64                 `json:"loc_added"`
	LOCDeleted         int64                 `json:"loc_deleted"`
	AvgVelocityMin     float64               `json:"avg_velocity_per_min"`
	MaxVelocityMin     float64               `json:"max_velocity_per_min"`
	FirstCommit        string                `json:"first_commit,omitempty"`
	LastCommit         string                `json:"last_commit,omitempty"`
	IndicatedCount     int                   `json:"indicated_count"`
	IndicatorBreakdown map[string]int        `json:"indicator_breakdown"`
	IndicatedCommits   []JSONIndicatedCommit `json:"indicated_commits"`
}

type JSONPercentiles struct {
	P50 float64 `json:"p50"`
	P75 float64 `json:"p75"`
	P90 float64 `json:"p90"`
	P95 float64 `json:"p95"`
	P99 float64 `json:"p99"`
}

type JSONThresholds struct {
	SuspiciousAdditions int64   `json:"suspicious_additions"`
	SuspiciousDeletions int64   `json:"suspicious_deletions"`
	MaxAdditionsPerMin  float64 `json:"max_additions_per_min"`
	MaxDeletionsPerMin  float64 `json:"max_deletions_per_min"`
	MinTimeDeltaSeconds int64   `json:"min_time_delta_seconds"`
}

type JSONIndicatedCommit struct {
	Hash                string   `json:"hash"`
	Author              string   `json:"author"`
	Email               string   `json:"email"`
	Timestamp           string   `json:"timestamp"`
	Message             string   `json:"message"`
	Additions           int64    `json:"additions_filtered"`
	Deletions           int64    `json:"deletions_filtered"`
	TotalAdditions      int64    `json:"additions_total"`
	TotalDeletions      int64    `json:"deletions_total"`
	CommentAdditions    int64    `json:"comment_additions"`
	FilesChanged        int      `json:"files_changed_filtered"`
	FilesChangedTotal   int      `json:"files_changed_total"`
	TimeDelta           float64  `json:"time_delta_seconds"`
	AdditionVelocityMin float64  `json:"addition_velocity_per_min"`
	DeletionVelocityMin float64  `json:"deletion_velocity_per_min"`
	Indicators          []string `json:"indicators"`
}

func (r *JSONReporter) Generate(data *ReportData) (string, error) {
	authorReports := GroupByAuthor(data)

	report := JSONReport{
		Statistics: JSONStats{
			TotalCommits:         data.Stats.TotalCommits,
			CommitPairs:          data.Stats.TotalCommitPairs,
			UniqueAuthors:        data.Stats.UniqueAuthors,
			TimeSpanSeconds:      data.Stats.TimeSpan.Seconds(),
			TotalLOCAdded:        data.Stats.TotalLOCAdded,
			TotalLOCDeleted:      data.Stats.TotalLOCDeleted,
			UnfilteredLOCAdded:   data.Stats.UnfilteredLOCAdded,
			UnfilteredLOCDeleted: data.Stats.UnfilteredLOCDeleted,
			AverageVelocity:      data.Stats.AverageVelocity,
			MedianVelocity:       data.Stats.MedianVelocity,
		},
		Thresholds: JSONThresholds{
			SuspiciousAdditions: data.Thresholds.SuspiciousAdditions,
			SuspiciousDeletions: data.Thresholds.SuspiciousDeletions,
			MaxAdditionsPerMin:  data.Thresholds.MaxAdditionsPerMin,
			MaxDeletionsPerMin:  data.Thresholds.MaxDeletionsPerMin,
			MinTimeDeltaSeconds: data.Thresholds.MinTimeDeltaSeconds,
		},
		IndicatedCount:  len(data.Indicated),
		AnalyzedAuthors: len(authorReports),
		Authors:         make([]JSONAuthor, len(authorReports)),
	}

	if data.Stats.VelocityPercentile != nil {
		report.Statistics.VelocityPercentiles = &JSONPercentiles{
			P50: data.Stats.VelocityPercentile.P50,
			P75: data.Stats.VelocityPercentile.P75,
			P90: data.Stats.VelocityPercentile.P90,
			P95: data.Stats.VelocityPercentile.P95,
			P99: data.Stats.VelocityPercentile.P99,
		}
	}

	if data.Window != nil {
		report.Statistics.Window = &JSONWindow{
			Spec:  data.Window.Spec,
			Since: data.Window.Since.Format(time.RFC3339),
		}
	}

	for i, ar := range authorReports {
		author := JSONAuthor{
			Email:              ar.Email,
			Name:               ar.Name,
			IndicatedCount:     ar.IndicatedCount,
			IndicatorBreakdown: ar.IndicatorCounts,
			IndicatedCommits:   make([]JSONIndicatedCommit, len(ar.IndicatedCommits)),
		}
		if ar.Stats != nil {
			author.CommitCount = ar.Stats.CommitCount
			author.LOCAdded = ar.Stats.LOCAdded
			author.LOCDeleted = ar.Stats.LOCDeleted
			author.AvgVelocityMin = ar.Stats.AvgVelocity
			author.MaxVelocityMin = ar.Stats.MaxVelocity
			if !ar.Stats.FirstCommit.IsZero() {
				author.FirstCommit = ar.Stats.FirstCommit.Format(time.RFC3339)
			}
			if !ar.Stats.LastCommit.IsZero() {
				author.LastCommit = ar.Stats.LastCommit.Format(time.RFC3339)
			}
		}
		for j, s := range ar.IndicatedCommits {
			author.IndicatedCommits[j] = toJSONIndicatedCommit(s)
		}
		report.Authors[i] = author
	}

	bytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", err
	}

	return string(bytes), nil
}

func toJSONIndicatedCommit(s *detector.IndicatedCommit) JSONIndicatedCommit {
	commit := JSONIndicatedCommit{
		Hash:              s.Pair.Current.Hash,
		Author:            s.Pair.Current.Author,
		Email:             s.Pair.Current.Email,
		Timestamp:         s.Pair.Current.Timestamp.Format(time.RFC3339),
		Message:           s.Pair.Current.Message,
		Additions:         s.Pair.Stats.Additions,
		Deletions:         s.Pair.Stats.Deletions,
		TotalAdditions:    s.Pair.Stats.TotalAdditions,
		TotalDeletions:    s.Pair.Stats.TotalDeletions,
		CommentAdditions:  s.Pair.Stats.CommentAdditions,
		FilesChanged:      s.Pair.Stats.FilesChanged,
		FilesChangedTotal: s.Pair.Stats.FilesChangedTotal,
		TimeDelta:         s.Pair.TimeDelta.Seconds(),
		Indicators:        s.Indicators,
	}
	if s.AdditionVelocity != nil {
		commit.AdditionVelocityMin = s.AdditionVelocity.LOCPerMinute
	}
	if s.DeletionVelocity != nil {
		commit.DeletionVelocityMin = s.DeletionVelocity.LOCPerMinute
	}
	return commit
}
