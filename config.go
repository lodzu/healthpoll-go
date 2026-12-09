package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Endpoint is one named health check target loaded from the config file.
type Endpoint struct {
	Name string
	URL  string
}

// LoadEndpoints reads a simple INI-style file where each non-comment line
// maps an endpoint name to an absolute HTTP or HTTPS URL.
func LoadEndpoints(path string) ([]Endpoint, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var endpoints []Endpoint
	seen := make(map[string]bool)
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		name, raw, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: expected name = url", lineNo)
		}
		name = strings.TrimSpace(name)
		raw = strings.TrimSpace(raw)
		if name == "" || raw == "" {
			return nil, fmt.Errorf("line %d: name and url are required", lineNo)
		}
		if seen[name] {
			return nil, fmt.Errorf("line %d: duplicate endpoint %q", lineNo, name)
		}
		if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
			return nil, fmt.Errorf("line %d: url must start with http:// or https://", lineNo)
		}
		seen[name] = true
		endpoints = append(endpoints, Endpoint{Name: name, URL: raw})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("no endpoints defined in %s", path)
	}
	return endpoints, nil
}
