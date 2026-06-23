package metrics

import (
	"testing"
	"time"

	"github.com/anisimov-anthony/vibector/internal/git"
)

// TestCalculateStats_CanonicalNameByEmail verifies that a single email committing under
// several display names is collapsed to one author, using the most frequent name.
func TestCalculateStats_CanonicalNameByEmail(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	commits := []*git.Commit{
		{Hash: "c3", Author: "Dean", Email: "dean@x.com", Timestamp: base.Add(2 * time.Minute)},
		{Hash: "c2", Author: "Dean Lovett", Email: "dean@x.com", Timestamp: base.Add(time.Minute)},
		{Hash: "c1", Author: "Dean Lovett", Email: "dean@x.com", Timestamp: base},
	}

	stats := CalculateStats(commits, nil)

	a, ok := stats.Authors["dean@x.com"]
	if !ok {
		t.Fatal("author dean@x.com not found")
	}
	if a.Name != "Dean Lovett" {
		t.Errorf("canonical Name = %q, want %q (most frequent)", a.Name, "Dean Lovett")
	}
	if stats.UniqueAuthors != 1 {
		t.Errorf("UniqueAuthors = %d, want 1 (aggregated by email)", stats.UniqueAuthors)
	}
}
