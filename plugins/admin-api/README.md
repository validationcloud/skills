# Validation Cloud Admin API

A Claude Code plugin for working with the **Validation Cloud Node API Admin
API** (`/admin/v1`). Ask Claude in plain English to:

- **Call** the API — manage RPC endpoints (create, list, get, delete, enable,
  disable), check your plan and compute-unit quota, read usage, list supported
  chains, and look up compute-unit costs.
- **Explore** the API — get accurate answers and ready-to-paste `curl` /
  JavaScript / Python / Go snippets, grounded in the bundled OpenAPI spec.
- **Scaffold** a client — drop a small, dependency-light Admin API client into
  your TypeScript, Python, or Go project.

## Setup

Follow the install steps in the [top-level README](../../README.md), then set
up your credentials below.

### Get your Admin API key

Generate an admin API key at
[app.validationcloud.io/api-keys](https://app.validationcloud.io/api-keys).
Admin API keys require a **Scale** or **Enterprise** plan
([details](https://docs.validationcloud.io/v1/about/admin-api-keys)).

Add the key to your shell profile (`~/.zshrc`, `~/.bashrc`, etc.) so it
persists across sessions:

```bash
echo 'export VC_ADMIN_KEY=<YOUR_ADMIN_KEY>' >> ~/.zshrc
source ~/.zshrc
```

Set the key **before** starting your AI tool. If it's already running, restart
it after sourcing.

## Use with other agents (not Claude Code)

The skill works with any assistant that can read files and run `bash` —
nothing here is Claude-only except the plugin install above. To use it
elsewhere:

1. `git clone https://github.com/validationcloud/skills` (skip
   `/plugin install`).
2. Have your agent read
   [`skills/admin-api/AGENTS.md`](skills/admin-api/AGENTS.md) — the portable
   entrypoint — and `skills/admin-api/SKILL.md` for the full instructions.
3. Set the env vars and call the runner directly:
   ```bash
   export SKILL_DIR="$(pwd)/skills/admin-api"
   export VC_ADMIN_KEY=<YOUR_ADMIN_KEY>
   bash "$SKILL_DIR/scripts/call.sh" GET /account
   ```

Requires `bash` and `curl`; `jq` is optional (pretty-prints responses).
The same OpenAPI spec, references, and client templates apply.

### Key scopes

Admin keys are team-bound and carry a scope:

- **READ** — all read endpoints (account, usage, chains, costs, list/get
  endpoints).
- **WRITE** — everything READ can do, plus creating, deleting, enabling, and
  disabling endpoints.

Ask Claude to "check my admin key" to see your key's scope.

## Usage examples

Just talk to Claude:

- "What's my compute-unit quota and how much have I used this cycle?"
- "List my RPC endpoints."
- "Create an Ethereum mainnet endpoint called `prod-eth`." *(WRITE scope
  required — Claude confirms before creating)*
- "Show my team's usage for the last week, by day."
- "How much does `eth_call` cost on Polygon mainnet?"
- "Give me a Python client for the Admin API and wire it into `src/vc.py`."

## Safety

- Your API key is never written to disk and never printed in full — Claude
  redacts keys and RPC secrets to the last 4 characters.
- Write operations (create / delete / enable / disable) require your explicit
  confirmation before they run. Deletes are irreversible.

## What's covered

The plugin is built from the Admin API's OpenAPI spec
(`skills/admin-api/references/openapi.json`). Capabilities **not** in the Admin
API — admin-key issuance/rotation, per-endpoint request/latency metrics, and
audit logs — are managed in the Validation Cloud **web dashboard**.

---

Made by Validation Cloud · https://validationcloud.io
