package radio

import (
	"slices"
	"testing"
)

func newSampleStore(t *testing.T) *SampleStore {
	t.Helper()

	store, err := NewSampleStore()
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestSamplePlaces(t *testing.T) {
	places, err := newSampleStore(t).Places(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	want := []Region{{"US-CA", "California"}, {"US-UT", "Utah"}, {"US-WY", "Wyoming"}}
	if len(places) != 1 || places[0].Code != "US" || !slices.Equal(places[0].Regions, want) {
		t.Errorf("got %+v, want the US with %v", places, want)
	}
}

func TestSampleStationsAreOrderedByPopularity(t *testing.T) {
	list, err := newSampleStore(t).Stations(t.Context(), "US", "US-UT")
	if err != nil {
		t.Fatal(err)
	}

	if len(list.Stations) == 0 {
		t.Fatal("Utah has no stations")
	}
	if !slices.IsSortedFunc(list.Stations, func(a, b Station) int { return b.Popularity - a.Popularity }) {
		t.Error("Utah's stations aren't in order of popularity")
	}
}

func TestStationIDs(t *testing.T) {
	// Favorites refer to these, so the way to compute them can't change.
	const directoryID, want = "example-directory-id", "st_sptfnw7sb7z2jcdo"
	if got := stationID(directoryID); got != want {
		t.Errorf("got %s, want %s", got, want)
	}

	seen := map[string]bool{}
	for _, station := range newSampleStore(t).stations {
		if seen[station.ID] {
			t.Errorf("two stations have the ID %s", station.ID)
		}
		seen[station.ID] = true
	}
}
