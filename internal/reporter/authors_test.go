package reporter

import (
	"testing"

	"github.com/anisimov-anthony/vibector/internal/detector"
	"github.com/anisimov-anthony/vibector/internal/git"
	"github.com/anisimov-anthony/vibector/internal/metrics"
)

func TestGroupByAuthor(t *testing.T) {
	susp := func(email string, adds, dels int64, reasons ...string) *detector.IndicatedCommit {
		return &detector.IndicatedCommit{
			Pair: &git.CommitPair{
				Current: &git.Commit{Email: email, Author: email},
				Stats:   &git.DiffStats{Additions: adds, Deletions: dels},
			},
			Indicators: reasons,
		}
	}

	data := &ReportData{
		Indicated: []*detector.IndicatedCommit{
			susp("bob@x.com", 10, 0, "Suspicious commit size: x"),
			susp("alice@x.com", 100, 0, "Suspicious commit size: x"),
			susp("alice@x.com", 5, 0, "Addition velocity too high: x"),
		},
		Stats: &metrics.RepositoryStats{
			Authors: map[string]*metrics.AuthorStats{
				"alice@x.com": {Name: "Alice", Email: "alice@x.com", CommitCount: 9},
				"bob@x.com":   {Name: "Bob", Email: "bob@x.com", CommitCount: 3},
				"carol@x.com": {Name: "Carol", Email: "carol@x.com", CommitCount: 7}, // no suspicious commits
			},
		},
	}

	got := GroupByAuthor(data)

	// All authors appear, including Carol with zero suspicious commits.
	if len(got) != 3 {
		t.Fatalf("len(got) = %d, want 3", len(got))
	}
	// Ranking: Alice (2 suspicious) > Bob (1) > Carol (0).
	if got[0].Email != "alice@x.com" || got[0].IndicatedCount != 2 {
		t.Errorf("rank0 = %s (%d suspicious), want alice (2)", got[0].Email, got[0].IndicatedCount)
	}
	if got[1].Email != "bob@x.com" {
		t.Errorf("rank1 = %s, want bob", got[1].Email)
	}
	if got[2].Email != "carol@x.com" || got[2].IndicatedCount != 0 {
		t.Errorf("rank2 = %s (%d), want carol (0)", got[2].Email, got[2].IndicatedCount)
	}
	// Display name and commit count come from stats; reasons are tallied by category.
	if got[0].Name != "Alice" || got[0].Stats.CommitCount != 9 {
		t.Errorf("alice merged stats wrong: name=%q commits=%d", got[0].Name, got[0].Stats.CommitCount)
	}
	if got[0].IndicatorCounts["Suspicious commit size"] != 1 || got[0].IndicatorCounts["Addition velocity too high"] != 1 {
		t.Errorf("alice IndicatorCounts = %v, want one of each", got[0].IndicatorCounts)
	}
}
