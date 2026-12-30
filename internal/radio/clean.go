// Package radio is the Live Radio feature: a clean list of local radio stations for each region of a
// country.
package radio

import (
	"cmp"
	"net/url"
	"slices"
	"strings"
)

// Station is a station that passed its country's rules.
type Station struct {
	ID          string // ours, and permanent. Clean leaves it empty, for the store to set
	DirectoryID string
	Name        string
	Country     string // ISO 3166-1, such as "US"
	Region      string // ISO 3166-2, such as "US-UT", or empty in a country with no regions
	StreamURL   string
	Codec       string // empty when unknown
	BitrateKbps int    // 0 when unknown
	Popularity  int
}

// Country is a country's code and its own cleanup rules. The rules are functions, so that what is true
// of one country, such as call signs, stays out of the code that all of them share.
type Country struct {
	Code    string
	Name    string
	Regions []Region // in the order to show them, or empty in a country with a single list

	// region returns the code of a station's region, or false when it has no recognizable one. It is
	// nil in a country with no regions, which has one list for the whole country.
	region func(DirectoryStation) (string, bool)

	// isLocal reports whether a station is real local radio, and why.
	isLocal func(DirectoryStation) (bool, string)

	// identities returns what tells a station apart from the others in its region, besides its
	// address. Two stations that share one are the same station.
	identities func(DirectoryStation) []string
}

// Region is a part of a country, such as a US state.
type Region struct {
	Code string // ISO 3166-2, such as "US-UT"
	Name string
}

// Rule is a step of the cleanup, in the order in which they are applied.
type Rule string

// The rules. A station is dropped by the first one it fails.
const (
	RuleRegion    Rule = "region"
	RuleWorking   Rule = "working"
	RuleHTTPS     Rule = "https"
	RuleLocal     Rule = "local"
	RuleDuplicate Rule = "duplicate"
)

// Decision says what happened to one station of the directory, and why.
type Decision struct {
	Listed    DirectoryStation
	Region    string // empty when it wasn't recognized, or the country has none
	DroppedBy Rule   // empty when the station was kept
	Reason    string
}

// Clean applies a country's rules to its stations in the directory. It returns the stations to offer,
// the most popular first, and a decision for every station listed, in the same order.
//
// Duplicates are merged last, so that a station that is dropped never replaces one that isn't.
func Clean(country Country, listed []DirectoryStation) ([]Station, []Decision) {
	// The best entry for each station comes first, and is the one that merging keeps.
	listed = slices.Clone(listed)
	slices.SortFunc(listed, func(a, b DirectoryStation) int {
		return cmp.Or(
			cmp.Compare(b.Clicks, a.Clicks),
			cmp.Compare(b.BitrateKbps, a.BitrateKbps),
			cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.ID, b.ID),
		)
	})

	decisions := make([]Decision, len(listed))
	for i, station := range listed {
		decisions[i] = decide(country, station)
	}
	mergeDuplicates(country, decisions)

	var stations []Station
	for _, decision := range decisions {
		if decision.DroppedBy != "" {
			continue
		}
		stations = append(stations, Station{
			DirectoryID: decision.Listed.ID,
			Name:        displayName(decision.Listed),
			Country:     country.Code,
			Region:      decision.Region,
			StreamURL:   decision.Listed.streamURL(),
			Codec:       codec(decision.Listed),
			BitrateKbps: decision.Listed.BitrateKbps,
			Popularity:  decision.Listed.Clicks,
		})
	}
	return stations, decisions
}

// decide applies the rules that look at one station at a time.
func decide(country Country, station DirectoryStation) Decision {
	decision := Decision{Listed: station}

	if country.region != nil {
		region, ok := country.region(station)
		if !ok {
			decision.DroppedBy, decision.Reason = RuleRegion, "no recognizable region"
			return decision
		}
		decision.Region = region
	}

	if station.LastCheckOK != 1 {
		decision.DroppedBy, decision.Reason = RuleWorking, "not working when the directory last checked"
		return decision
	}

	if stream, err := url.Parse(station.streamURL()); err != nil || stream.Scheme != "https" || stream.Host == "" {
		decision.DroppedBy, decision.Reason = RuleHTTPS, "no HTTPS address"
		return decision
	}

	local, reason := country.isLocal(station)
	decision.Reason = reason
	if !local {
		decision.DroppedBy = RuleLocal
	}
	return decision
}

// mergeDuplicates keeps the first of the stations that are the same one, and drops the rest. Being the
// same carries over: when A shares an address with B, and B a call sign with C, all three are one.
func mergeDuplicates(country Country, decisions []Decision) {
	// Each kept station points to an earlier one that it duplicates, or to itself.
	first := make([]int, len(decisions))
	find := func(i int) int {
		for first[i] != i {
			i = first[i]
		}
		return i
	}

	seen := map[string]int{}
	for i, decision := range decisions {
		first[i] = i
		if decision.DroppedBy != "" {
			continue
		}

		keys := append(country.identities(decision.Listed), "address "+addressKey(decision.Listed.streamURL()))
		for _, key := range keys {
			key = decision.Region + " " + key
			other, exists := seen[key]
			if !exists {
				seen[key] = i
				continue
			}
			a, b := find(i), find(other)
			first[max(a, b)] = min(a, b)
		}
	}

	for i := range decisions {
		if original := find(i); original != i {
			decisions[i].DroppedBy = RuleDuplicate
			decisions[i].Reason = "same station as " + displayName(decisions[original].Listed)
		}
	}
}

// Parameters that choose a stream. Any other, such as a session or an advertising ID, can differ
// between two addresses of the same stream.
var streamParameters = []string{"c", "mount", "mp", "port", "server", "station", "stream"}

// addressKey reduces a stream's address to what identifies the stream.
func addressKey(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return address
	}

	query := parsed.Query()
	for name := range query {
		if !slices.Contains(streamParameters, name) {
			query.Del(name)
		}
	}
	return strings.ToLower(parsed.Host) + strings.TrimRight(parsed.Path, "/;") + "?" + query.Encode()
}

// codec is the stream's format, or empty when the directory doesn't know it.
func codec(station DirectoryStation) string {
	if station.Codec == "UNKNOWN" {
		return ""
	}
	return station.Codec
}

// displayName is a station's name with its spacing tidied.
func displayName(station DirectoryStation) string {
	return strings.Join(strings.Fields(station.Name), " ")
}
