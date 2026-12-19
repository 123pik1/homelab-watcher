package main

import (
	"time"
)

type endpoint struct {
	Name       string        `yaml:"name"`
	ItemURL    string        `yaml: "url"`
	WantStatus int           `yaml:"want_status"`
	Timeout    time.Duration `yaml:"timeout"`
}

func (e endpoint) validateStatus(status int) bool {

	if status == e.WantStatus {
		return true
	}

	return false
}
