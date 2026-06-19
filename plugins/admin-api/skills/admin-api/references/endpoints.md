# Admin API endpoint reference

Complete reference for every operation on the Validation Cloud Node API Admin
API. The machine-readable contract is `references/openapi.json` (OpenAPI 3.1);
this file is the human-readable companion.

**Base:** all paths below are relative to `<host>/admin/v1`.
**Auth:** every endpoint requires `Authorization: ApiKey vc_adm_...`.
**Scopes:** keys carry a `READ` or `WRITE` scope. Read operations need `READ`;
write operations (create / delete / enable / disable) need `WRITE`.

All examples use `call.sh` (in `../scripts/`), which reads `$VC_ADMIN_KEY` and
`$VC_ADMIN_BASE_URL`. You can equally use raw `curl`.

---

## GET /health — liveness & auth check

Confirms the key is valid and reveals its scope. The cheapest way to test a key.

```bash
call.sh GET /health
```

Response (`200`):
```json
{ "status": "ok", "team_id": "team_abc123", "scope": "READ" }
```

---

## GET /account — plan, quota, and billing cycle

```bash
call.sh GET /account
```

Response (`200`):
```json
{
  "plan": "Scale",
  "cu_quota": 10000000,
  "cu_used": 234567,
  "cu_remaining": 9765433,
  "unlimited": false,
  "billing_cycle_start": "2026-06-01T00:00:00Z",
  "billing_cycle_end": "2026-07-01T00:00:00Z"
}
```

- `cu_*` are compute units for the current billing cycle. `cu_remaining` never
  goes negative (clamped to 0).
- When `unlimited` is `true`, the plan has no CU cap and the `cu_quota` /
  `cu_remaining` fields are omitted from the response (only `cu_used` is
  reported).

---

## GET /chains — supported chains and networks

Lists everything you can create an endpoint on. Use this to discover valid
`chain` / `network` values for `POST /endpoints`.

```bash
call.sh GET /chains
```

Response (`200`):
```json
{
  "chains": [
    {
      "name": "ethereum",
      "display_name": "Ethereum",
      "iso": "ETH",
      "wss": true,
      "networks": [
        { "name": "mainnet", "display_name": "Mainnet", "is_archive": false, "description": "" },
        { "name": "sepolia", "display_name": "Sepolia", "is_archive": false, "description": "" }
      ]
    }
  ]
}
```

- `name` (chain) and the network `name` are the exact identifiers to pass when
  creating an endpoint.
- `wss` indicates whether the chain offers a WebSocket URL.
- A network's `is_archive` / `description` are omitted when `false` / empty.

---

## GET /compute-unit-costs — CU price list

The full per-method compute-unit price list across all chains/networks.

```bash
call.sh GET /compute-unit-costs
```

Response (`200`):
```json
{
  "compute_unit_costs": [
    { "chain": "ethereum", "network": "mainnet", "protocol": "evm", "method": "eth_call", "cu_cost": 26 },
    { "chain": "ethereum", "network": "mainnet", "protocol": "evm", "method": "eth_chainId", "cu_cost": 1 }
  ]
}
```

This is a large list. To find a specific method, pipe through jq:
```bash
call.sh GET /compute-unit-costs | jq '.compute_unit_costs[] | select(.method=="eth_call")'
```

---

## GET /endpoints — list your endpoints

```bash
call.sh GET /endpoints
```

Response (`200`):
```json
{
  "endpoints": [
    {
      "id": "ep_abc123",
      "name": "my-eth-mainnet",
      "chain": "ethereum",
      "network": "mainnet",
      "enabled": true,
      "api_key": "De8l30py...",
      "urls": {
        "https": "https://mainnet.ethereum.validationcloud.io/v1/De8l30py...",
        "wss": "wss://mainnet.ethereum.validationcloud.io/v1/wss/De8l30py..."
      }
    }
  ]
}
```

> The `api_key` and `urls` contain the live RPC secret for that endpoint. Treat
> them as secrets — do not paste them into shared logs or chats.

---

## POST /endpoints — create an endpoint  ⚠️ WRITE

Creates a new RPC endpoint. Requires a `WRITE`-scoped key.

```bash
call.sh POST /endpoints '{"name":"my-eth-mainnet","chain":"ethereum","network":"mainnet"}'
```

Body fields (all required):

| field     | description                                          |
|-----------|------------------------------------------------------|
| `name`    | human-readable label for the endpoint                |
| `chain`   | chain identifier from `GET /chains` (e.g. `ethereum`)|
| `network` | network identifier from `GET /chains` (e.g. `mainnet`)|

Response (`201`) is a single endpoint object (same shape as in the list above).

Errors worth noting: `endpoint_limit_reached` (plan cap hit),
`invalid_request` (unknown chain/network), `plan_not_eligible`. See
`errors.md`.

---

## GET /endpoints/{id} — get one endpoint

```bash
call.sh GET /endpoints/ep_abc123
```

Returns a single endpoint object, or `404 not_found` if the id is unknown.

---

## DELETE /endpoints/{id} — delete an endpoint  ⚠️ WRITE (destructive)

Permanently deletes the endpoint and invalidates its RPC key. Requires `WRITE`.

```bash
call.sh DELETE /endpoints/ep_abc123
```

Response (`204`, empty body). **Irreversible** — confirm with the user first.
Historical usage for a deleted endpoint remains readable via
`GET /endpoints/{id}/usage`.

---

## POST /endpoints/{id}/enable — enable an endpoint  ⚠️ WRITE

Re-enables a disabled endpoint. Idempotent (enabling an enabled endpoint is a
no-op success). Requires `WRITE`.

```bash
call.sh POST /endpoints/ep_abc123/enable
```

Returns the updated endpoint object with `"enabled": true`.

---

## POST /endpoints/{id}/disable — disable an endpoint  ⚠️ WRITE

Disables an endpoint without deleting it; the RPC key stops serving traffic but
the endpoint and its config are retained. Idempotent. Requires `WRITE`.

```bash
call.sh POST /endpoints/ep_abc123/disable
```

Returns the updated endpoint object with `"enabled": false`.

---

## GET /usage — team-wide compute-unit usage

Aggregate CU usage across all of the team's endpoints, as a time series.

```bash
call.sh GET "/usage?from=2026-06-01T00:00:00Z&to=2026-06-17T00:00:00Z&granularity=DAY"
```

Query params (all optional):

| param         | values / format                | default                         |
|---------------|--------------------------------|---------------------------------|
| `from`        | RFC3339 timestamp              | start of current billing cycle  |
| `to`          | RFC3339 timestamp              | now                             |
| `granularity` | `HOUR` `DAY` `WEEK` `MONTH`    | `DAY`                           |

Response (`200`):
```json
{
  "from": "2026-06-01T00:00:00Z",
  "to": "2026-06-17T00:00:00Z",
  "compute_units": 234567,
  "series": [
    { "time": "2026-06-01T00:00:00Z", "compute_units": 15234 },
    { "time": "2026-06-02T00:00:00Z", "compute_units": 18002 }
  ]
}
```

- `compute_units` (top level) is the total over the window.
- `series` is the per-bucket breakdown at the requested granularity.

---

## GET /endpoints/{id}/usage — per-endpoint usage

Same shape and query params as `GET /usage`, scoped to one endpoint. Works even
for a deleted endpoint id (historical data is retained).

```bash
call.sh GET "/endpoints/ep_abc123/usage?granularity=HOUR"
```
