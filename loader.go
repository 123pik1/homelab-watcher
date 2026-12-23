package main

import (
	"log/slog"
	"os"

	"gopkg.in/yaml.v3"
)

type allEndpoints struct {
	Endpoints []endpoint `yaml:"endpoints"`
}

func loadEndpoints(path string) ([]endpoint, error) {
	bytes, err := os.ReadFile(path)

	if err != nil {
		slog.Error("Error reading a file: " + err.Error())
		return nil, err
	}
	var endpoints allEndpoints

	err = yaml.Unmarshal(bytes, &endpoints)

	if err != nil {
		slog.Error("Error parsing a file: " + err.Error())
		return nil, err
	}

	return endpoints.Endpoints, nil
}
