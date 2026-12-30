// Package config reads the program's settings from environment variables, which is how the host
// passes them.
package config

import (
	"fmt"
	"net"
	"strconv"
)

const defaultPort = "8080"

// Address returns where the server listens, as "host:port".
//
// PORT is set by the host, and is 8080 when it is missing. HOST is empty when deployed, which accepts
// connections from other machines. On a developer's computer it is "localhost", which doesn't.
//
// It takes the function that reads a variable, normally os.Getenv, so tests can pass their own.
func Address(getenv func(string) string) (string, error) {
	port := getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return "", fmt.Errorf("PORT is %q, and must be a number from 1 to 65535", port)
	}

	return net.JoinHostPort(getenv("HOST"), port), nil
}
