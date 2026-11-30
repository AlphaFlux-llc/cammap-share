package main

import (
	"log/slog"
	"os"
)

// diag is the service's one diagnostic channel. Every refusal, verdict,
// and lifecycle event emits through it as a structured JSON log line.
// It never logs share tokens or map content: counts and byte totals
// only, so a log reader can see the service working without ever
// seeing what was shared.
var diag = slog.New(slog.NewJSONHandler(os.Stdout, nil)).With(
	slog.String("service", ServiceName),
	slog.String("version", Version),
)
