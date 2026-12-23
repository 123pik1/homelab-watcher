package main

import (
	"context"
	"net/http"
	"sync"
	"time"
)

type checkResult struct {
	endpIndex  int
	name       string
	failed     bool
	prevFailed bool
	statusCode int
	wantStatus int
	time       time.Duration
	err        error
}

func checkURL(endpnt endpoint, client *http.Client, waiter *sync.WaitGroup, results chan<- checkResult, sigCtx context.Context, endpIndex int) {
	defer waiter.Done()
	result := checkResult{name: endpnt.Name, failed: true, statusCode: 0, time: 0, err: nil, wantStatus: endpnt.WantStatus, prevFailed: endpnt.lastStateFailed, endpIndex: endpIndex}

	ctx, cancel := context.WithTimeout(sigCtx, endpnt.Timeout)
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

	defer resp.Body.Close()

	if sigCtx.Err() != nil {
		return
	}

	result.time = duration

	if err != nil {
		result.err = err
		results <- result
		return
	}

	result.failed = !endpnt.validateStatus(resp.StatusCode)
	result.statusCode = resp.StatusCode
	results <- result
}
