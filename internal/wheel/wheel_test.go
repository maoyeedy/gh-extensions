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

func TestStep(t *testing.T) {
	cases := []struct {
		name       string
		wheelLines int
		bodyHeight int
		want       int
	}{
		{"fixed lines", 3, 20, 3},
		{"page scroll", Page, 20, 19},
		{"page scroll tiny pane clamped", Page, 1, 1},
		{"zero wheel lines clamped", 0, 20, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Step(tc.wheelLines, tc.bodyHeight); got != tc.want {
				t.Fatalf("Step(%d, %d) = %d, want %d", tc.wheelLines, tc.bodyHeight, got, tc.want)
			}
		})
	}
}
