"""
Validation Cloud Node API — Admin API client (Python).

Depends only on `requests`. Auth uses the `ApiKey` scheme:
`Authorization: ApiKey vc_adm_...`.

Usage:
    import os
    client = AdminApiClient(api_key=os.environ["VC_ADMIN_KEY"])
    account = client.get_account()
"""

from __future__ import annotations

from typing import Any, Optional

import requests

PROD_HOST = "https://api.validationcloud.io"


class AdminApiError(Exception):
    """Raised for any non-2xx response; carries the Admin API error code."""

    def __init__(self, status: int, code: str, message: str):
        super().__init__(f"[{status} {code}] {message}")
        self.status = status
        self.code = code


class AdminApiClient:
    def __init__(self, api_key: str, base_url: str = PROD_HOST, timeout: float = 30.0):
        if not api_key:
            raise ValueError("api_key is required")
        host = base_url.rstrip("/")
        if host.endswith("/admin/v1"):
            host = host[: -len("/admin/v1")]
        self._base = f"{host}/admin/v1"
        self._timeout = timeout
        self._session = requests.Session()
        self._session.headers.update(
            {"Authorization": f"ApiKey {api_key}", "Accept": "application/json"}
        )

    def _request(self, method: str, path: str, body: Optional[dict] = None) -> Any:
        resp = self._session.request(
            method, f"{self._base}{path}", json=body, timeout=self._timeout
        )
        data = resp.json() if resp.content else None
        if not resp.ok:
            err = (data or {}).get("error", {})
            raise AdminApiError(
                resp.status_code,
                err.get("code", "internal_error"),
                err.get("message", resp.reason),
            )
        return data

    @staticmethod
    def _usage_params(
        from_: Optional[str], to: Optional[str], granularity: Optional[str]
    ) -> dict:
        params = {}
        if from_:
            params["from"] = from_
        if to:
            params["to"] = to
        if granularity:
            params["granularity"] = granularity
        return params

    # --- read ---
    def health(self) -> dict:
        return self._request("GET", "/health")

    def get_account(self) -> dict:
        return self._request("GET", "/account")

    def list_chains(self) -> dict:
        return self._request("GET", "/chains")

    def list_cu_costs(self) -> dict:
        return self._request("GET", "/compute-unit-costs")

    def list_endpoints(self) -> dict:
        return self._request("GET", "/endpoints")

    def get_endpoint(self, endpoint_id: str) -> dict:
        return self._request("GET", f"/endpoints/{endpoint_id}")

    def get_usage(
        self,
        from_: Optional[str] = None,
        to: Optional[str] = None,
        granularity: Optional[str] = None,
    ) -> dict:
        params = self._usage_params(from_, to, granularity)
        q = ("?" + requests.compat.urlencode(params)) if params else ""
        return self._request("GET", f"/usage{q}")

    def get_endpoint_usage(
        self,
        endpoint_id: str,
        from_: Optional[str] = None,
        to: Optional[str] = None,
        granularity: Optional[str] = None,
    ) -> dict:
        params = self._usage_params(from_, to, granularity)
        q = ("?" + requests.compat.urlencode(params)) if params else ""
        return self._request("GET", f"/endpoints/{endpoint_id}/usage{q}")

    # --- write (requires a WRITE-scoped key) ---
    def create_endpoint(self, name: str, chain: str, network: str) -> dict:
        return self._request(
            "POST", "/endpoints", {"name": name, "chain": chain, "network": network}
        )

    def delete_endpoint(self, endpoint_id: str) -> None:
        self._request("DELETE", f"/endpoints/{endpoint_id}")

    def enable_endpoint(self, endpoint_id: str) -> dict:
        return self._request("POST", f"/endpoints/{endpoint_id}/enable")

    def disable_endpoint(self, endpoint_id: str) -> dict:
        return self._request("POST", f"/endpoints/{endpoint_id}/disable")
