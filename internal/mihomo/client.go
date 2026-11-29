package mihomo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

var (
	ErrUnauthorized = errors.New("mihomo controller unauthorized")
	ErrUnsupported  = errors.New("endpoint unsupported by mihomo core")
)

type TrafficSample struct {
	Up   int64 `json:"up"`
	Down int64 `json:"down"`
}

type MemorySample struct {
	Inuse   int64 `json:"inuse"`
	OSLimit int64 `json:"oslimit"`
}

type VersionInfo struct {
	Version string `json:"version"`
	Meta    bool   `json:"meta"`
}

type CoreConfig struct {
	Mode string `json:"mode"`
	Tun  *struct {
		Enable bool `json:"enable"`
	} `json:"tun"`
}

type ConnectionMetadata struct {
	Network         string `json:"network"`
	Type            string `json:"type"`
	SourceIP        string `json:"sourceIP"`
	DestinationIP   string `json:"destinationIP"`
	SourcePort      string `json:"sourcePort"`
	DestinationPort string `json:"destinationPort"`
	Host            string `json:"host"`
	Process         string `json:"process"`
	ProcessPath     string `json:"processPath"`
}

type ConnectionItem struct {
	ID          string             `json:"id"`
	Metadata    ConnectionMetadata `json:"metadata"`
	Upload      int64              `json:"upload"`
	Download    int64              `json:"download"`
	Start       string             `json:"start"`
	Chains      []string           `json:"chains"`
	Rule        string             `json:"rule"`
	RulePayload string             `json:"rulePayload"`
}

type ConnectionsSnapshot struct {
	DownloadTotal int64            `json:"downloadTotal"`
	UploadTotal   int64            `json:"uploadTotal"`
	Memory        int64            `json:"memory"`
	Connections   []ConnectionItem `json:"connections"`
}

type ProviderSubInfo struct {
	Upload   int64 `json:"Upload"`
	Download int64 `json:"Download"`
	Total    int64 `json:"Total"`
	Expire   int64 `json:"Expire"`
}

type ProxyProvider struct {
	Name             string           `json:"name"`
	Type             string           `json:"type"`
	VehicleType      string           `json:"vehicleType"`
	Proxies          []ProxyNode      `json:"proxies"`
	SubscriptionInfo *ProviderSubInfo `json:"subscriptionInfo"`
}

// Client communicates read-only with a Mihomo / Clash controller API.
type Client struct {
	endpoint string
	secret   string
	baseHTTP string
	baseWS   string
	httpCli  *http.Client
	wsDialer *websocket.Dialer
}

func NewClient(endpoint, secret string) *Client {
	baseHTTP, baseWS, dialCtx := buildDialContext(endpoint)
	tr := &http.Transport{
		DialContext:         dialCtx,
		MaxIdleConns:        8,
		IdleConnTimeout:     60 * time.Second,
		DisableCompression:  false,
		ForceAttemptHTTP2:   false,
	}
	return &Client{
		endpoint: endpoint,
		secret:   secret,
		baseHTTP: strings.TrimRight(baseHTTP, "/"),
		baseWS:   strings.TrimRight(baseWS, "/"),
		httpCli: &http.Client{
			Transport: tr,
			Timeout:   5 * time.Second,
		},
		wsDialer: &websocket.Dialer{
			NetDialContext:   dialCtx,
			HandshakeTimeout: 5 * time.Second,
		},
	}
}

func (c *Client) Endpoint() string {
	return c.endpoint
}

func (c *Client) Close() {
	if tr, ok := c.httpCli.Transport.(*http.Transport); ok {
		tr.CloseIdleConnections()
	}
}

func (c *Client) getJSON(ctx context.Context, path string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseHTTP+path, nil)
	if err != nil {
		return err
	}
	if c.secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.secret)
	}
	resp, err := c.httpCli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return ErrUnauthorized
	}
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusNotImplemented {
		return ErrUnsupported
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return fmt.Errorf("mihomo %s returned %d: %s", path, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}

func (c *Client) GetVersion(ctx context.Context) (VersionInfo, error) {
	var v VersionInfo
	err := c.getJSON(ctx, "/version", &v)
	return v, err
}

func (c *Client) GetConfigs(ctx context.Context) (CoreConfig, error) {
	var cfg CoreConfig
	err := c.getJSON(ctx, "/configs", &cfg)
	return cfg, err
}

func (c *Client) GetProxies(ctx context.Context) (map[string]ProxyNode, error) {
	var wrap struct {
		Proxies map[string]ProxyNode `json:"proxies"`
	}
	err := c.getJSON(ctx, "/proxies", &wrap)
	return wrap.Proxies, err
}

func (c *Client) GetProviders(ctx context.Context) (map[string]ProxyProvider, error) {
	var wrap struct {
		Providers map[string]ProxyProvider `json:"providers"`
	}
	err := c.getJSON(ctx, "/providers/proxies", &wrap)
	return wrap.Providers, err
}

func (c *Client) GetConnections(ctx context.Context) (ConnectionsSnapshot, error) {
	var snap ConnectionsSnapshot
	err := c.getJSON(ctx, "/connections", &snap)
	return snap, err
}

func (c *Client) dialWS(ctx context.Context, path string) (*websocket.Conn, error) {
	u, err := url.Parse(c.baseWS + path)
	if err != nil {
		return nil, err
	}
	headers := http.Header{}
	if c.secret != "" {
		headers.Set("Authorization", "Bearer "+c.secret)
	}
	conn, resp, err := c.wsDialer.DialContext(ctx, u.String(), headers)
	if err != nil {
		if resp != nil && (resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden) {
			return nil, ErrUnauthorized
		}
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return nil, ErrUnsupported
		}
		return nil, err
	}
	return conn, nil
}

// StreamTraffic opens a single WebSocket to /traffic and invokes onSample per message.
func (c *Client) StreamTraffic(ctx context.Context, onSample func(TrafficSample)) error {
	conn, err := c.dialWS(ctx, "/traffic")
	if err != nil {
		return err
	}
	defer conn.Close()

	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	for {
		_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		_, data, err := conn.ReadMessage()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		var s TrafficSample
		if json.Unmarshal(data, &s) == nil {
			onSample(s)
		}
	}
}

// StreamMemory opens a single WebSocket to /memory and invokes onSample per message.
func (c *Client) StreamMemory(ctx context.Context, onSample func(MemorySample)) error {
	conn, err := c.dialWS(ctx, "/memory")
	if err != nil {
		return err
	}
	defer conn.Close()

	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	for {
		_ = conn.SetReadDeadline(time.Now().Add(15 * time.Second))
		_, data, err := conn.ReadMessage()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		var s MemorySample
		if json.Unmarshal(data, &s) == nil {
			onSample(s)
		}
	}
}
