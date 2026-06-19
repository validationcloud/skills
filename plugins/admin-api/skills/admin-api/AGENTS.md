# admin-api skill — agent-agnostic entrypoint

This skill is written for any coding assistant, not just Claude Code. The full
instructions live in [`SKILL.md`](./SKILL.md); this file is the portable on-ramp.

## What it does

Call, explore, and generate client code for the Validation Cloud **Node API
Admin API** (`/admin/v1`): manage RPC endpoints, read account plan / compute-unit
quota & usage, list supported chains, and look up compute-unit costs.

## One-time setup

1. **Locate the skill.** Set `SKILL_DIR` to the directory containing
   `SKILL.md` (this directory):
   ```bash
   export SKILL_DIR=/absolute/path/to/admin-api   # under Claude Code: "${CLAUDE_SKILL_DIR}"
   ```
2. **Provide the key.** The runner reads `$VC_ADMIN_KEY` and never takes the key
   on the command line:
   ```bash
   export VC_ADMIN_KEY=vc_adm_...
   ```
3. **Have the tools.** `bash` and `curl` are required; `jq` is optional (used to
   pretty-print and filter responses).

## Using it

- **Call the API:** `bash "$SKILL_DIR/scripts/call.sh" <METHOD> <PATH> [JSON_BODY]`
  (e.g. `bash "$SKILL_DIR/scripts/call.sh" GET /account`). Do not include the
  `/admin/v1` prefix — the runner adds it.
- **Answer questions / make snippets:** read `references/endpoints.md`,
  `references/openapi.json`, and `references/errors.md`.
- **Scaffold a client:** copy `templates/client.{ts,py,go}` into the user's repo.

## Portability notes

- No Claude-specific runtime is required. The only Claude-isms in `SKILL.md` are
  the `allowed-tools` frontmatter (ignored by other agents) and the `${SKILL_DIR}`
  convention documented above.
- `scripts/call.sh` depends only on `bash`/`curl`/`jq` and the `$VC_ADMIN_KEY`
  (and optional `$VC_ADMIN_BASE_URL`) environment variables.
- Read `references/` and `templates/` files on demand rather than preloading them.

See `SKILL.md` for the full safety rules (key redaction, confirm-before-write)
and the three operating modes (Call / Reference / Scaffold).
