package main

import (
	"fmt"
	"io"
	"time"
)

// WriteTable prints one fixed-width row per endpoint.
func WriteTable(w io.Writer, results []Result) {
	fmt.Fprintf(w, "%-20s %-7s %-9s %s\n", "ENDPOINT", "STATUS", "LATENCY", "STATE")
	for _, res := range results {
		status := "ERR"
		if res.Status != 0 {
			status = fmt.Sprintf("%d", res.Status)
		}
		state := "down"
		if res.Healthy() {
			state = "up"
		}
		fmt.Fprintf(w, "%-20s %-7s %-9s %s\n", truncate(res.Name, 20), status, formatLatency(res.Latency), state)
	}
}

// Summary reports how many endpoints passed the last round.
func Summary(results []Result) string {
	up := 0
	for _, res := range results {
		if res.Healthy() {
			up++
		}
	}
	return fmt.Sprintf("%d/%d healthy", up, len(results))
}

// AllHealthy reports whether every endpoint in the round passed.
func AllHealthy(results []Result) bool {
	if len(results) == 0 {
		return false
	}
	for _, res := range results {
		if !res.Healthy() {
			return false
		}
	}
	return true
}

func truncate(name string, width int) string {
	if len(name) <= width {
		return name
	}
	return name[:width-1] + "~"
}

func formatLatency(d time.Duration) string {
	if d <= 0 {
		return "-"
	}
	return d.Round(time.Millisecond).String()
}
