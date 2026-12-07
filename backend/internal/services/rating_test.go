package services

import "testing"

func TestIsValidScore(t *testing.T) {
	valid := []float64{0.1, 0.2, 1.0, 2.5, 4.9, 5.0}
	for _, s := range valid {
		if !IsValidScore(s) {
			t.Errorf("expected score %v to be valid", s)
		}
	}

	invalid := []float64{0.0, -0.1, 5.1, 3.75, 4.12}
	for _, s := range invalid {
		if IsValidScore(s) {
			t.Errorf("expected score %v to be invalid", s)
		}
	}
}
