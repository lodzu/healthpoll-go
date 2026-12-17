# healthpoll-go

Polls the HTTP health endpoints listed in a small INI file and prints one status table per round. Checks run concurrently, and the process exits non-zero when any endpoint is down.

```
go run . endpoints.ini --interval 5s
```

`endpoints.ini` maps names to URLs, one per line:

```
# name = url
webhook-receiver = https://hooks.internal/healthz
payload-queue = http://127.0.0.1:8081/healthz
```

Run the tests with `go test ./...`.
