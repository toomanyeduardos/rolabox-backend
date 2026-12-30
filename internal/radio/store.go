package radio

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed" // puts the sample inside the program
	"encoding/base32"
	"slices"
	"strings"
	"time"
)

// Place is a country that the app can offer, and its regions that have stations.
type Place struct {
	Code    string
	Name    string
	Regions []Region // empty in a country with a single list
}

// StationList is the stations of a region, or of a country with no regions, the most popular first.
type StationList struct {
	UpdatedAt time.Time
	Stations  []Station
}

// RemovedList is the stations that are removed now.
type RemovedList struct {
	UpdatedAt time.Time
	Stations  []RemovedStation
}

// RemovedStation is a station that no longer exists, or that we removed.
type RemovedStation struct {
	ID        string
	RemovedBy string // "source" or "rolabox"
	RemovedAt time.Time
}

//go:embed sample/us.json
var usSample []byte

// sampleSavedAt is when the sample was read from the directory.
var sampleSavedAt = time.Date(2026, time.December, 30, 3, 43, 0, 0, time.UTC)

// SampleStore has the stations of the saved sample. It is a stand-in for the database, which is why its
// methods take a context and can return an error, although none of them fails.
type SampleStore struct {
	country  Country
	stations []Station
}

// NewSampleStore reads and cleans the saved sample.
func NewSampleStore() (*SampleStore, error) {
	country := US()
	listed, err := ReadDirectory(bytes.NewReader(usSample))
	if err != nil {
		return nil, err
	}

	stations, _ := Clean(country, listed)
	for i := range stations {
		stations[i].ID = stationID(stations[i].DirectoryID)
	}
	return &SampleStore{country: country, stations: stations}, nil
}

// Places returns the countries, with only the regions that have stations.
func (s *SampleStore) Places(context.Context) ([]Place, error) {
	place := Place{Code: s.country.Code, Name: s.country.Name}
	for _, region := range s.country.Regions {
		if slices.ContainsFunc(s.stations, func(station Station) bool { return station.Region == region.Code }) {
			place.Regions = append(place.Regions, region)
		}
	}
	return []Place{place}, nil
}

// Stations returns the list of a region, or of a country when region is empty.
func (s *SampleStore) Stations(_ context.Context, country, region string) (StationList, error) {
	list := StationList{UpdatedAt: sampleSavedAt}
	for _, station := range s.stations {
		if station.Country == country && station.Region == region {
			list.Stations = append(list.Stations, station)
		}
	}
	return list, nil
}

// Removed returns an empty list. Nothing can be removed until there is a database.
func (s *SampleStore) Removed(context.Context) (RemovedList, error) {
	return RemovedList{UpdatedAt: sampleSavedAt}, nil
}

// stationID computes our ID for a station from the directory's, so that it is the same every time the
// program starts. Once there is a database, an ID is saved with its station and no longer computed.
func stationID(directoryID string) string {
	sum := sha256.Sum256([]byte(directoryID))
	return "st_" + strings.ToLower(base32.StdEncoding.EncodeToString(sum[:10]))
}
