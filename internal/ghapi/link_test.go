package ghapi

import "testing"

func TestParseNextLink(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		header string
		want   string
	}{
		{"empty", "", ""},
		{
			"next and last",
			`<https://api.github.com/user/repos?page=2>; rel="next", <https://api.github.com/user/repos?page=5>; rel="last"`,
			"https://api.github.com/user/repos?page=2",
		},
		{
			"single-quoted rel",
			`<https://api.github.com/gists?page=3>; rel='next'`,
			"https://api.github.com/gists?page=3",
		},
		{
			"prev only",
			`<https://api.github.com/gists?page=1>; rel="prev"`,
			"",
		},
		{
			"malformed target",
			`https://api.github.com/gists?page=2; rel="next"`,
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ParseNextLink(tt.header); got != tt.want {
				t.Fatalf("ParseNextLink(%q) = %q, want %q", tt.header, got, tt.want)
			}
		})
	}
}
