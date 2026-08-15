package service

import "testing"

func TestAABBIntersects_TouchingBoxesStillIntersect(t *testing.T) {
	cs := &CollisionService{}
	minA := [3]float64{0, 0, 0}
	maxA := [3]float64{1, 1, 1}
	minB := [3]float64{1, 0, 0}
	maxB := [3]float64{2, 1, 1}
	if !cs.aabbIntersects(minA, maxA, minB, maxB) {
		t.Fatalf("boxes sharing x=1 face should intersect")
	}
}

func TestAABBDistance_UsesEuclideanNotSquared(t *testing.T) {
	cs := &CollisionService{}
	minA := [3]float64{0, 0, 0}
	maxA := [3]float64{1, 1, 1}
	minB := [3]float64{3, 0, 0}
	maxB := [3]float64{4, 1, 1}
	got := cs.aabbDistance(minA, maxA, minB, maxB)
	if got < 1.9 || got > 2.1 {
		t.Fatalf("aabbDistance=%v, want 2", got)
	}
}
