#!/usr/bin/env bash
#
# call.sh — thin, safe runner for the Validation Cloud Node API Admin API.
#
# Usage:
#   call.sh <METHOD> <PATH> [JSON_BODY]
#
#   METHOD     GET | POST | DELETE
#   PATH       a path under the Admin API, e.g. /account, /endpoints,
#              /endpoints/abc123/usage?granularity=DAY
#              (leading slash optional; do NOT include the /admin/v1 prefix)
#   JSON_BODY  optional raw JSON string for POST bodies
#
# Environment:
#   VC_ADMIN_KEY        required — admin API key, e.g. vc_adm_...
#   VC_ADMIN_BASE_URL   optional — override the host root (NOT including
#                       /admin/v1). Defaults to the Validation Cloud Admin API
#                       host. Most users never need to set this.
#
# Behaviour:
#   - Sends the "Authorization: ApiKey <key>" header the Admin API expects.
#   - Prints the HTTP status line, then the response body (pretty-printed via
#     jq when the body is JSON and jq is available).
#   - Never echoes the API key. The key only ever lives in the request header.
#   - Exits non-zero on HTTP >= 400 so callers can detect failures.
#
set -euo pipefail

# Host root only; the /admin/v1 prefix is appended below.
PROD_HOST="https://api.validationcloud.io"

err() { printf '%s\n' "$*" >&2; }

if [[ $# -lt 2 ]]; then
  err "usage: call.sh <METHOD> <PATH> [JSON_BODY]"
  exit 2
fi

method="$(printf '%s' "$1" | tr '[:lower:]' '[:upper:]')"
path="$2"
body="${3:-}"

if [[ -z "${VC_ADMIN_KEY:-}" ]]; then
  err "VC_ADMIN_KEY is not set. Export your admin key first:"
  err "  export VC_ADMIN_KEY=vc_adm_..."
  exit 3
fi

host="${VC_ADMIN_BASE_URL:-$PROD_HOST}"
host="${host%/}"                       # strip trailing slash
host="${host%/admin/v1}"               # tolerate a base that already includes the prefix
[[ "$path" == /* ]] || path="/$path"   # ensure leading slash
url="${host}/admin/v1${path}"

# Build curl args. -sS: quiet but show errors. -w appends the status code on its
# own line so we can split body from status without leaking anything sensitive.
curl_args=(-sS -X "$method"
  -H "Authorization: ApiKey ${VC_ADMIN_KEY}"
  -H "Accept: application/json"
  -w $'\n__HTTP_STATUS__:%{http_code}')

if [[ -n "$body" ]]; then
  curl_args+=(-H "Content-Type: application/json" --data "$body")
fi

raw="$(curl "${curl_args[@]}" "$url")"

# Split trailing status marker from the body.
status="${raw##*__HTTP_STATUS__:}"
payload="${raw%$'\n'__HTTP_STATUS__:*}"

err "HTTP ${status}  ${method} ${path}"

if command -v jq >/dev/null 2>&1 && printf '%s' "$payload" | jq -e . >/dev/null 2>&1; then
  printf '%s' "$payload" | jq .
else
  printf '%s\n' "$payload"
fi

if [[ "$status" =~ ^[45] ]]; then
  exit 1
fi
