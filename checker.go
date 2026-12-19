package main

import (
	"context"
	"net/http"
	"sync"
	"time"
)

type checkResult struct {
	name       string
	failed     bool
	statusCode int
	time       time.Duration
	err        error
}

func checkURL(endpnt endpoint, client *http.Client, waiter *sync.WaitGroup, results chan<- checkResult) {
	defer waiter.Done()
	result := checkResult{name: endpnt.Name, failed: true, statusCode: 0, time: 0, err: nil}

	ctx, cancel := context.WithTimeout(context.Background(), endpnt.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpnt.ItemURL, nil)
	if err != nil {
		result.err = err
		results <- result
		return
	}

	timer := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(timer)

	result.time = duration

	if err != nil {
		defer resp.Body.Close()
		result.err = err
		results <- result
	}

	if err != nil {
		result.err = err
		results <- result
		return
	}

	result.failed = !endpnt.validateStatus(resp.StatusCode)
	result.statusCode = resp.StatusCode
	results <- result
}
