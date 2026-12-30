# TrustGuard Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/NeuralTrust/trustguard-sdk/go.svg)](https://pkg.go.dev/github.com/NeuralTrust/trustguard-sdk/go)
[Evaluate API](https://docs.neuraltrust.ai/trustguard/api/evaluate) · [SDKs](https://docs.neuraltrust.ai/sdks/overview) · [Node.js package](https://www.npmjs.com/package/@neuraltrust/trustguard-sdk) · [Python package](https://pypi.org/project/trustguard-sdk/)

Official Go client for the TrustGuard runtime evaluate API (`POST /v1/evaluate`). Configure a base URL and an API key, send the payload you want evaluated, and act on the verdict: TrustGuard detects, you enforce.

## Install

```bash
go get github.com/NeuralTrust/trustguard-sdk/go
```

Stdlib only — no third-party dependencies.

Requires Go 1.24+. From Go 1.24, TLS offers the hybrid post-quantum key exchange `X25519MLKEM768` by default, so traffic recorded today cannot be decrypted later with a quantum computer. If you pass your own client with `WithHTTPClient`, leave `tls.Config.CurvePreferences` unset to keep it. The hybrid handshake is about 1 KB larger; if an old TLS-inspecting proxy on your network rejects it, `GODEBUG=tlsmlkem=0` turns it off.

## Usage

```go
package main

import (
	"context"
	"log"
	"os"

	trustguard "github.com/NeuralTrust/trustguard-sdk/go"
)

func main() {
	client, err := trustguard.New("https://guard.neuraltrust.ai", os.Getenv("TRUSTGUARD_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	resp, err := client.Guard(context.Background(), trustguard.GuardRequest{
		Payload: map[string]any{"input": "user text to evaluate"},
	})
	if err != nil {
		log.Fatal(err)
	}
	if resp.IsBlocked() {
		// block the request
	}
}
```

### Options

```go
resp, err := client.Guard(ctx, trustguard.GuardRequest{
	// A model response goes in an assistant message; "input" is read as the user's text.
	Payload: map[string]any{"messages": []any{
		map[string]any{"role": "assistant", "content": "model response"},
	}},
	Direction:  trustguard.DirectionOutput, // input (default) or output
	Protocol:   trustguard.ProtocolLLM,     // all (default), llm, mcp, or a2a
	SessionID:  "conversation-42",          // groups multi-turn traffic
	ConsumerID: "support-bot",              // the app or agent making the request
	Attributes: map[string]any{
		"user":         map[string]any{"id": "user-7", "email": "alex@acme.com"}, // the end user
		"content_type": "text/plain",                                             // overrides the payload content type
	},
})
```

Client options: `trustguard.WithTimeout(5*time.Second)` (default 10s) and `trustguard.WithHTTPClient(custom)` for proxies or test doubles.

### Attachments

Documents are base64-encoded into `payload.attachments` for file-aware plugins (or pass a `URL` for the server to fetch):

```go
req := trustguard.GuardRequest{Payload: map[string]any{"input": "summarize this file"}}
req.AddAttachment(trustguard.Attachment{
	Filename:    "doc.pdf",
	ContentType: "application/pdf",
	Data:        pdfBytes,
})
```

### Response

| Field | Meaning |
|---|---|
| `Status` | Most restrictive verdict: `allow`, `block`, `transform` or `report`. `IsBlocked()` returns true when it is `block` |
| `Findings` | Nested findings: `Source` / `Signal` / `Outcome` / `Evidence` (observational runs omit `Signal`/`Outcome`) |
| `TransformedPayload` | The payload as rewritten by in-flight masking, `nil` when untouched |
| `TraceID` / `RequestID` | Correlation ids for TrustGuard telemetry |

### Errors

Non-2xx responses return a `*trustguard.APIError` with `StatusCode`, `Message`, `TraceID` and `RequestID`. So does a 2xx without a verdict, which usually means `baseURL` points at something other than TrustGuard:

```go
resp, err := client.Guard(ctx, req)
var apiErr *trustguard.APIError
if errors.As(err, &apiErr) && apiErr.StatusCode == 401 {
	// bad API key
}
```

Transport failures (timeouts, connection errors) are returned as regular wrapped errors.

## Development

```bash
go vet ./...
go test ./...
```

## Releasing

Go modules are consumed straight from git: tag `go/vX.Y.Z` (the `go/` prefix is the convention for a module living in the `go/` subdirectory of the repo).
