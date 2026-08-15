package service

import "testing"

func TestCloneElementIDs_DoesNotShareBackingArray(t *testing.T) {
	orig := []string{"wall-1", "slab-2"}
	cloned := CloneElementIDs(orig)
	cloned[0] = "changed"
	if orig[0] != "wall-1" {
		t.Fatalf("orig[0]=%q, want wall-1 (clone must copy)", orig[0])
	}
}
