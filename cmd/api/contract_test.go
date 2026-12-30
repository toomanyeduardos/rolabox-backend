package main

import (
	"net/http"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
)

// readContract returns the OpenAPI file.
func readContract(t *testing.T) *openapi3.T {
	t.Helper()

	contract, err := openapi3.NewLoader().LoadFromFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}

	// Apps have to ignore a field that they don't know, so the contract allows any. Here, a field that
	// isn't in the contract is a mistake.
	no := false
	for _, schema := range contract.Components.Schemas {
		schema.Value.AdditionalProperties = openapi3.AdditionalProperties{Has: &no}
	}
	return contract
}

// TestAnswersMatchTheContract compares real answers, errors included, with the OpenAPI file: the status,
// the headers, and each field's name and type.
func TestAnswersMatchTheContract(t *testing.T) {
	contract := readContract(t)
	handler, key := newRoutes(t, 1000)
	limited, limitedKey := newRoutes(t, 1)
	answer(limited, newRequest(t, http.MethodGet, "/v1/radio/places", limitedKey)) // uses up its limit

	// The parameters that each path needs for a normal answer. A new path has to be added here.
	queries := map[string]string{
		"/health":            "",
		"/v1/radio/places":   "",
		"/v1/radio/stations": "?country=US&region=US-UT",
		"/v1/radio/removed":  "",
	}

	for path := range contract.Paths.Map() {
		query, known := queries[path]
		if !known {
			t.Errorf("%s is in the contract, but this test doesn't ask for it (ADR-002 rule 3)", path)
			continue
		}
		t.Run(path, func(t *testing.T) {
			request := newRequest(t, http.MethodGet, path+query, key)
			etag := check(t, contract, handler, request, path, http.StatusOK).Get("ETag")
			if path == "/health" {
				return
			}

			again := newRequest(t, http.MethodGet, path+query, key)
			again.Header.Set("If-None-Match", etag)
			check(t, contract, handler, again, path, http.StatusNotModified)

			check(t, contract, handler, newRequest(t, http.MethodGet, path+query, ""), path, http.StatusUnauthorized)

			headers := check(t, contract, limited, newRequest(t, http.MethodGet, path+query, limitedKey), path, http.StatusTooManyRequests)
			if headers.Get("Retry-After") == "" {
				t.Error("a 429 doesn't say when to try again")
			}
		})
	}

	const stations = "/v1/radio/stations"
	for query, want := range map[string]int{
		"?country=US&region=US-CA":  http.StatusOK,
		"?country=US&region=US-WY":  http.StatusOK,
		"":                          http.StatusBadRequest,
		"?region=US-UT":             http.StatusBadRequest,
		"?country=US":               http.StatusBadRequest,
		"?country=US&region=US-ZZ":  http.StatusNotFound,
		"?country=ZZ&region=US-UT":  http.StatusNotFound,
		"?country=US&region=<html>": http.StatusNotFound,
	} {
		t.Run(stations+query, func(t *testing.T) {
			check(t, contract, handler, newRequest(t, http.MethodGet, stations+query, key), stations, want)
		})
	}
}

// check asks for a path, fails the test if the answer isn't what the contract says, and returns the
// answer's headers.
func check(t *testing.T, contract *openapi3.T, handler http.Handler, request *http.Request, path string, want int) http.Header {
	t.Helper()

	response := answer(handler, request)
	if response.Code != want {
		t.Fatalf("code = %d, want %d: %s", response.Code, want, response.Body)
	}

	item := contract.Paths.Value(path)
	input := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request: request,
			Route:   &routers.Route{Spec: contract, Path: path, PathItem: item, Method: http.MethodGet, Operation: item.Get},
		},
		Status:  response.Code,
		Header:  response.Header(),
		Options: &openapi3filter.Options{IncludeResponseStatus: true, MultiError: true},
	}
	input.SetBodyBytes(response.Body.Bytes())
	if err := openapi3filter.ValidateResponse(t.Context(), input); err != nil {
		t.Errorf("a %d doesn't match the contract (ADR-002 rule 3): %v", want, err)
	}
	return response.Header()
}

// Only /health is open. Opening another path is a decision to make here too.
func TestEveryPathButHealthNeedsAKey(t *testing.T) {
	handler, _ := newRoutes(t, 100)

	paths := []string{"/", "/not-in-the-contract"}
	for path := range readContract(t).Paths.Map() {
		paths = append(paths, path)
	}

	for _, path := range paths {
		want := http.StatusUnauthorized
		if path == "/health" {
			want = http.StatusOK
		}
		if got := answer(handler, newRequest(t, http.MethodGet, path, "")).Code; got != want {
			t.Errorf("%s without a key = %d, want %d (ADR-002 rule 4)", path, got, want)
		}
	}
}
