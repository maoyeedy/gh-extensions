package tui

import (
	"strings"
	"testing"
	"time"
)

func TestRenderFooterLockedLayouts(t *testing.T) {
	t.Parallel()

	now := fixedTestNow()

	tests := []struct {
		name         string
		active       pane
		fullscreen   bool
		searchActive bool
		selected     map[string]struct{}
		width        int
		want         string
	}{
		{
			name:   "list default 100 cols",
			active: paneList,
			width:  100,
			want:   "/ search  ctrl+y copy  ctrl+d delete  f filter  e edit  o open                   ? help  ctrl+q quit",
		},
		{
			name:     "list with selection 100 cols",
			active:   paneList,
			selected: map[string]struct{}{"g1": {}},
			width:    100,
			want:     "/ search  ctrl+y copy  ctrl+d delete  esc clear                                  ? help  ctrl+q quit",
		},
		{
			name:   "right pane 100 cols",
			active: paneDetail,
			width:  100,
			want:   "/ search  ctrl+y copy  ctrl+d delete  f filter  e edit  o open                   ? help  ctrl+q quit",
		},
		{
			name:       "fullscreen 100 cols",
			active:     paneDetail,
			fullscreen: true,
			width:      100,
			want:       "/ search  ctrl+y copy  ctrl+d delete  f filter  e edit  o open                   ? help  ctrl+q quit",
		},
		{
			name:         "search active 39 cols",
			active:       paneList,
			searchActive: true,
			width:        39,
			want:         "esc clear  enter done  up/down navigate",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := stripANSI(renderFooter(
				tc.active,
				tc.fullscreen,
				tc.searchActive,
				tc.selected,
				"",
				false,
				time.Time{},
				now,
				tc.width,
			))
			if got != tc.want {
				t.Fatalf("footer mismatch:\ngot:  %q (len=%d)\nwant: %q (len=%d)",
					got, len(got), tc.want, len(tc.want))
			}
			if !tc.searchActive && strings.Contains(got, "enter") {
				t.Fatalf("footer must never hint enter outside search: %q", got)
			}
			if strings.Contains(got, "ctrl+r") {
				t.Fatalf("footer must never hint ctrl+r: %q", got)
			}
		})
	}
}

func TestRenderFooterNarrowDropsRightOfLeftZone(t *testing.T) {
	t.Parallel()

	got := stripANSI(renderFooter(
		paneDetail,
		false,
		false,
		nil,
		"",
		false,
		time.Time{},
		fixedTestNow(),
		50,
	))
	if !strings.HasSuffix(got, "? help  ctrl+q quit") {
		t.Fatalf("expected pinned right zone at 50 cols, got %q", got)
	}
	if strings.Contains(got, "esc back") {
		t.Fatalf("footer must never hint esc back, got %q", got)
	}
	if strings.Contains(got, "o open") {
		t.Fatalf("expected rightmost left-zone hints dropped at 50 cols, got %q", got)
	}
	if !strings.Contains(got, "/ search") {
		t.Fatalf("expected leftmost global hint retained at 50 cols, got %q", got)
	}
}
