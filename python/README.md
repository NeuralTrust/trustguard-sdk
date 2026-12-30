# TrustGuard Python SDK

[![PyPI](https://img.shields.io/pypi/v/trustguard-sdk)](https://pypi.org/project/trustguard-sdk/)
[Documentation](https://docs.neuraltrust.ai/sdks/trustguard/python) · [Node.js package](https://www.npmjs.com/package/@neuraltrust/trustguard-sdk) · [Go module](https://pkg.go.dev/github.com/NeuralTrust/trustguard-sdk/go) · [GitHub](https://github.com/NeuralTrust/trustguard-sdk)

Official Python client for the TrustGuard runtime evaluate API (`POST /v1/evaluate`). Configure a base URL and an API key, send the payload you want evaluated, and act on the verdict: TrustGuard detects, you enforce.

## Install

```bash
pip install trustguard-sdk
```

Requires Python 3.9+. The only dependency is `httpx`.

For post-quantum protection in transit, run on a Python linked against OpenSSL 3.5 or later. Its TLS then offers the hybrid key exchange `X25519MLKEM768` by default, so traffic recorded today cannot be decrypted later with a quantum computer. Check with `python -c "import ssl; print(ssl.OPENSSL_VERSION)"`. For example, Debian 12 (and images based on it) ships OpenSSL 3.0 and Debian 13 ships 3.5.

## Usage

```python
from trustguard import TrustGuard

client = TrustGuard("https://guard.neuraltrust.ai", api_key="YOUR_API_KEY")

response = client.guard({"input": "user text to evaluate"})
if response.is_blocked:
    # block the request
    ...

client.close()  # or use the context manager below
```

As a context manager:

```python
with TrustGuard("https://guard.neuraltrust.ai", api_key="YOUR_API_KEY") as client:
    response = client.guard({"input": "user text"})
```

### Async

```python
from trustguard import AsyncTrustGuard

async with AsyncTrustGuard("https://guard.neuraltrust.ai", api_key="YOUR_API_KEY") as client:
    response = await client.guard({"input": "user text"})
```

### Options

```python
response = client.guard(
    # A model response goes in an assistant message; {"input": ...} is read as the user's text.
    {"messages": [{"role": "assistant", "content": "model response"}]},
    direction="output",            # "input" (default) or "output"
    protocol="llm",                # "all" (default), "llm", "mcp", or "a2a"
    session_id="conversation-42",  # groups multi-turn traffic
    consumer_id="support-bot",     # the app or agent making the request
    attributes={
        "user": {"id": "user-7", "email": "alex@acme.com"},  # the end user
        "content_type": "text/plain",  # overrides the payload content type
    },
)
```

### Attachments

Documents are base64-encoded into `payload.attachments` for file-aware plugins (or pass a `url` for the server to fetch):

```python
from trustguard import Attachment

response = client.guard(
    {"input": "summarize this file"},
    attachments=[Attachment(filename="doc.pdf", content_type="application/pdf", data=pdf_bytes)],
)
```

### Response

| Field | Meaning |
|---|---|
| `status` | Most restrictive verdict: `allow`, `block`, `transform` or `report`. `is_blocked` is `True` when it is `block` |
| `findings` | Nested findings: `source` / `signal` / `outcome` / `evidence` (observational runs omit `signal`/`outcome`) |
| `transformed_payload` | The payload as rewritten by in-flight masking, `None` when untouched |
| `trace_id` / `request_id` | Correlation ids for TrustGuard telemetry |

### Errors

Non-2xx responses raise `TrustGuardAPIError` with `status_code`, `message`, `trace_id` and `request_id`. So does a 2xx without a verdict, which usually means `base_url` points at something other than TrustGuard. Transport failures (timeouts, connection errors) raise the underlying `httpx` exceptions. The default timeout is 10 seconds (`timeout=` to change it); pass `http_client=` to supply your own configured `httpx.Client` / `httpx.AsyncClient`.

## Documentation

The full guide is at [docs.neuraltrust.ai](https://docs.neuraltrust.ai/sdks/trustguard/python): setting up the collector
and its key, guarding input and output, configuration, the attributes
an evaluation carries, and troubleshooting. The [Evaluate API](https://docs.neuraltrust.ai/trustguard/api/evaluate)
is the contract every SDK wraps, and [SDKs](https://docs.neuraltrust.ai/sdks/overview) says when to reach
for TrustGuard and when for TrustGate.

The same client in other languages: [Node.js](https://www.npmjs.com/package/@neuraltrust/trustguard-sdk), [Go](https://pkg.go.dev/github.com/NeuralTrust/trustguard-sdk/go). Source, examples and issues:
[github.com/NeuralTrust/trustguard-sdk](https://github.com/NeuralTrust/trustguard-sdk).

## Development

```bash
pip install -e '.[dev]'
ruff check .
pytest
```
