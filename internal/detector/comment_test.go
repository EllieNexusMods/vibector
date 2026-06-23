package detector

import (
	"strings"
	"testing"
	"time"

	"github.com/anisimov-anthony/vibector/internal/git"
)

func TestDetector_CommentDensity(t *testing.T) {
	pair := func(adds, comments int64) *git.CommitPair {
		return &git.CommitPair{
			Previous:  &git.Commit{Hash: "p"},
			Current:   &git.Commit{Hash: "c", Timestamp: time.Now()},
			TimeDelta: 10 * time.Minute,
			Stats:     &git.DiffStats{Additions: adds, CommentAdditions: comments},
		}
	}

	hasCommentIndicator := func(c *IndicatedCommit) bool {
		for _, ind := range c.Indicators {
			if strings.HasPrefix(ind, "High comment density") {
				return true
			}
		}
		return false
	}

	t.Run("flags high comment density", func(t *testing.T) {
		d, _ := New(&Thresholds{CommentRatioThreshold: 0.5})
		res := d.DetectIndicators([]*git.CommitPair{pair(20, 15)}, nil) // 75%
		if len(res) != 1 || !hasCommentIndicator(res[0]) {
			t.Fatalf("want a comment-density indicator, got %+v", res)
		}
	})

	t.Run("ignores when below threshold", func(t *testing.T) {
		d, _ := New(&Thresholds{CommentRatioThreshold: 0.5})
		res := d.DetectIndicators([]*git.CommitPair{pair(20, 2)}, nil) // 10%
		if len(res) != 0 {
			t.Errorf("got %d indicated, want 0 (10%% < 50%%)", len(res))
		}
	})

	t.Run("ignores tiny commits below the line floor", func(t *testing.T) {
		d, _ := New(&Thresholds{CommentRatioThreshold: 0.5})
		res := d.DetectIndicators([]*git.CommitPair{pair(5, 5)}, nil) // 100% but only 5 lines
		if len(res) != 0 {
			t.Errorf("got %d indicated, want 0 (below %d-line floor)", len(res), minCommentDensityLines)
		}
	})
}
