package main

import (
	"gopkg.in/yaml.v3"
	"os"
)

type allEndpoints struct {
	Endpoints []endpoint `yaml:"endpoints"`
}

func loadEndpoints(path string) ([]endpoint, error) {
	bytes, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}
	var endpoints allEndpoints

	err = yaml.Unmarshal(bytes, &endpoints)

	if err != nil {
		return nil, err
	}

	return endpoints.Endpoints, nil
}
