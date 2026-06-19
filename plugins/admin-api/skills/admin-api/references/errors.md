# Errors, scopes, and rate limits

## Error envelope

Every non-2xx response uses a consistent JSON envelope:

```json
{ "error": { "code": "invalid_request", "message": "from must be an RFC3339 timestamp" } }
```

- `code` is a stable machine-readable string (table below). Branch on `code`,
  not on `message`.
- `message` is a human-readable explanation and may change.

## Error codes

| `code`                   | HTTP | Meaning & typical fix                                                                 |
|--------------------------|------|---------------------------------------------------------------------------------------|
| `unauthorized`           | 401  | Missing/invalid key, or wrong scheme. Use `Authorization: ApiKey vc_adm_...` (not Bearer). |
| `forbidden`              | 403  | Key is valid but lacks the scope for this operation (e.g. a `READ` key calling a write). |
| `invalid_request`        | 400  | Malformed body or query — bad chain/network, non-RFC3339 timestamp, bad granularity.  |
| `not_found`              | 404  | Endpoint id doesn't exist (or isn't owned by this team).                              |
| `endpoint_limit_reached` | 409  | The plan's endpoint cap is reached. Delete an endpoint or upgrade the plan.           |
| `plan_not_eligible`      | 403  | The team's plan doesn't include this capability.                                      |
| `rate_limited`           | 429  | Too many requests — back off and retry. See below.                                    |
| `internal_error`         | 500  | Server-side error. Retry with backoff; if persistent, contact support.               |

## Scopes

Admin keys are **team-bound** and carry one scope:

- `READ` — all `GET` endpoints (`/health`, `/account`, `/chains`,
  `/compute-unit-costs`, `/endpoints`, `/endpoints/{id}`, `/usage`,
  `/endpoints/{id}/usage`).
- `WRITE` — everything `READ` can do, **plus** the mutating endpoints:
  `POST /endpoints`, `DELETE /endpoints/{id}`,
  `POST /endpoints/{id}/enable`, `POST /endpoints/{id}/disable`.

Calling a write endpoint with a `READ` key returns `403 forbidden`. Check a
key's scope with `GET /health` (the `scope` field).

## Rate limiting

The Admin API is rate-limited per key. On `429 rate_limited`, back off (honour a
`Retry-After` header if present) and retry. The `call.sh` runner does not retry
automatically — it surfaces the `429` and exits non-zero so you stay in control.

## Notes for safe automation

- Treat `DELETE /endpoints/{id}` as irreversible and confirm before issuing it.
- An endpoint's `api_key` / `urls` are live RPC secrets — never log them to a
  shared destination.
