package reporter

import (
	"sort"
	"strings"

	"github.com/anisimov-anthony/vibector/internal/detector"
	"github.com/anisimov-anthony/vibector/internal/metrics"
)

// AuthorReport is the per-author view that drives both report formats. It merges the
// repository-wide per-author statistics (keyed by email) with that author's indicated
// commits, so a reader can scan the output top-down by person.
type AuthorReport struct {
	Email            string
	Name             string
	Stats            *metrics.AuthorStats // may be nil if the author had no paired commits
	IndicatedCount   int
	IndicatorCounts  map[string]int // indicator category -> count (a commit may contribute several)
	IndicatedCommits []*detector.IndicatedCommit
}

// indicatedLOC is the total filtered additions+deletions across this author's indicated
// commits, used as the secondary ranking key.
func (a *AuthorReport) indicatedLOC() int64 {
	var total int64
	for _, s := range a.IndicatedCommits {
		total += s.Pair.Stats.Additions + s.Pair.Stats.Deletions
	}
	return total
}

// indicatorCategory reduces a full indicator string ("Short time between commits: 12.0
// seconds ...") to its category prefix ("Short time between commits").
func indicatorCategory(indicator string) string {
	return strings.TrimSpace(strings.SplitN(indicator, ":", 2)[0])
}

// GroupByAuthor builds the author-centric view from a ReportData. Every author that has
// statistics OR at least one indicated commit appears. The slice is ranked by indicated
// commit count (desc), then total indicated LOC (desc), then email (asc) for stable output.
func GroupByAuthor(data *ReportData) []*AuthorReport {
	reports := make(map[string]*AuthorReport)

	get := func(email, name string) *AuthorReport {
		r, ok := reports[email]
		if !ok {
			r = &AuthorReport{Email: email, Name: name, IndicatorCounts: make(map[string]int)}
			reports[email] = r
		}
		return r
	}

	// Seed from repository statistics so authors with no indicators still appear.
	if data.Stats != nil {
		for email, as := range data.Stats.Authors {
			r := get(email, as.Name)
			r.Stats = as
			if as.Name != "" {
				r.Name = as.Name
			}
		}
	}

	// Fold in indicated commits, grouped by the committing author's email.
	for _, s := range data.Indicated {
		email := s.Pair.Current.Email
		r := get(email, s.Pair.Current.Author)
		r.IndicatedCommits = append(r.IndicatedCommits, s)
		r.IndicatedCount++
		for _, indicator := range s.Indicators {
			r.IndicatorCounts[indicatorCategory(indicator)]++
		}
	}

	ranked := make([]*AuthorReport, 0, len(reports))
	for _, r := range reports {
		ranked = append(ranked, r)
	}
	sort.Slice(ranked, func(i, j int) bool {
		a, b := ranked[i], ranked[j]
		if a.IndicatedCount != b.IndicatedCount {
			return a.IndicatedCount > b.IndicatedCount
		}
		if la, lb := a.indicatedLOC(), b.indicatedLOC(); la != lb {
			return la > lb
		}
		return a.Email < b.Email
	})

	return ranked
}
