package tui

import (
	"errors"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-stars/internal/domain"
)

// TestStaleListsLoadedIgnoredAfterRefresh: a response from an older list load
// cannot overwrite a newer one.
func TestStaleListsLoadedIgnoredAfterRefresh(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModel(t, svc)
	oldGen := m.listsGen

	next, _ := m.Update(ctrlKey('r'))
	m = next.(model)
	if m.listsGen == oldGen {
		t.Fatal("refresh should advance the lists generation")
	}
	stale := []domain.StarList{{ID: "UL_old", Name: "Old"}}
	m = updateWithMsg(m, listsLoadedMsg{lists: stale, gen: oldGen})
	if len(m.lists) != 0 {
		t.Fatalf("stale lists response populated %v, want ignored", m.lists)
	}
	if !m.listsLoading {
		t.Error("stale lists response ended the new load")
	}

	fresh := []domain.StarList{{ID: "UL_new", Name: "New"}}
	m = updateWithMsg(m, listsLoadedMsg{lists: fresh, gen: m.listsGen})
	if len(m.lists) != 1 || m.lists[0].ID != "UL_new" {
		t.Fatalf("fresh response lists = %v, want UL_new", m.lists)
	}
	// An even older response arriving last still cannot replace the fresh one.
	m = updateWithMsg(m, listsLoadedMsg{lists: stale, gen: oldGen})
	if len(m.lists) != 1 || m.lists[0].ID != "UL_new" {
		t.Fatalf("late stale response replaced lists: %v", m.lists)
	}
}

// TestStaleErrIgnoredAfterGoodRefresh: an error from an old list load cannot
// end or poison a newer refresh.
func TestStaleErrIgnoredAfterGoodRefresh(t *testing.T) {
	t.Parallel()
	svc := threeListsSvc()
	m := newLoadedModel(t, svc)
	oldGen := m.listsGen

	next, _ := m.Update(ctrlKey('r'))
	m = next.(model)
	m = updateWithMsg(m, listsLoadedMsg{lists: svc.lists, gen: m.listsGen})
	if m.err != nil || m.listsLoading {
		t.Fatalf("good refresh: err=%v loading=%v", m.err, m.listsLoading)
	}

	m = updateWithMsg(m, errMsg{err: errors.New("stale offline"), gen: oldGen})
	if m.err != nil {
		t.Fatalf("stale error surfaced after good refresh: %v", m.err)
	}

	// An error for the current generation still reports.
	sentinel := errors.New("current offline")
	m = updateWithMsg(m, errMsg{err: sentinel, gen: m.listsGen})
	if !errors.Is(m.err, sentinel) {
		t.Fatalf("current error = %v, want %v", m.err, sentinel)
	}
	if m.listsLoading {
		t.Error("current error should end the list load")
	}
}

// TestOlderLoadMessageFromInitIgnoredAfterRefresh drives the actual command
// captured before refresh to prove its result is numbered.
func TestOlderLoadMessageFromInitIgnoredAfterRefresh(t *testing.T) {
	t.Parallel()
	svc := &fakeService{lists: []domain.StarList{{ID: "UL_old", Name: "Old"}}}
	m := newTestModel(svc)
	oldMsgs := executeBatch(loadListsCmd(m.ctx, svc, m.listsGen))

	next, _ := m.Update(ctrlKey('r'))
	m = next.(model)
	for _, msg := range oldMsgs {
		if _, ok := msg.(listsLoadedMsg); ok {
			m = updateWithMsg(m, msg)
		}
	}
	if len(m.lists) != 0 {
		t.Fatalf("old load command replaced newer refresh: %v", m.lists)
	}
}
