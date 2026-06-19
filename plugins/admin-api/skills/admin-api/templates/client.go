// Package vcadmin is a client for the Validation Cloud Node API Admin API.
//
// Auth uses the ApiKey scheme: "Authorization: ApiKey vc_adm_...".
//
// Usage:
//
//	c := vcadmin.New(os.Getenv("VC_ADMIN_KEY"))
//	acct, err := c.GetAccount(ctx)
package vcadmin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const prodHost = "https://api.validationcloud.io"

// Error carries the Admin API error code for any non-2xx response.
type Error struct {
	Status  int
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("[%d %s] %s", e.Status, e.Code, e.Message)
}

type Client struct {
	apiKey string
	base   string
	http   *http.Client
}

// Option configures the Client.
type Option func(*Client)

// WithBaseURL overrides the host root (default production). Pass the host root,
// with or without a trailing /admin/v1.
func WithBaseURL(host string) Option {
	return func(c *Client) {
		host = strings.TrimRight(host, "/")
		host = strings.TrimSuffix(host, "/admin/v1")
		c.base = host + "/admin/v1"
	}
}

// WithHTTPClient overrides the underlying *http.Client.
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.http = h } }

func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey: apiKey,
		base:   prodHost + "/admin/v1",
		http:   &http.Client{Timeout: 30 * time.Second},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var rdr *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	} else {
		rdr = bytes.NewReader(nil)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rdr)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "ApiKey "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var env struct {
			Error Error `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&env)
		env.Error.Status = resp.StatusCode
		if env.Error.Code == "" {
			env.Error.Code = "internal_error"
		}
		return &env.Error
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

// Domain types -------------------------------------------------------------

type Account struct {
	Plan              string `json:"plan"`
	CUQuota           int64  `json:"cu_quota"`
	CUUsed            int64  `json:"cu_used"`
	CURemaining       int64  `json:"cu_remaining"`
	Unlimited         bool   `json:"unlimited"`
	BillingCycleStart string `json:"billing_cycle_start"`
	BillingCycleEnd   string `json:"billing_cycle_end"`
}

type EndpointURLs struct {
	HTTPS string `json:"https"`
	WSS   string `json:"wss"`
}

type Endpoint struct {
	ID      string       `json:"id"`
	Name    string       `json:"name"`
	Chain   string       `json:"chain"`
	Network string       `json:"network"`
	Enabled bool         `json:"enabled"`
	APIKey  string       `json:"api_key"`
	URLs    EndpointURLs `json:"urls"`
}

type CreateEndpointRequest struct {
	Name    string `json:"name"`
	Chain   string `json:"chain"`
	Network string `json:"network"`
}

type UsagePoint struct {
	Time         string `json:"time"`
	ComputeUnits int64  `json:"compute_units"`
}

type Usage struct {
	From         string       `json:"from"`
	To           string       `json:"to"`
	ComputeUnits int64        `json:"compute_units"`
	Series       []UsagePoint `json:"series"`
}

type Network struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	IsArchive   bool   `json:"is_archive"`
	Description string `json:"description"`
}

type Chain struct {
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name"`
	ISO         string    `json:"iso"`
	WSS         bool      `json:"wss"`
	Networks    []Network `json:"networks"`
}

type CUCost struct {
	Chain    string `json:"chain"`
	Network  string `json:"network"`
	Protocol string `json:"protocol"`
	Method   string `json:"method"`
	CUCost   int64  `json:"cu_cost"`
}

type Health struct {
	Status string `json:"status"`
	TeamID string `json:"team_id"`
	Scope  string `json:"scope"`
}

// UsageQuery holds optional usage filters. Zero values are omitted.
type UsageQuery struct {
	From        string // RFC3339
	To          string // RFC3339
	Granularity string // HOUR | DAY | WEEK | MONTH
}

func (q UsageQuery) encode() string {
	v := url.Values{}
	if q.From != "" {
		v.Set("from", q.From)
	}
	if q.To != "" {
		v.Set("to", q.To)
	}
	if q.Granularity != "" {
		v.Set("granularity", q.Granularity)
	}
	if s := v.Encode(); s != "" {
		return "?" + s
	}
	return ""
}

// Read ---------------------------------------------------------------------

func (c *Client) Health(ctx context.Context) (*Health, error) {
	var h Health
	return &h, c.do(ctx, http.MethodGet, "/health", nil, &h)
}

func (c *Client) GetAccount(ctx context.Context) (*Account, error) {
	var a Account
	return &a, c.do(ctx, http.MethodGet, "/account", nil, &a)
}

func (c *Client) ListChains(ctx context.Context) ([]Chain, error) {
	var out struct {
		Chains []Chain `json:"chains"`
	}
	return out.Chains, c.do(ctx, http.MethodGet, "/chains", nil, &out)
}

func (c *Client) ListCUCosts(ctx context.Context) ([]CUCost, error) {
	var out struct {
		ComputeUnitCosts []CUCost `json:"compute_unit_costs"`
	}
	return out.ComputeUnitCosts, c.do(ctx, http.MethodGet, "/compute-unit-costs", nil, &out)
}

func (c *Client) ListEndpoints(ctx context.Context) ([]Endpoint, error) {
	var out struct {
		Endpoints []Endpoint `json:"endpoints"`
	}
	return out.Endpoints, c.do(ctx, http.MethodGet, "/endpoints", nil, &out)
}

func (c *Client) GetEndpoint(ctx context.Context, id string) (*Endpoint, error) {
	var e Endpoint
	return &e, c.do(ctx, http.MethodGet, "/endpoints/"+id, nil, &e)
}

func (c *Client) GetUsage(ctx context.Context, q UsageQuery) (*Usage, error) {
	var u Usage
	return &u, c.do(ctx, http.MethodGet, "/usage"+q.encode(), nil, &u)
}

func (c *Client) GetEndpointUsage(ctx context.Context, id string, q UsageQuery) (*Usage, error) {
	var u Usage
	return &u, c.do(ctx, http.MethodGet, "/endpoints/"+id+"/usage"+q.encode(), nil, &u)
}

// Write (requires a WRITE-scoped key) --------------------------------------

func (c *Client) CreateEndpoint(ctx context.Context, req CreateEndpointRequest) (*Endpoint, error) {
	var e Endpoint
	return &e, c.do(ctx, http.MethodPost, "/endpoints", req, &e)
}

func (c *Client) DeleteEndpoint(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/endpoints/"+id, nil, nil)
}

func (c *Client) EnableEndpoint(ctx context.Context, id string) (*Endpoint, error) {
	var e Endpoint
	return &e, c.do(ctx, http.MethodPost, "/endpoints/"+id+"/enable", nil, &e)
}

func (c *Client) DisableEndpoint(ctx context.Context, id string) (*Endpoint, error) {
	var e Endpoint
	return &e, c.do(ctx, http.MethodPost, "/endpoints/"+id+"/disable", nil, &e)
}
