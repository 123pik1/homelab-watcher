package main

import (
	"os"
)

type allEndpoints struct {
	Endpoints []endpoint `yaml:"endpoints"`
}

func loadEndpoints(path string) ([]endpoint, error) {
	bytes, error := os.ReadFile(path)

	if error != nil {
		return nil, error
	}
	// Close when function ends - via return or panic
	defer file.Close()

	return nil, nil
}
