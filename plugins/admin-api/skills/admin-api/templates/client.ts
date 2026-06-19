/**
 * Validation Cloud Node API — Admin API client (TypeScript).
 *
 * Zero-dependency client built on the global `fetch` (Node 18+ / browsers).
 * Auth uses the `ApiKey` scheme: `Authorization: ApiKey vc_adm_...`.
 *
 * Usage:
 *   const vc = new AdminApiClient({ apiKey: process.env.VC_ADMIN_KEY! });
 *   const account = await vc.getAccount();
 */

export type Granularity = "HOUR" | "DAY" | "WEEK" | "MONTH";

export interface AdminApiClientOptions {
  apiKey: string;
  /** Host root, e.g. https://api.validationcloud.io. Defaults to production. */
  baseUrl?: string;
}

export interface Account {
  plan: string;
  cu_quota: number;
  cu_used: number;
  cu_remaining: number;
  unlimited: boolean;
  billing_cycle_start: string;
  billing_cycle_end: string;
}

export interface EndpointURLs {
  https: string;
  wss: string;
}

export interface Endpoint {
  id: string;
  name: string;
  chain: string;
  network: string;
  enabled: boolean;
  api_key: string;
  urls: EndpointURLs;
}

export interface CreateEndpointRequest {
  name: string;
  chain: string;
  network: string;
}

export interface UsagePoint {
  time: string;
  compute_units: number;
}

export interface Usage {
  from: string;
  to: string;
  compute_units: number;
  series: UsagePoint[];
}

export interface UsageQuery {
  from?: string; // RFC3339
  to?: string; // RFC3339
  granularity?: Granularity;
}

export interface Network {
  name: string;
  display_name: string;
  is_archive: boolean;
  description: string;
}

export interface Chain {
  name: string;
  display_name: string;
  iso: string;
  wss: boolean;
  networks: Network[];
}

export interface CuCost {
  chain: string;
  network: string;
  protocol: string;
  method: string;
  cu_cost: number;
}

export interface Health {
  status: string;
  team_id: string;
  scope: "READ" | "WRITE";
}

/** Thrown for any non-2xx response; carries the Admin API error code. */
export class AdminApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message);
    this.name = "AdminApiError";
  }
}

const PROD_HOST = "https://api.validationcloud.io";

export class AdminApiClient {
  private readonly apiKey: string;
  private readonly base: string;

  constructor(opts: AdminApiClientOptions) {
    if (!opts.apiKey) throw new Error("apiKey is required");
    this.apiKey = opts.apiKey;
    const host = (opts.baseUrl ?? PROD_HOST).replace(/\/+$/, "").replace(/\/admin\/v1$/, "");
    this.base = `${host}/admin/v1`;
  }

  private async request<T>(method: string, path: string, body?: unknown): Promise<T> {
    const res = await fetch(`${this.base}${path}`, {
      method,
      headers: {
        Authorization: `ApiKey ${this.apiKey}`,
        Accept: "application/json",
        ...(body ? { "Content-Type": "application/json" } : {}),
      },
      body: body ? JSON.stringify(body) : undefined,
    });

    const text = await res.text();
    const data = text ? JSON.parse(text) : undefined;

    if (!res.ok) {
      const err = data?.error ?? {};
      throw new AdminApiError(res.status, err.code ?? "internal_error", err.message ?? res.statusText);
    }
    return data as T;
  }

  private qs(q?: Record<string, string | undefined>): string {
    if (!q) return "";
    const params = new URLSearchParams();
    for (const [k, v] of Object.entries(q)) if (v != null) params.set(k, v);
    const s = params.toString();
    return s ? `?${s}` : "";
  }

  // --- read ---
  health = () => this.request<Health>("GET", "/health");
  getAccount = () => this.request<Account>("GET", "/account");
  listChains = () => this.request<{ chains: Chain[] }>("GET", "/chains");
  listCuCosts = () => this.request<{ compute_unit_costs: CuCost[] }>("GET", "/compute-unit-costs");
  listEndpoints = () => this.request<{ endpoints: Endpoint[] }>("GET", "/endpoints");
  getEndpoint = (id: string) => this.request<Endpoint>("GET", `/endpoints/${id}`);
  getUsage = (q?: UsageQuery) => this.request<Usage>("GET", `/usage${this.qs(q as Record<string, string>)}`);
  getEndpointUsage = (id: string, q?: UsageQuery) =>
    this.request<Usage>("GET", `/endpoints/${id}/usage${this.qs(q as Record<string, string>)}`);

  // --- write (requires a WRITE-scoped key) ---
  createEndpoint = (req: CreateEndpointRequest) => this.request<Endpoint>("POST", "/endpoints", req);
  deleteEndpoint = (id: string) => this.request<void>("DELETE", `/endpoints/${id}`);
  enableEndpoint = (id: string) => this.request<Endpoint>("POST", `/endpoints/${id}/enable`);
  disableEndpoint = (id: string) => this.request<Endpoint>("POST", `/endpoints/${id}/disable`);
}
