package radio

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
)

// DirectoryStation is a station as Radio Browser lists it. Anyone can edit the directory, so nothing
// in it can be trusted to be right.
type DirectoryStation struct {
	ID          string `json:"stationuuid"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	ResolvedURL string `json:"url_resolved"` // where URL led when the directory last checked it
	State       string `json:"state"`        // the directory's name for any region, not only US states
	Codec       string `json:"codec"`
	BitrateKbps int    `json:"bitrate"`
	Clicks      int    `json:"clickcount"`  // plays through the directory in the last day
	LastCheckOK int    `json:"lastcheckok"` // 1 when the stream worked at the last check, and 0 when not
}

// ReadDirectory reads a list of stations in the directory's JSON format.
func ReadDirectory(r io.Reader) ([]DirectoryStation, error) {
	var stations []DirectoryStation
	if err := json.NewDecoder(r).Decode(&stations); err != nil {
		return nil, fmt.Errorf("reading the directory's stations: %w", err)
	}
	return stations, nil
}

// streamURL returns the address to play. It is the listed one, unless that is a .pls or .m3u file: a
// small text file that contains the stream's address, which the directory has already read. An .m3u8
// is different. It is a stream in itself.
//
// The resolved address isn't used for the others, because it can name one server of many, chosen for
// the directory at that moment.
func (d DirectoryStation) streamURL() string {
	listed := strings.TrimSpace(d.URL)
	parsed, err := url.Parse(listed)
	if err != nil {
		return listed
	}

	switch strings.ToLower(path.Ext(parsed.Path)) {
	case ".pls", ".m3u":
		if resolved := strings.TrimSpace(d.ResolvedURL); resolved != "" {
			return resolved
		}
	}
	return listed
}
