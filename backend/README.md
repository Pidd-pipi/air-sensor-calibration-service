# Air Sensor Calibration Backend

This directory is the standalone Go module for the air sensor calibration service.

```bash
gofmt -w .
go test ./...
go build ./...
go run .
```

The HTTP entry point is `main.go`; embedded operator assets live in `web/`.

