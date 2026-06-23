package detector

import (
	"fmt"
	"time"

	"github.com/anisimov-anthony/vibector/internal/git"
	"github.com/anisimov-anthony/vibector/internal/metrics"
)

// IndicatedCommit is a commit that matched one or more AI-assistance indicators.
// The indicators are neutral signals (size, velocity, cadence, comment density), not a
// judgement — AI-assisted development is expected and fine.
type IndicatedCommit struct {
	Pair             *git.CommitPair
	AdditionVelocity *metrics.VelocityMetrics
	DeletionVelocity *metrics.VelocityMetrics
	Indicators       []string
}

type Detector struct {
	thresholds *Thresholds
}

func New(thresholds *Thresholds) (*Detector, error) {
	if err := thresholds.Validate(); err != nil {
		return nil, fmt.Errorf("invalid thresholds: %w", err)
	}

	return &Detector{
		thresholds: thresholds,
	}, nil
}

// DetectIndicators evaluates each commit pair against the configured indicators and
// returns those that matched at least one. Indicators are neutral, descriptive signals.
func (d *Detector) DetectIndicators(pairs []*git.CommitPair, repoStats *metrics.RepositoryStats) []*IndicatedCommit {
	if pairs == nil {
		return []*IndicatedCommit{}
	}

	indicated := make([]*IndicatedCommit, 0)

	for _, pair := range pairs {
		if pair.Stats.Additions == 0 && pair.Stats.Deletions == 0 {
			continue
		}

		indicators := make([]string, 0)

		var additionVelocity, deletionVelocity *metrics.VelocityMetrics
		if d.thresholds.MaxAdditionsPerMin > 0 || d.thresholds.MaxDeletionsPerMin > 0 {
			var err error
			additionVelocity, err = metrics.CalculateVelocity(pair.Stats.Additions, pair.TimeDelta)
			if err != nil {
				continue
			}
			deletionVelocity, err = metrics.CalculateVelocity(pair.Stats.Deletions, pair.TimeDelta)
			if err != nil {
				continue
			}
		}

		if d.thresholds.MinTimeDeltaSeconds > 0 {
			if pair.TimeDelta.Seconds() < float64(d.thresholds.MinTimeDeltaSeconds) {
				indicators = append(indicators, fmt.Sprintf(
					"Short time between commits: %.1f seconds (threshold: %d seconds)",
					pair.TimeDelta.Seconds(),
					d.thresholds.MinTimeDeltaSeconds,
				))
			}
		}

		if d.thresholds.SuspiciousAdditions > 0 {
			if pair.Stats.Additions > d.thresholds.SuspiciousAdditions {
				indicators = append(indicators, fmt.Sprintf(
					"Large commit size: %d additions (threshold: %d lines)",
					pair.Stats.Additions,
					d.thresholds.SuspiciousAdditions,
				))
			}
		}

		if d.thresholds.SuspiciousDeletions > 0 {
			if pair.Stats.Deletions > d.thresholds.SuspiciousDeletions {
				indicators = append(indicators, fmt.Sprintf(
					"Large commit size: %d deletions (threshold: %d lines)",
					pair.Stats.Deletions,
					d.thresholds.SuspiciousDeletions,
				))
			}
		}

		if d.thresholds.MaxAdditionsPerMin > 0 && additionVelocity != nil {
			if additionVelocity.LOCPerMinute > d.thresholds.MaxAdditionsPerMin {
				indicators = append(indicators, fmt.Sprintf(
					"High addition velocity: %.1f additions/min (threshold: %.1f additions/min)",
					additionVelocity.LOCPerMinute,
					d.thresholds.MaxAdditionsPerMin,
				))
			}
		}

		if d.thresholds.MaxDeletionsPerMin > 0 && deletionVelocity != nil {
			if deletionVelocity.LOCPerMinute > d.thresholds.MaxDeletionsPerMin {
				indicators = append(indicators, fmt.Sprintf(
					"High deletion velocity: %.1f deletions/min (threshold: %.1f deletions/min)",
					deletionVelocity.LOCPerMinute,
					d.thresholds.MaxDeletionsPerMin,
				))
			}
		}

		if ind := commentDensityIndicator(d.thresholds.CommentRatioThreshold, pair.Stats); ind != "" {
			indicators = append(indicators, ind)
		}

		if len(indicators) > 0 {
			indicated = append(indicated, &IndicatedCommit{
				Pair:             pair,
				AdditionVelocity: additionVelocity,
				DeletionVelocity: deletionVelocity,
				Indicators:       indicators,
			})
		}
	}

	return indicated
}

// minCommentDensityLines is the floor of added lines below which comment density is not
// evaluated, so a tiny comment-only tweak does not register as an indicator.
const minCommentDensityLines = 10

// commentDensityIndicator returns an indicator string when the share of added lines that
// are comments exceeds threshold (a fraction in 0..1), else "". AI-assisted code often
// carries an unusually high proportion of explanatory comments and docstrings.
func commentDensityIndicator(threshold float64, stats *git.DiffStats) string {
	if threshold <= 0 || stats.Additions < minCommentDensityLines {
		return ""
	}
	ratio := float64(stats.CommentAdditions) / float64(stats.Additions)
	if ratio <= threshold {
		return ""
	}
	return fmt.Sprintf(
		"High comment density: %.0f%% of added lines are comments (threshold: %.0f%%)",
		ratio*100, threshold*100,
	)
}

func FormatTimeDelta(d time.Duration) string {
	minutes := d.Minutes()
	if minutes < 1 {
		return fmt.Sprintf("%.2f minutes", minutes)
	}
	return fmt.Sprintf("%.1f minutes", minutes)
}
