package games

import "testing"

func TestResolveGameOrder(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"aggregated_rating.desc", "aggregated_rating DESC"},
		{"rating.asc", "rating ASC"},
		{"NAME.DESC", "name DESC"},
		{"first_release_date.desc", "first_release_date DESC"},
		{"id.asc", "id ASC"},
		{"id.desc; DROP TABLE games;--", "id ASC"},
		{"(SELECT 1)", "id ASC"},
		{"", "id ASC"},
	}

	for _, tc := range tests {
		if got := ResolveGameOrder(tc.input); got != tc.want {
			t.Errorf("ResolveGameOrder(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
