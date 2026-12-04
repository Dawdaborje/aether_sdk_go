# Aether Go SDK

Go bindings for Aether plugin host functions. The SDK uses only the Go standard library and sends the same JSON command envelopes as the Rust SDK.

## Create a client

The runtime adapter supplies a `HostCommand` that accepts a JSON request and returns the kernel's JSON response. This keeps the SDK independent of a particular Extism Go runtime version.

```go
client := aethersdk.New(func(ctx context.Context, request string) (string, error) {
	// Forward request to the plugin host function and return its JSON response.
	return hostCall(ctx, "aether", request)
})

record, err := client.DB.Create(ctx, "invoice", map[string]any{
	"number": "INV-1042",
	"total": 125.50,
})
```

Typed model handles use Go generics:

```go
type Invoice struct {
	ID     string  `json:"id"`
	Number string  `json:"number"`
	Total  float64 `json:"total"`
}

invoices := aethersdk.ModelOf[Invoice](client.DB, "invoice")
invoice, err := invoices.Get(ctx, "record-id")
rows, err := aethersdk.FindAs[Invoice](client.DB, "invoice").
	Matching(aethersdk.Equal("status", "open")).All(ctx)
```

All SDK calls accept `context.Context`. The `Client` exposes database, storage, cache, files, media, messaging, scheduled jobs, parallel jobs, HTTP, notifications, realtime, SFU, plugin bridge, settings, history, import/export, reporting, AI, OCR, mail, and records services. Use `client.Call` for a kernel command without a dedicated helper.

Handler adapters can use `RunHandler[Input, Output]` to decode JSON input, run a typed function, and encode its output. Returning `aethersdk.Msg("...")` marks a caller-facing error.

The Go package is licensed under Apache-2.0; see [LICENSE](LICENSE).
