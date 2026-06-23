package reporter

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/anisimov-anthony/vibector/internal/detector"
)

type TextReporter struct{}

func (r *TextReporter) Generate(data *ReportData) (string, error) {
	var sb strings.Builder

	sb.WriteString("----------------------------------------------\n")
	sb.WriteString("|            VIBECTOR ANALYSIS REPORT        |\n")
	sb.WriteString("----------------------------------------------\n\n")

	if data.Window != nil {
		sb.WriteString(fmt.Sprintf("Analysis Window:       last %s (commits since %s)\n\n",
			data.Window.Spec, data.Window.Since.Format(time.RFC3339)))
	}

	sb.WriteString("REPOSITORY STATISTICS\n")
	sb.WriteString("---------------------\n")
	sb.WriteString(fmt.Sprintf("Total Commits:         %d\n", data.Stats.TotalCommits))
	sb.WriteString(fmt.Sprintf("Commit Pairs:          %d\n", data.Stats.TotalCommitPairs))
	sb.WriteString(fmt.Sprintf("Unique Authors:        %d\n", data.Stats.UniqueAuthors))
	sb.WriteString(fmt.Sprintf("Time Span:             %s\n\n", formatDuration(data.Stats.TimeSpan)))

	sb.WriteString("Lines of Code (Filtered - Used for Detection):\n")
	sb.WriteString(fmt.Sprintf("  Additions:           %d lines\n", data.Stats.TotalLOCAdded))
	sb.WriteString(fmt.Sprintf("  Deletions:           %d lines\n\n", data.Stats.TotalLOCDeleted))

	sb.WriteString("Lines of Code (Total - Including Excluded Files):\n")
	sb.WriteString(fmt.Sprintf("  Additions:           %d lines\n", data.Stats.UnfilteredLOCAdded))
	sb.WriteString(fmt.Sprintf("  Deletions:           %d lines\n\n", data.Stats.UnfilteredLOCDeleted))

	sb.WriteString("VELOCITY STATISTICS\n")
	sb.WriteString("-------------------\n")
	sb.WriteString(fmt.Sprintf("Average Velocity:   %.2f LOC/min\n", data.Stats.AverageVelocity))
	sb.WriteString(fmt.Sprintf("Median Velocity:    %.2f LOC/min\n\n", data.Stats.MedianVelocity))

	if data.Stats.VelocityPercentile != nil {
		sb.WriteString("Velocity Percentiles:\n")
		sb.WriteString(fmt.Sprintf("  50th:   %.2f LOC/min\n", data.Stats.VelocityPercentile.P50))
		sb.WriteString(fmt.Sprintf("  75th:   %.2f LOC/min\n", data.Stats.VelocityPercentile.P75))
		sb.WriteString(fmt.Sprintf("  90th:   %.2f LOC/min\n", data.Stats.VelocityPercentile.P90))
		sb.WriteString(fmt.Sprintf("  95th:   %.2f LOC/min\n", data.Stats.VelocityPercentile.P95))
		sb.WriteString(fmt.Sprintf("  99th:   %.2f LOC/min\n\n", data.Stats.VelocityPercentile.P99))
	}

	sb.WriteString("CONFIGURED THRESHOLDS\n")
	sb.WriteString("---------------------\n")
	sb.WriteString(fmt.Sprintf("Large commit additions:   %d lines (0 = disabled)\n", data.Thresholds.SuspiciousAdditions))
	sb.WriteString(fmt.Sprintf("Large commit deletions:   %d lines (0 = disabled)\n", data.Thresholds.SuspiciousDeletions))
	sb.WriteString(fmt.Sprintf("Max additions/min:        %.2f additions/min (0 = disabled)\n", data.Thresholds.MaxAdditionsPerMin))
	sb.WriteString(fmt.Sprintf("Max deletions/min:        %.2f deletions/min (0 = disabled)\n", data.Thresholds.MaxDeletionsPerMin))
	sb.WriteString(fmt.Sprintf("Min time between commits: %d seconds (0 = disabled)\n", data.Thresholds.MinTimeDeltaSeconds))
	sb.WriteString(fmt.Sprintf("Comment density:          %.0f%% of added lines (0 = disabled)\n", data.Thresholds.CommentRatioThreshold*100))
	sb.WriteString("\n")

	authors := GroupByAuthor(data)

	sb.WriteString("AUTHOR SUMMARY (ranked by AI-assistance indicators)\n")
	sb.WriteString("---------------------------------------------------\n")
	if len(authors) == 0 {
		sb.WriteString("No authors analyzed.\n\n")
	} else {
		for _, ar := range authors {
			commitCount, avgVel, maxVel := 0, 0.0, 0.0
			var locAdd, locDel int64
			if ar.Stats != nil {
				commitCount = ar.Stats.CommitCount
				avgVel = ar.Stats.AvgVelocity
				maxVel = ar.Stats.MaxVelocity
				locAdd = ar.Stats.LOCAdded
				locDel = ar.Stats.LOCDeleted
			}
			sb.WriteString(fmt.Sprintf("%s <%s>\n", ar.Name, ar.Email))
			sb.WriteString(fmt.Sprintf("    indicated: %d   commits: %d   +%d/-%d LOC   avg %.2f / max %.2f LOC/min\n",
				ar.IndicatedCount, commitCount, locAdd, locDel, avgVel, maxVel))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("COMMITS WITH AI-ASSISTANCE INDICATORS\n")
	sb.WriteString("-------------------------------------\n")

	if len(data.Indicated) == 0 {
		sb.WriteString("No commits matched the configured indicators.\n")
	} else {
		sb.WriteString(fmt.Sprintf("Found %d indicated commit(s) across %d author(s):\n\n",
			len(data.Indicated), countAuthorsWithIndicators(authors)))

		for _, ar := range authors {
			if ar.IndicatedCount == 0 {
				continue
			}
			sb.WriteString(fmt.Sprintf("=== %s <%s> — %d indicated commit(s) ===\n", ar.Name, ar.Email, ar.IndicatedCount))
			sb.WriteString(fmt.Sprintf("    indicators: %s\n\n", formatIndicatorCounts(ar.IndicatorCounts)))

			for i, s := range ar.IndicatedCommits {
				sb.WriteString(fmt.Sprintf("  [%d] Commit: %s\n", i+1, s.Pair.Current.Hash[:7]))
				sb.WriteString(fmt.Sprintf("      Date:            %s\n", s.Pair.Current.Timestamp.Format(time.RFC3339)))
				sb.WriteString(fmt.Sprintf("      Additions:       %d lines (filtered) / %d lines (total)\n", s.Pair.Stats.Additions, s.Pair.Stats.TotalAdditions))
				sb.WriteString(fmt.Sprintf("      Deletions:       %d lines (filtered) / %d lines (total)\n", s.Pair.Stats.Deletions, s.Pair.Stats.TotalDeletions))
				sb.WriteString(fmt.Sprintf("      Comment lines:   %d of %d added\n", s.Pair.Stats.CommentAdditions, s.Pair.Stats.Additions))
				sb.WriteString(fmt.Sprintf("      Files Changed:   %d (filtered) / %d (total)\n", s.Pair.Stats.FilesChanged, s.Pair.Stats.FilesChangedTotal))
				sb.WriteString(fmt.Sprintf("      Time Delta:      %s (since this author's previous commit)\n", detector.FormatTimeDelta(s.Pair.TimeDelta)))
				if s.AdditionVelocity != nil {
					sb.WriteString(fmt.Sprintf("      Add Velocity:    %.2f additions/min\n", s.AdditionVelocity.LOCPerMinute))
				}
				if s.DeletionVelocity != nil {
					sb.WriteString(fmt.Sprintf("      Del Velocity:    %.2f deletions/min\n", s.DeletionVelocity.LOCPerMinute))
				}
				sb.WriteString(fmt.Sprintf("      Message:         %s\n", truncate(s.Pair.Current.Message, 60)))
				sb.WriteString("      Indicators:\n")
				for _, indicator := range s.Indicators {
					sb.WriteString(fmt.Sprintf("        - %s\n", indicator))
				}
				sb.WriteString("\n")
			}
		}
	}

	return sb.String(), nil
}

func countAuthorsWithIndicators(authors []*AuthorReport) int {
	n := 0
	for _, ar := range authors {
		if ar.IndicatedCount > 0 {
			n++
		}
	}
	return n
}

// formatIndicatorCounts renders an indicator tally deterministically, e.g.
// "Large commit size×3, Short time between commits×1".
func formatIndicatorCounts(counts map[string]int) string {
	if len(counts) == 0 {
		return "none"
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s×%d", k, counts[k]))
	}
	return strings.Join(parts, ", ")
}

func formatDuration(d time.Duration) string {
	minutes := d.Minutes()
	return fmt.Sprintf("%.0f minutes", minutes)
}

func truncate(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\n", " ")

	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
