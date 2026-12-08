package pk_test

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/ringsaturn/pk"
	"github.com/uber/h3-go/v4"
)

// TestPlacekeyH3RoundTrip checks that every where part, including the ones
// rewritten by the bad-word replacement map, decodes back to the same
// resolution-10 H3 cell it was encoded from.
func TestPlacekeyH3RoundTrip(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	replaced := 0
	for range 200000 {
		lat := r.Float64()*170 - 85
		lng := r.Float64()*360 - 180
		want, err := h3.NewLatLng(lat, lng).Cell(10)
		if err != nil {
			t.Fatal(err)
		}
		key, err := pk.GeoToPlacekey(lat, lng)
		if err != nil {
			t.Fatal(err)
		}
		if strings.ContainsAny(key[strings.Index(key, "@")+1:], "eu") {
			replaced++
		}
		got, err := pk.PlacekeyToH3(key)
		if err != nil {
			t.Fatalf("%v (%v, %v): %v", key, lat, lng, err)
		}
		if *got != want {
			t.Fatalf("%v (%v, %v): want %v got %v", key, lat, lng, want, *got)
		}
	}
	if replaced == 0 {
		t.Fatal("no placekey hit the replacement map; test is not covering it")
	}
	t.Logf("%d placekeys used the replacement map", replaced)
}

func TestPlacekeyToH3InvalidChar(t *testing.T) {
	if _, err := pk.PlacekeyToH3("@5vg-82n-pge"); err == nil {
		t.Fatal("expected error for a replacement char that does not undo to a known pattern")
	}
}
