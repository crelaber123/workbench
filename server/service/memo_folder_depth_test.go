package service

import "testing"

func TestFolderDepthAndMoveLimit(t *testing.T) {
	// root A(1) -> B(2) -> C(3)
	rows := []folderLink{
		{ID: 1, ParentID: 0},
		{ID: 2, ParentID: 1},
		{ID: 3, ParentID: 2},
		{ID: 4, ParentID: 0}, // sibling root D
	}
	if got := folderDepthOf(rows, 1); got != 1 {
		t.Fatalf("depth A: got %d", got)
	}
	if got := folderDepthOf(rows, 3); got != 3 {
		t.Fatalf("depth C: got %d", got)
	}
	if got := folderCreateDepth(rows, 3); got != 4 {
		t.Fatalf("create under C: got %d", got)
	}
	if folderCreateDepth(rows, 2) > MaxMemoFolderDepth {
		t.Fatal("create under B should be allowed (depth 3)")
	}
	if !folderMoveExceedsMax(rows, 1, 4, MaxMemoFolderDepth) {
		// A has height 3; under D (depth1) => depths 2,3,4
		t.Fatal("moving A under D should exceed max")
	}
	if folderMoveExceedsMax(rows, 3, 4, MaxMemoFolderDepth) {
		// C leaf under D => depth 2, ok
		t.Fatal("moving C under D should be ok")
	}
	if folderSubtreeHeight(rows, 1) != 3 {
		t.Fatalf("subtree height A: %d", folderSubtreeHeight(rows, 1))
	}
}
