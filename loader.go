package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type allEndpoints struct {
	Endpoints []endpoint `yaml:"endpoints"`
}

func loadEndpoints(path string) ([]endpoint, error) {
	bytes, err := os.ReadFile(path)

	if err != nil {
		fmt.Print("Error reading a file: " + err.Error())
		return nil, err
	}
	var endpoints allEndpoints

	err = yaml.Unmarshal(bytes, &endpoints)

	if err != nil {
		fmt.Print("Error parsing a file: " + err.Error())
		return nil, err
	}

	return endpoints.Endpoints, nil
}
