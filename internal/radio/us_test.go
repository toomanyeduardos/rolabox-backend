package radio

import (
	"slices"
	"testing"
)

func TestUSIsLocal(t *testing.T) {
	const own = "https://a.example/live"
	const rented = "https://streaming.live365.com/a12345"

	tests := []struct {
		name    string
		address string
		want    bool
	}{
		{"X96", own, true},
		{"KUER NPR Utah", own, true},
		{"K-UTE Student Radio", own, true},
		{"103.1 The Wave", own, true},
		{"Star 98 FM", own, true},
		{"KALL radio, ESPN 700", own, true},
		{"News Talk", "https://a.example/manifest/townsquare-kdxufmaac-hlsc3.m3u8", true},
		{"The Range", "https://a.example/KRAN", true},

		{"Chill Beats", own, false},
		{"Elite Radio 21.4", own, false},
		{"Hot 110.1", own, false},
		{"Seeburg 1000", own, false},
		{"Jazz WEST", own, false},
		{"Best of the 1980s", own, false},
		{"West Coast", "https://a.example/west_coast/radio.mp3", false},

		{"107.7 The Rocket", rented, false},
		{"KJBM Just Beautiful Music", rented, false},
		{"KCUT 102.9", rented, true},
		{"KIND-LP", rented, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, reason := usIsLocal(DirectoryStation{Name: tt.name, URL: tt.address})
			if got != tt.want {
				t.Errorf("local = %t because %q, want %t", got, reason, tt.want)
			}
		})
	}
}

func TestUSStates(t *testing.T) {
	if len(usStates) != 51 {
		t.Errorf("there are %d, want the 50 states and the District of Columbia", len(usStates))
	}
	if code, ok := usState(DirectoryStation{State: " utah "}); !ok || code != "US-UT" {
		t.Errorf("got %q, %t, want US-UT", code, ok)
	}
}

// These are stations that anyone in Utah would look for.
func TestUtahHasItsWellKnownStations(t *testing.T) {
	stations, _ := Clean(US(), readSample(t))

	for _, want := range []string{"X96", "KSL Newsradio", "KUER NPR Utah", "KRCL"} {
		if !slices.ContainsFunc(stations, func(s Station) bool { return s.Region == "US-UT" && s.Name == want }) {
			t.Errorf("%s isn't in Utah's list", want)
		}
	}
}

func TestNoStationIsInAListTwice(t *testing.T) {
	stations, _ := Clean(US(), readSample(t))

	seen := map[string]bool{}
	for _, station := range stations {
		for _, key := range []string{station.Region + station.Name, station.Region + addressKey(station.StreamURL)} {
			if seen[key] {
				t.Errorf("%s is in the list of %s twice", station.Name, station.Region)
			}
			seen[key] = true
		}
	}
}
