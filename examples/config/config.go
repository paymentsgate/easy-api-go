package config

import (
	"path/filepath"
	"runtime"
)

var Endpoint = "https://api.example.com"

func CredentialsPath() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "examples/credentials.example.json"
	}

	return filepath.Join(filepath.Dir(file), "..", "credentials.example.json")
}
