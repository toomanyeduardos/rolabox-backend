package radio

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/problem"
)

// cacheControl lets an app use its copy for an hour before asking again. It becomes a week before
// production. It is private because a shared cache could give an answer to someone without a key.
const cacheControl = "private, max-age=3600"

// store is where the handler gets its data: the saved sample for now, and later the database.
type store interface {
	Places(ctx context.Context) ([]Place, error)
	Stations(ctx context.Context, country, region string) (StationList, error)
	Removed(ctx context.Context) (RemovedList, error)
}

// Handler answers Live Radio's part of the public API, as described in api/openapi.yaml.
type Handler struct {
	logger *slog.Logger
	store  store
}

// NewHandler returns a handler that gets its data from store.
func NewHandler(logger *slog.Logger, store store) *Handler {
	return &Handler{logger: logger, store: store}
}

// Register adds the handler's paths to mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/radio/places", h.places)
	mux.HandleFunc("GET /v1/radio/stations", h.stations)
	mux.HandleFunc("GET /v1/radio/removed", h.removed)
}

// The types below are the JSON of the answers. They are apart from the ones that the rest of the package
// uses, so that a change there can't change what released apps receive.

type placesJSON struct {
	Countries []countryJSON `json:"countries"`
}

type countryJSON struct {
	Code    string       `json:"code"`
	Name    string       `json:"name"`
	Regions []regionJSON `json:"regions"`
}

type regionJSON struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type stationListJSON struct {
	Country   string        `json:"country"`
	Region    string        `json:"region,omitempty"`
	UpdatedAt time.Time     `json:"updatedAt"`
	Stations  []stationJSON `json:"stations"`
}

type stationJSON struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	StreamURL   string `json:"streamUrl"`
	Codec       string `json:"codec,omitempty"`
	BitrateKbps int    `json:"bitrateKbps,omitempty"`
}

type removedListJSON struct {
	UpdatedAt time.Time            `json:"updatedAt"`
	Stations  []removedStationJSON `json:"stations"`
}

type removedStationJSON struct {
	ID        string `json:"id"`
	RemovedBy string `json:"removedBy"`
	RemovedAt string `json:"removedAt"`
}

func (h *Handler) places(w http.ResponseWriter, r *http.Request) {
	places, err := h.store.Places(r.Context())
	if err != nil {
		h.fail(w, r, err)
		return
	}

	// Lists start empty and not nil, because Go writes a nil one as null.
	answer := placesJSON{Countries: []countryJSON{}}
	for _, place := range places {
		country := countryJSON{Code: place.Code, Name: place.Name, Regions: []regionJSON{}}
		for _, region := range place.Regions {
			country.Regions = append(country.Regions, regionJSON(region))
		}
		answer.Countries = append(answer.Countries, country)
	}
	h.write(w, r, answer)
}

func (h *Handler) stations(w http.ResponseWriter, r *http.Request) {
	country, region := r.URL.Query().Get("country"), r.URL.Query().Get("region")
	if country == "" {
		problem.Write(w, http.StatusBadRequest, "country is required")
		return
	}

	places, err := h.store.Places(r.Context())
	if err != nil {
		h.fail(w, r, err)
		return
	}
	i := slices.IndexFunc(places, func(p Place) bool { return p.Code == country })
	if i < 0 {
		problem.Write(w, http.StatusNotFound, "there is no country with that code")
		return
	}
	regions := places[i].Regions
	if region == "" && len(regions) > 0 {
		problem.Write(w, http.StatusBadRequest, "region is required for this country")
		return
	}
	if region != "" && !slices.ContainsFunc(regions, func(known Region) bool { return known.Code == region }) {
		problem.Write(w, http.StatusNotFound, "there is no region with that code in this country")
		return
	}

	list, err := h.store.Stations(r.Context(), country, region)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	answer := stationListJSON{Country: country, Region: region, UpdatedAt: list.UpdatedAt, Stations: []stationJSON{}}
	for _, station := range list.Stations {
		answer.Stations = append(answer.Stations, stationJSON{
			ID:          station.ID,
			Name:        station.Name,
			StreamURL:   station.StreamURL,
			Codec:       station.Codec,
			BitrateKbps: station.BitrateKbps,
		})
	}
	h.write(w, r, answer)
}

func (h *Handler) removed(w http.ResponseWriter, r *http.Request) {
	list, err := h.store.Removed(r.Context())
	if err != nil {
		h.fail(w, r, err)
		return
	}

	answer := removedListJSON{UpdatedAt: list.UpdatedAt, Stations: []removedStationJSON{}}
	for _, station := range list.Stations {
		answer.Stations = append(answer.Stations, removedStationJSON{
			ID:        station.ID,
			RemovedBy: station.RemovedBy,
			RemovedAt: station.RemovedAt.Format(time.DateOnly),
		})
	}
	h.write(w, r, answer)
}

// write sends an answer as JSON, or an empty 304 when the app already has it.
func (h *Handler) write(w http.ResponseWriter, r *http.Request, answer any) {
	var body bytes.Buffer
	encoder := json.NewEncoder(&body)
	encoder.SetEscapeHTML(false) // the "&" of an address stays readable
	if err := encoder.Encode(answer); err != nil {
		h.fail(w, r, err)
		return
	}

	// The ETag is computed from the answer, so it changes exactly when the answer does.
	sum := sha256.Sum256(body.Bytes())
	etag := `"` + hex.EncodeToString(sum[:16]) + `"`
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", cacheControl)

	if hasCopy(r, etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	// Writing fails only when the client has gone, and then there is nobody to tell.
	_, _ = w.Write(body.Bytes())
}

// hasCopy reports whether a request says that the app has the answer with this ETag. It can name several,
// or "*" for any. A proxy that compresses an answer puts W/ before its ETag.
func hasCopy(r *http.Request, etag string) bool {
	for _, header := range r.Header.Values("If-None-Match") {
		for tag := range strings.SplitSeq(header, ",") {
			tag = strings.TrimSpace(tag)
			if tag == "*" || strings.TrimPrefix(tag, "W/") == etag {
				return true
			}
		}
	}
	return false
}

// fail answers that something went wrong. What it was goes only to the log.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	h.logger.ErrorContext(r.Context(), "answering a radio request", "path", r.URL.Path, "error", err)
	problem.Write(w, http.StatusInternalServerError, "")
}
