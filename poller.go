package main

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Result is the outcome of a single health check.
type Result struct {
	Name    string
	URL     string
	Status  int
	Latency time.Duration
	Err     error
}

// Healthy reports whether the check returned a 2xx or 3xx status.
func (r Result) Healthy() bool {
	return r.Err == nil && r.Status >= 200 && r.Status < 400
}

// Poller checks endpoints with a shared HTTP client and a per-request timeout.
type Poller struct {
	Client  *http.Client
	Timeout time.Duration
}

// NewPoller builds a poller that gives up on a request after timeout.
func NewPoller(timeout time.Duration) *Poller {
	return &Poller{Client: &http.Client{}, Timeout: timeout}
}

// Check performs one GET request and records status and latency.
func (p *Poller) Check(ctx context.Context, ep Endpoint) Result {
	res := Result{Name: ep.Name, URL: ep.URL}
	ctx, cancel := context.WithTimeout(ctx, p.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ep.URL, nil)
	if err != nil {
		res.Err = err
		return res
	}
	req.Header.Set("User-Agent", "healthpoll/0.1")

	start := time.Now()
	resp, err := p.Client.Do(req)
	res.Latency = time.Since(start)
	if err != nil {
		res.Err = err
		return res
	}
	defer resp.Body.Close()

	res.Status = resp.StatusCode
	return res
}

// PollAll checks every endpoint concurrently and keeps the input order.
func (p *Poller) PollAll(ctx context.Context, endpoints []Endpoint) []Result {
	results := make([]Result, len(endpoints))
	var wg sync.WaitGroup
	for i, ep := range endpoints {
		wg.Add(1)
		go func(i int, ep Endpoint) {
			defer wg.Done()
			results[i] = p.Check(ctx, ep)
		}(i, ep)
	}
	wg.Wait()
	return results
}
