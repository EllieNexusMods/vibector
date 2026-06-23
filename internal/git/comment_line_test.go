package git

import "testing"

func TestIsCommentLine(t *testing.T) {
	cases := []struct {
		line, path string
		want       bool
	}{
		{"// go comment", "main.go", true},
		{"  # ruby comment", "app.rb", true},
		{"  # yaml comment", "config.yml", true},
		{"/* block start", "main.go", true},
		{" * continuation", "main.go", true},
		{"*/", "main.go", true},
		{"-- sql comment", "query.sql", true},
		{"<!-- html comment", "index.html", true},
		{`"""docstring`, "x.py", true},
		{"code := 1", "main.go", false},
		{"x * y", "main.go", false},
		{"", "main.go", false},

		// Prose/markup: headings and bullets are NOT comments; only <!-- --> is.
		{"# Heading", "README.md", false},
		{"## Section", "CHANGELOG.md", false},
		{"- bullet", "README.md", false},
		{"<!-- a real comment", "README.md", true},
	}
	for _, tt := range cases {
		if got := isCommentLine(tt.line, tt.path); got != tt.want {
			t.Errorf("isCommentLine(%q, %q) = %v, want %v", tt.line, tt.path, got, tt.want)
		}
	}
}
