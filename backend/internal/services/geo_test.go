package services

import "testing"

func TestHaversineKm(t *testing.T) {
	// Tashkent Amir Temur Square to Chilonzor (~7.3 km)
	d := HaversineKm(41.311081, 69.279737, 41.2753, 69.2036)
	if d < 6.5 || d > 8.5 {
		t.Fatalf("unexpected distance: %v km", d)
	}
	if zero := HaversineKm(41.3, 69.2, 41.3, 69.2); zero != 0 {
		t.Fatalf("expected 0 km for identical points, got %v", zero)
	}
}

func TestBoundingBox(t *testing.T) {
	b := BoundingBox(41.311, 69.279, 5.0)
	if b.MinLat >= 41.311 || b.MaxLat <= 41.311 {
		t.Fatalf("invalid lat bounds: %+v", b)
	}
	if b.MinLng >= 69.279 || b.MaxLng <= 69.279 {
		t.Fatalf("invalid lng bounds: %+v", b)
	}
}
