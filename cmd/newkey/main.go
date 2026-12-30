// Command newkey creates an API key for a client. It saves nothing: the developer puts the key in the
// app, and its hash in the service's settings.
package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/toomanyeduardos/rolabox-backend/internal/platform/apikey"
)

func main() {
	key, hash := apikey.New()

	setting, err := json.Marshal([]apikey.Setting{{Name: "local", KeyHashes: []string{hash}, RequestsPerMinute: 600}})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf(`The key, for the app. It is shown only once, and must never be committed:

  %s

Its hash, for the service's settings:

  %s

To use it on this computer, put this line in the file .env, which Git ignores:

  API_CLIENTS='%s'
`, key, hash, setting)
}
