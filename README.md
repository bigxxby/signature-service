# Signature Service (Go)

REST API service for managing signature devices and signing transaction data according to the coding challenge specification.

## Implemented requirements

- Create signature devices with supported algorithms: `RSA` and `ECC`
- Generate key pair on device creation
- Keep `signature_counter` internal and strictly monotonically increasing per device
- Build signed payload in required format:
  - `<signature_counter>_<data_to_be_signed>_<last_signature_base64_encoded>`
- Base case (`signature_counter == 0`) uses `base64(device.id)` as `last_signature`
- Sign secured payload and return:
  - `counter` (counter value used for this signature)
  - `signature` (base64-encoded signature)
  - `signed_data`
- List and retrieve resources via REST API (devices and generated signatures)
- Concurrency-safe in-memory storage implementation

## API

### Create device

`POST /devices`

Request example:

```json
{
  "algorithm": "RSA",
  "label": "POS Terminal #7"
}
```

Optional field: `id`.

### List devices

`GET /devices`

### Get device

`GET /devices/{deviceId}`

### Sign transaction

`POST /devices/{deviceId}/signatures`

Request example:

```json
{
  "data": "invoice-123"
}
```

Response example:

```json
{
  "counter": 0,
  "signature": "<signature_base64>",
  "signed_data": "0_invoice-123_<last_signature_base64>"
}
```

### List signatures for a device

`GET /devices/{deviceId}/signatures`

Response example:

```json
[
  {
    "counter": 0,
    "signature": "<signature_base64>",
    "signed_data": "0_invoice-123_<last_signature_base64>"
  }
]
```

### Get one signature by counter

`GET /devices/{deviceId}/signatures/{counter}`

## Run

```bash
go run ./cmd/server
```

The server listens on `:8080` by default.
Override with env var `HTTP_ADDR`.

## Tests

```bash
go test ./...
```

## Design notes

- `internal/crypto` contains signer abstraction and algorithm-specific implementations.
  - Easy extension: register a new algorithm signer in the registry.
- `internal/service` contains domain logic (`secured_data_to_be_signed`, counter update, chaining).
- `internal/repository` contains repository interface and in-memory implementation.
  - Repository abstraction allows future replacement with relational DB implementation.
- Per-device mutex ensures atomic read-update-write for counter and last signature during signing.

## AI tools disclosure

I used AI assistance (GitHub Copilot / Chat-based coding assistant) for:

- generating initial project scaffold and some boilerplate handlers,
- drafting tests and README structure,
- iterative refactoring and verification steps.

All outputs were manually reviewed and adjusted for correctness and specification compliance.
