package paging

import "testing"

func TestHasMore(t *testing.T) {
	if !HasMore(ListLimit) {
		t.Fatal("full page should hasMore")
	}
	if HasMore(ListLimit - 1) {
		t.Fatal("partial page should not hasMore")
	}
}
