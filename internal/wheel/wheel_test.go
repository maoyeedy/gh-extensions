package wheel

import "testing"

func TestNormalizeMapsOSValueToStep(t *testing.T) {
	cases := []struct {
		name string
		raw  int
		want int
	}{
		{"configured lines", 6, 6},
		{"one line", 1, 1},
		{"one screen per notch", -1, Page},
		{"zero or unreadable falls back", 0, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalize(tc.raw); got != tc.want {
				t.Fatalf("normalize(%d) = %d, want %d", tc.raw, got, tc.want)
			}
		})
	}
}
