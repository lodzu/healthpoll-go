package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "endpoints.ini")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestLoadEndpointsParsesEntries(t *testing.T) {
	path := writeConfig(t, "# webhook receivers\nreceiver = https://hooks.internal/healthz\n\nqueue = http://127.0.0.1:8081/healthz\n")
	got, err := LoadEndpoints(path)
	if err != nil {
		t.Fatalf("LoadEndpoints: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 endpoints, got %d", len(got))
	}
	if got[0].Name != "receiver" || got[0].URL != "https://hooks.internal/healthz" {
		t.Fatalf("unexpected first endpoint: %+v", got[0])
	}
}

func TestLoadEndpointsRejectsDuplicateNames(t *testing.T) {
	path := writeConfig(t, "receiver = https://hooks.internal/healthz\nreceiver = https://hooks.internal/other\n")
	if _, err := LoadEndpoints(path); err == nil {
		t.Fatal("expected duplicate name error")
	}
}

func TestLoadEndpointsRejectsMissingScheme(t *testing.T) {
	path := writeConfig(t, "receiver = hooks.internal/healthz\n")
	if _, err := LoadEndpoints(path); err == nil {
		t.Fatal("expected scheme error")
	}
}

func TestLoadEndpointsRequiresEntries(t *testing.T) {
	path := writeConfig(t, "# nothing here\n")
	if _, err := LoadEndpoints(path); err == nil {
		t.Fatal("expected empty config error")
	}
}

func TestPollerRecordsStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	poller := NewPoller(2 * time.Second)
	res := poller.Check(context.Background(), Endpoint{Name: "receiver", URL: server.URL})
	if res.Err != nil {
		t.Fatalf("check: %v", res.Err)
	}
	if res.Status != http.StatusOK {
		t.Fatalf("want 200, got %d", res.Status)
	}
	if !res.Healthy() {
		t.Fatal("expected healthy result")
	}
	if res.Latency <= 0 {
		t.Fatal("expected positive latency")
	}
}

func TestPollerFlagsServerErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	poller := NewPoller(time.Second)
	res := poller.Check(context.Background(), Endpoint{Name: "queue", URL: server.URL})
	if res.Healthy() {
		t.Fatal("503 should not be healthy")
	}
}

func TestPollerRecordsConnectionError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := server.URL
	server.Close()

	poller := NewPoller(time.Second)
	res := poller.Check(context.Background(), Endpoint{Name: "receiver", URL: url})
	if res.Err == nil {
		t.Fatal("expected connection error")
	}
	if res.Healthy() {
		t.Fatal("errored result should not be healthy")
	}
}

func TestWriteTableAndSummary(t *testing.T) {
	results := []Result{
		{Name: "receiver", Status: http.StatusOK, Latency: 12 * time.Millisecond},
		{Name: "payload-queue-with-long-name", Status: http.StatusServiceUnavailable, Latency: time.Millisecond},
	}
	var buf bytes.Buffer
	WriteTable(&buf, results)
	out := buf.String()
	for _, want := range []string{"ENDPOINT", "receiver", "up", "down"} {
		if !strings.Contains(out, want) {
			t.Fatalf("table missing %q:\n%s", want, out)
		}
	}
	if got := Summary(results); got != "1/2 healthy" {
		t.Fatalf("summary: got %q", got)
	}
	if AllHealthy(results) {
		t.Fatal("expected AllHealthy to be false")
	}
	if !AllHealthy(results[:1]) {
		t.Fatal("expected single healthy result")
	}
}
