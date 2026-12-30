// Package apikey lets only approved apps use the API. Each one is a client, with its own keys and its own
// request limit.
package apikey

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// maxKeys lets a new app version change to a new key while older versions still use the old one.
const maxKeys = 2

var clientName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Clients are the approved apps, found by the hash of a key.
type Clients struct {
	byHash map[hash]*client
}

type client struct {
	name  string
	off   bool
	limit *limiter
}

// hash is what we keep of a key. It is computed from the key, and can't be turned back into it. A plain
// SHA-256 is enough because keys are long and random. A password would need a slow hash, against guessing.
type hash [sha256.Size]byte

func hashOf(key string) hash {
	return sha256.Sum256([]byte(key))
}

// New creates a key, and returns it with the hash to put in the settings. The key itself isn't kept
// anywhere. Its prefix lets `make secrets` recognize one that was committed by mistake.
func New() (key, keyHash string) {
	key = "rolabox_" + rand.Text()
	sum := hashOf(key)
	return key, hex.EncodeToString(sum[:])
}

// Setting is how one client is written in the settings.
type Setting struct {
	Name              string   `json:"name"`
	KeyHashes         []string `json:"keyHashes"`
	RequestsPerMinute int      `json:"requestsPerMinute"`
	Off               bool     `json:"off,omitempty"`
}

// Parse reads the clients from a setting, which is a JSON list of them. It fails when there are none,
// because then nobody could use the API.
//
// Its errors never repeat a hash, in case someone put a key there by mistake.
func Parse(setting string) (*Clients, error) {
	if strings.TrimSpace(setting) == "" {
		return nil, errors.New("there are no clients")
	}

	// A field with a typo is an error. Otherwise "of": true would leave a client on.
	decoder := json.NewDecoder(strings.NewReader(setting))
	decoder.DisallowUnknownFields()
	var settings []Setting
	if err := decoder.Decode(&settings); err != nil {
		return nil, fmt.Errorf("reading the clients: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("there is something after the list of clients")
	}
	if len(settings) == 0 {
		return nil, errors.New("there are no clients")
	}

	clients := &Clients{byHash: map[hash]*client{}}
	names := map[string]bool{}
	for i, s := range settings {
		if !clientName.MatchString(s.Name) {
			return nil, fmt.Errorf("client %d needs a name of lower case letters, digits and hyphens", i+1)
		}
		if names[s.Name] {
			return nil, fmt.Errorf("two clients are named %s", s.Name)
		}
		names[s.Name] = true

		if err := clients.add(s); err != nil {
			return nil, fmt.Errorf("client %s: %w", s.Name, err)
		}
	}
	return clients, nil
}

func (c *Clients) add(s Setting) error {
	if len(s.KeyHashes) < 1 || len(s.KeyHashes) > maxKeys {
		return fmt.Errorf("it has %d key hashes, and needs from 1 to %d", len(s.KeyHashes), maxKeys)
	}
	if s.RequestsPerMinute < 1 {
		return errors.New("requestsPerMinute must be 1 or more")
	}

	// Both keys share one limit.
	added := &client{name: s.Name, off: s.Off, limit: newLimiter(s.RequestsPerMinute)}
	for i, text := range s.KeyHashes {
		decoded, err := hex.DecodeString(text)
		if err != nil || len(decoded) != sha256.Size {
			return fmt.Errorf("key hash %d isn't one that `make key` printed", i+1)
		}
		if _, taken := c.byHash[hash(decoded)]; taken {
			return fmt.Errorf("key hash %d is already used", i+1)
		}
		c.byHash[hash(decoded)] = added
	}
	return nil
}
