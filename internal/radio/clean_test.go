package radio

import (
	"slices"
	"strings"
	"testing"
)

// working returns a station that passes the rules every country shares.
func working(name, address string) DirectoryStation {
	return DirectoryStation{ID: name, Name: name, URL: address, State: "Utah", LastCheckOK: 1}
}

func names(stations []Station) []string {
	var all []string
	for _, station := range stations {
		all = append(all, station.Name)
	}
	return all
}

// noRegions is a made-up country with one list for the whole country, and rules unlike those of the US.
func noRegions() Country {
	return Country{
		Code: "XX",
		isLocal: func(station DirectoryStation) (bool, string) {
			return strings.HasPrefix(station.Name, "Radio "), "the name's first word"
		},
		identities: func(DirectoryStation) []string { return nil },
	}
}

func TestCleanCountryWithNoRegions(t *testing.T) {
	north := working("Radio North", "https://one.example/live")
	north.State = "A state that isn't in any list"
	south := working("Radio South", "https://two.example/live")
	south.State, south.Clicks = "", 5

	stations, decisions := Clean(noRegions(), []DirectoryStation{north, south, working("KSL 102.7 FM", "https://three.example/live")})

	if want := []string{"Radio South", "Radio North"}; !slices.Equal(names(stations), want) {
		t.Fatalf("kept %q, want %q", names(stations), want)
	}
	for _, station := range stations {
		if station.Country != "XX" || station.Region != "" {
			t.Errorf("%s is in country %q and region %q, want XX and none", station.Name, station.Country, station.Region)
		}
	}
	if len(decisions) != 3 {
		t.Errorf("got %d decisions, want one for each of the 3 stations", len(decisions))
	}
}

func TestCleanDropsWithARule(t *testing.T) {
	broken := working("KAAA 90.1", "https://a.example/live")
	broken.LastCheckOK = 0
	nowhere := working("KAAA 90.1", "https://a.example/live")
	nowhere.State = "Burgenland"

	tests := []struct {
		name    string
		station DirectoryStation
		want    Rule
	}{
		{"kept", working("KAAA 90.1", "https://a.example/live"), ""},
		{"not working", broken, RuleWorking},
		{"no recognizable state", nowhere, RuleRegion},
		{"HTTP", working("KAAA 90.1", "http://a.example/live"), RuleHTTPS},
		{"an address that isn't one", working("KAAA 90.1", "https://"), RuleHTTPS},
		{"web-only", working("Chill Beats", "https://a.example/live"), RuleLocal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, decisions := Clean(US(), []DirectoryStation{tt.station})

			if got := decisions[0]; got.DroppedBy != tt.want || got.Reason == "" {
				t.Errorf("dropped by %q because %q, want %q and a reason", got.DroppedBy, got.Reason, tt.want)
			}
		})
	}
}

func TestCleanMergesDuplicates(t *testing.T) {
	inWyoming := working("KAAA 90.1", "https://a.example/live")
	inWyoming.State = "Wyoming"

	tests := []struct {
		name     string
		stations []DirectoryStation
		want     int
	}{
		{"same address", []DirectoryStation{
			working("The Peak 90.1", "https://a.example/live"), working("Peak 90.1 FM", "https://A.example/live/"),
		}, 1},
		{"same address in another session", []DirectoryStation{
			working("The Peak 90.1", "https://a.example/live?playSessionID=1"), working("Peak 90.1 FM", "https://a.example/live"),
		}, 1},
		{"another stream of the same server", []DirectoryStation{
			working("The Peak 90.1", "https://a.example/live?mount=one"), working("The Hill 95.5", "https://a.example/live?mount=two"),
		}, 2},
		{"same call sign", []DirectoryStation{
			working("KAAA 90.1", "https://a.example/high"), working("90.1 KAAA-FM", "https://b.example/low"),
		}, 1},
		{"an HD channel is another station", []DirectoryStation{
			working("KAAA 90.1", "https://a.example/one"), working("KAAA HD2", "https://a.example/two"),
		}, 2},
		{"same number on a known host", []DirectoryStation{
			working("103.1 The Wave", "https://x.cdnstream1.com/2284_96.aac"), working("Coast 103.1", "https://y.cdnstream.com/2284_48.aac"),
		}, 1},
		{"linked by a third", []DirectoryStation{
			working("90.1 The Peak", "https://a.example/live"), working("KAAA", "https://b.example/live"),
			working("KAAA 90.1", "https://a.example/live"),
		}, 1},
		{"in two states", []DirectoryStation{working("KAAA 90.1", "https://a.example/live"), inWyoming}, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _ := Clean(US(), tt.stations); len(got) != tt.want {
				t.Errorf("kept %q, want %d", names(got), tt.want)
			}
		})
	}
}

func TestCleanKeepsTheMostPopularDuplicate(t *testing.T) {
	quiet := working("KAAA low", "https://a.example/low")
	popular := working("KAAA high", "https://a.example/high")
	popular.Clicks = 9
	// It is more popular still, but a dropped station must not take the place of one that is kept.
	dropped := working("KAAA old", "http://a.example/old")
	dropped.Clicks = 20

	got, _ := Clean(US(), []DirectoryStation{quiet, dropped, popular})

	if want := []string{"KAAA high"}; !slices.Equal(names(got), want) {
		t.Errorf("kept %q, want %q", names(got), want)
	}
}
