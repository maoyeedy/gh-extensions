package githubapi

import (
	"context"
	"errors"
	"slices"
	"testing"
)

type pagerPage struct {
	nodes []string
	pi    pageInfo
	err   error
}

type pagerCall struct {
	cursor any
	first  int
}

func ptrStr(s string) *string { return &s }

func TestPager(t *testing.T) {
	t.Parallel()

	boom := errors.New("page error")

	tests := []struct {
		name         string
		pageSize     int
		limit        int
		cancelBefore bool
		cancelAfter  int // 1-based fetch call after which ctx is canceled (0 = never)
		pages        []pagerPage
		want         []string
		wantCalls    []pagerCall
		wantErr      error
	}{
		{
			name:     "empty single page",
			pageSize: 10,
			pages:    []pagerPage{{nodes: nil, pi: pageInfo{HasNextPage: false}}},
			want:     []string{},
			wantCalls: []pagerCall{
				{cursor: nil, first: 10},
			},
		},
		{
			name:     "multi-page threads cursor",
			pageSize: 2,
			pages: []pagerPage{
				{
					nodes: []string{"a", "b"},
					pi:    pageInfo{HasNextPage: true, EndCursor: ptrStr("c1")},
				},
				{nodes: []string{"c"}, pi: pageInfo{HasNextPage: false}},
			},
			want: []string{"a", "b", "c"},
			wantCalls: []pagerCall{
				{cursor: nil, first: 2},
				{cursor: "c1", first: 2},
			},
		},
		{
			name:     "exact multiple of pageSize stops on HasNextPage false",
			pageSize: 4,
			pages: []pagerPage{
				{
					nodes: []string{"a", "b", "c", "d"},
					pi:    pageInfo{HasNextPage: true, EndCursor: ptrStr("c1")},
				},
				{nodes: []string{"e", "f", "g", "h"}, pi: pageInfo{HasNextPage: false}},
			},
			want: []string{"a", "b", "c", "d", "e", "f", "g", "h"},
			wantCalls: []pagerCall{
				{cursor: nil, first: 4},
				{cursor: "c1", first: 4},
			},
		},
		{
			name:     "limit smaller than pageSize narrows first request",
			pageSize: 10,
			limit:    3,
			pages: []pagerPage{
				{
					nodes: []string{"a", "b", "c"},
					pi:    pageInfo{HasNextPage: true, EndCursor: ptrStr("c1")},
				},
			},
			want: []string{"a", "b", "c"},
			wantCalls: []pagerCall{
				{cursor: nil, first: 3},
			},
		},
		{
			name:     "limit spanning multiple pages narrows final request",
			pageSize: 3,
			limit:    5,
			pages: []pagerPage{
				{
					nodes: []string{"a", "b", "c"},
					pi:    pageInfo{HasNextPage: true, EndCursor: ptrStr("c1")},
				},
				{
					nodes: []string{"d", "e"},
					pi:    pageInfo{HasNextPage: true, EndCursor: ptrStr("c2")},
				},
			},
			want: []string{"a", "b", "c", "d", "e"},
			wantCalls: []pagerCall{
				{cursor: nil, first: 3},
				{cursor: "c1", first: 2},
			},
		},
		{
			name:     "server returns more than limit slices and stops",
			pageSize: 5,
			limit:    2,
			pages: []pagerPage{
				{
					nodes: []string{"a", "b", "c", "d"},
					pi:    pageInfo{HasNextPage: true, EndCursor: ptrStr("c1")},
				},
			},
			want: []string{"a", "b"},
			wantCalls: []pagerCall{
				{cursor: nil, first: 2},
			},
		},
		{
			name:     "error on later page returns nil slice",
			pageSize: 2,
			pages: []pagerPage{
				{
					nodes: []string{"a", "b"},
					pi:    pageInfo{HasNextPage: true, EndCursor: ptrStr("c1")},
				},
				{err: boom},
			},
			wantErr: boom,
			wantCalls: []pagerCall{
				{cursor: nil, first: 2},
				{cursor: "c1", first: 2},
			},
		},
		{
			name:         "canceled context before first page",
			pageSize:     10,
			cancelBefore: true,
			wantErr:      context.Canceled,
		},
		{
			name:        "canceled context between pages",
			pageSize:    2,
			cancelAfter: 1,
			pages: []pagerPage{
				{
					nodes: []string{"a", "b"},
					pi:    pageInfo{HasNextPage: true, EndCursor: ptrStr("c1")},
				},
			},
			wantErr: context.Canceled,
			wantCalls: []pagerCall{
				{cursor: nil, first: 2},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.cancelBefore {
				cancel()
			}

			var calls []pagerCall
			idx := 0
			got, err := Pager(
				ctx,
				tt.pageSize,
				tt.limit,
				func(endCursor any, first int) ([]string, pageInfo, error) {
					calls = append(calls, pagerCall{cursor: endCursor, first: first})
					p := tt.pages[idx]
					idx++
					if tt.cancelAfter > 0 && idx == tt.cancelAfter {
						cancel()
					}
					return p.nodes, p.pi, p.err
				},
			)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Pager error = %v, want %v", err, tt.wantErr)
				}
				if got != nil {
					t.Fatalf("Pager result on error = %v, want nil", got)
				}
			} else {
				if err != nil {
					t.Fatalf("Pager unexpected error: %v", err)
				}
				if !slices.Equal(got, tt.want) {
					t.Fatalf("Pager() = %v, want %v", got, tt.want)
				}
			}

			if !slices.Equal(calls, tt.wantCalls) {
				t.Fatalf("Pager calls = %+v, want %+v", calls, tt.wantCalls)
			}
		})
	}
}

func TestPageFirst(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		pageSize int
		limit    int
		current  int
		want     int
	}{
		{name: "remaining zero clamps to 1", pageSize: 100, limit: 10, current: 10, want: 1},
		{name: "remaining negative clamps to 1", pageSize: 100, limit: 10, current: 15, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := pageFirst(tt.pageSize, tt.limit, tt.current); got != tt.want {
				t.Fatalf(
					"pageFirst(%d, %d, %d) = %d, want %d",
					tt.pageSize,
					tt.limit,
					tt.current,
					got,
					tt.want,
				)
			}
		})
	}
}
