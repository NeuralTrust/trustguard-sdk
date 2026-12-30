# Changelog

All notable changes to the TrustGuard SDKs are documented here, per package. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and each package versions independently (see [Releasing](README.md#releasing)).

> **Unreleased — evaluate endpoint + nested findings.** Pre-1.0; no deprecation cycle.
> - Endpoint: `POST /v1/guard` → `POST /v1/evaluate` (legacy `/v1/guard` is gone on current TrustGuard).
> - Findings: flat `detection_type` / `policy_id` / `details` → nested `source` / `signal` / `outcome` / `evidence` (matches TrustGuard findings contract).
> - Response `status` includes `allow` in addition to `block` / `transform` / `report`.

## Node (`@neuraltrust/trustguard-sdk`)

### Unreleased

- **Breaking:** require Node.js 22.20+ or 24.5+ (`engines`), up from 18+. Official builds of these versions bundle OpenSSL 3.5, so calls to TrustGuard offer the hybrid post-quantum key exchange `X25519MLKEM768` by default. Node 18 and 20 are end of life. npm and pnpm warn on older versions; Yarn 1 refuses to install. Release as 0.2.0.
- Fix a `200` without a TrustGuard verdict being read as allowed, for example when the base URL points at another service. `guard` now throws `TrustGuardAPIError`. In `@neuraltrust/trustguard-sdk/ai-sdk`, `failMode` decides what happens next.

### 0.1.7 — 2026-12-24

- `@neuraltrust/trustguard-sdk/ai-sdk`: an `ask` verdict on the prompt goes on by default, because a model call has no one to ask. Pass `promptAsk: "block"` to keep blocking. A prompt another policy masked is still sent masked.
- Fix `@neuraltrust/trustguard-sdk/ai-sdk` tool checks: tool calls and tool results now send the AI SDK's `toolCallId` as `attributes.tool.call_id`, so each check names the call it belongs to. A call without an id is sent without `call_id`.

### 0.1.6 — 2026-10-28

- Add `examples/ai-sdk`, a Next.js chat agent guarded end to end, with signed tool approvals and a live verdict panel.
- Fix `@neuraltrust/trustguard-sdk/ai-sdk` output evaluations. The response is sent as an assistant message, so Toxicity Detection and Custom Moderation inspect it instead of skipping it. Tool results are sent as an MCP JSON-RPC result, which TrustGuard accepts instead of rejecting with `400`. Masked text is read back from the same shape.

### 0.1.5 — 2026-09-23

- Add `@neuraltrust/trustguard-sdk/ai-sdk`, which guards a Vercel AI SDK agent: a language model middleware for the prompt and the response, a `toolApproval` function for tool calls, and a tool set wrapper for tool results. `ai` 7 is an optional peer dependency; the main entry point does not load it.
- Encode attachments without `Buffer`, so the client runs on edge runtimes.

### 0.1.3 — 2026-07-24

- Publish `POST /v1/evaluate` client with nested findings (`source` / `signal` / `outcome` / `evidence`) and `status` / `isBlocked` response.

### 0.1.0 — Unreleased

- Initial release notes retained for historical context.

## Python (`trustguard-sdk`)

### Unreleased

- Fix a `200` without a TrustGuard verdict being read as allowed, for example when the base URL points at another service. `guard` now raises `TrustGuardAPIError`. A body that is not JSON raises it too, instead of a `ValueError`.

### 0.1.3 — Unreleased

- Rename PyPI distribution from `neuraltrust-trustguard` to `trustguard-sdk` (import path remains `trustguard`).

### 0.1.2 — 2026-07-24

- Publish `POST /v1/evaluate` client with nested findings (`FindingSource` / `FindingSignal` / `FindingOutcome` / `evidence`) and `status` / `is_blocked` response.

### 0.1.0 — Unreleased

- Initial release notes kept for Node/Go packages still unreleased under their own tags.

## Go (`github.com/NeuralTrust/trustguard-sdk/go`)

### Unreleased

- **Breaking:** require Go 1.24+ (`go` line in `go.mod`), up from 1.22. `go mod tidy` raises the consumer's `go` line to match, which makes TLS offer the hybrid post-quantum key exchange `X25519MLKEM768` by default.
- Fix a `200` without a TrustGuard verdict being read as allowed, for example when the base URL points at another service. `Guard` now returns `*APIError`. A body that is not JSON returns it too, instead of a decoding error.

### go/v0.1.0 — Unreleased

- Initial release: `trustguard.Client` for `POST /v1/evaluate` with typed request/response models, attachment encoding, and `*APIError`.
- Nested findings (`FindingSource` / `FindingSignal` / `FindingOutcome` / `Evidence`) and `Status` / `IsBlocked()` response.
