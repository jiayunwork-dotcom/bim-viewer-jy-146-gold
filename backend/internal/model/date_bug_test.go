package model

import "testing"

func TestParseDateOnly_InvalidReturnsError(t *testing.T) {
	_, err := ParseDateOnly("not-a-date")
	if err == nil {
		t.Fatal("invalid date should return error")
	}
}
