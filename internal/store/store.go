package store

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/clash-prism/clash-prism/internal/mihomo"
	_ "modernc.org/sqlite"
)

type TimeRange string

const (
	Range24h TimeRange = "24h"
	Range7d  TimeRange = "7d"
	Range30d TimeRange = "30d"
	RangeAll TimeRange = "all"
)

type OverviewStats struct {
	TotalDownload    int64          `json:"totalDownload"`
	TotalUpload      int64          `json:"totalUpload"`
	ProxyDownload    int64          `json:"proxyDownload"`
	ProxyUpload      int64          `json:"proxyUpload"`
	DirectDownload   int64          `json:"directDownload"`
	DirectUpload     int64          `json:"directUpload"`
	TotalConnections int64          `json:"totalConnections"`
	UniqueApps       int            `json:"uniqueApps"`
	UniqueDomains    int            `json:"uniqueDomains"`
	Series           []SeriesBucket `json:"series"`
}

type SeriesBucket struct {
	BucketTS int64 `json:"ts"`
	Download int64 `json:"download"`
	Upload   int64 `json:"upload"`
}

type TrafficRankRow struct {
	Name        string `json:"name"`
	Download    int64  `json:"download"`
	Upload      int64  `json:"upload"`
	Total       int64  `json:"total"`
	Connections int64  `json:"connections"`
	Extra       string `json:"extra,omitempty"`
}

type AccessLogRow struct {
	ID           string `json:"id"`
	Timestamp    int64  `json:"ts"`
	AppName      string `json:"appName"`
	Host         string `json:"host"`
	DstIP        string `json:"dstIp"`
	Network      string `json:"network"`
	Rule         string `json:"rule"`
	Node         string `json:"node"`
	Subscription string `json:"subscription"`
	IsProxy      bool   `json:"isProxy"`
	Download     int64  `json:"download"`
	Upload       int64  `json:"upload"`
}

type connTrack struct {
	upload   int64
	download int64
	seenAt   int64
}

// Store persists traffic deltas and connection logs into Clash Prism's isolated SQLite database.
type Store struct {
	mu      sync.Mutex
	db      *sql.DB
	tracked map[string]connTrack
	pruned  time.Time
}

func Open(dbPath string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	if err := initSchema(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	return &Store{
		db:      db,
		tracked: make(map[string]connTrack),
		pruned:  time.Now(),
	}, nil
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil
	}
	err := s.db.Close()
	s.db = nil
	return err
}

func initSchema(db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS traffic_hourly (
	hour_ts INTEGER NOT NULL,
	app_name TEXT NOT NULL,
	domain TEXT NOT NULL,
	node TEXT NOT NULL,
	subscription TEXT NOT NULL,
	is_proxy INTEGER NOT NULL,
	upload INTEGER NOT NULL DEFAULT 0,
	download INTEGER NOT NULL DEFAULT 0,
	connections INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (hour_ts, app_name, domain, node, subscription, is_proxy)
);
CREATE INDEX IF NOT EXISTS idx_hourly_ts ON traffic_hourly(hour_ts);

CREATE TABLE IF NOT EXISTS access_logs (
	conn_id TEXT PRIMARY KEY,
	ts INTEGER NOT NULL,
	app_name TEXT NOT NULL,
	host TEXT NOT NULL,
	dst_ip TEXT NOT NULL,
	network TEXT NOT NULL,
	rule TEXT NOT NULL,
	node TEXT NOT NULL,
	subscription TEXT NOT NULL,
	is_proxy INTEGER NOT NULL,
	upload INTEGER NOT NULL DEFAULT 0,
	download INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_access_ts ON access_logs(ts DESC);
`
	_, err := db.Exec(schema)
	return err
}

// IngestConnections computes exact per-connection deltas so no connection is ever double-counted.
func (s *Store) IngestConnections(conns []mihomo.ConnectionItem, nodeToSub map[string]string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil || len(conns) == 0 {
		return nil
	}

	nowSec := now.Unix()
	hourTS := now.Truncate(time.Hour).Unix()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	hourlyStmt, err := tx.Prepare(`
INSERT INTO traffic_hourly (hour_ts, app_name, domain, node, subscription, is_proxy, upload, download, connections)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(hour_ts, app_name, domain, node, subscription, is_proxy)
DO UPDATE SET
	upload = upload + excluded.upload,
	download = download + excluded.download,
	connections = connections + excluded.connections
`)
	if err != nil {
		return err
	}
	defer hourlyStmt.Close()

	logStmt, err := tx.Prepare(`
INSERT INTO access_logs (conn_id, ts, app_name, host, dst_ip, network, rule, node, subscription, is_proxy, upload, download)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(conn_id)
DO UPDATE SET
	ts = excluded.ts,
	upload = excluded.upload,
	download = excluded.download
`)
	if err != nil {
		return err
	}
	defer logStmt.Close()

	activeSet := make(map[string]struct{}, len(conns))

	for _, c := range conns {
		if c.ID == "" {
			continue
		}
		activeSet[c.ID] = struct{}{}

		prev, existed := s.tracked[c.ID]
		var deltaUp, deltaDown int64
		var deltaConn int64
		if !existed {
			deltaUp = max0(c.Upload)
			deltaDown = max0(c.Download)
			deltaConn = 1
		} else {
			if c.Upload > prev.upload {
				deltaUp = c.Upload - prev.upload
			}
			if c.Download > prev.download {
				deltaDown = c.Download - prev.download
			}
		}

		s.tracked[c.ID] = connTrack{
			upload:   c.Upload,
			download: c.Download,
			seenAt:   nowSec,
		}

		if deltaUp == 0 && deltaDown == 0 && deltaConn == 0 {
			continue
		}

		appName := normalizeAppName(c.Metadata.Process, c.Metadata.ProcessPath)
		host := strings.TrimSpace(c.Metadata.Host)
		if host == "" {
			host = strings.TrimSpace(c.Metadata.DestinationIP)
		}
		if host == "" {
			host = "unknown"
		}
		domain := extractDomain(host)
		node, isProxy := primaryNode(c.Chains)
		subName := ""
		if nodeToSub != nil {
			subName = nodeToSub[node]
		}
		isProxyInt := 0
		if isProxy {
			isProxyInt = 1
		}
		ruleStr := c.Rule
		if c.RulePayload != "" {
			ruleStr = c.Rule + "(" + c.RulePayload + ")"
		}

		if _, err = hourlyStmt.Exec(hourTS, appName, domain, node, subName, isProxyInt, deltaUp, deltaDown, deltaConn); err != nil {
			return err
		}
		if _, err = logStmt.Exec(c.ID, nowSec, appName, host, c.Metadata.DestinationIP, c.Metadata.Network, ruleStr, node, subName, isProxyInt, c.Upload, c.Download); err != nil {
			return err
		}
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	// Evict closed connections from memory tracking map to keep RAM bounded
	for id, tr := range s.tracked {
		if _, alive := activeSet[id]; !alive && nowSec-tr.seenAt > 60 {
			delete(s.tracked, id)
		}
	}

	// Periodic pruning of access_logs to keep disk footprint modest (max 40,000 rows)
	if now.Sub(s.pruned) > 10*time.Minute {
		s.pruned = now
		_, _ = s.db.Exec(`DELETE FROM access_logs WHERE conn_id NOT IN (SELECT conn_id FROM access_logs ORDER BY ts DESC LIMIT 40000)`)
	}

	return nil
}

// TodayTotals returns today's locally tracked download & upload bytes (explicitly scoped to Today).
func (s *Store) TodayTotals(now time.Time) (download int64, upload int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return 0, 0
	}
	y, m, d := now.Local().Date()
	startOfDay := time.Date(y, m, d, 0, 0, 0, 0, time.Local).Unix()
	_ = s.db.QueryRow(`SELECT COALESCE(SUM(download),0), COALESCE(SUM(upload),0) FROM traffic_hourly WHERE hour_ts >= ?`, startOfDay).Scan(&download, &upload)
	return download, upload
}

func rangeCutoff(r TimeRange, now time.Time) int64 {
	switch r {
	case Range24h:
		return now.Add(-24 * time.Hour).Unix()
	case Range7d:
		return now.Add(-7 * 24 * time.Hour).Unix()
	case Range30d:
		return now.Add(-30 * 24 * time.Hour).Unix()
	case RangeAll:
		return 0
	default:
		return now.Add(-24 * time.Hour).Unix()
	}
}

func (s *Store) QueryOverview(r TimeRange, proxyOnly bool, now time.Time) (OverviewStats, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out OverviewStats
	if s.db == nil {
		return out, nil
	}
	cutoff := rangeCutoff(r, now)

	proxyFilter := ""
	if proxyOnly {
		proxyFilter = " AND is_proxy = 1"
	}

	row := s.db.QueryRow(`
SELECT
	COALESCE(SUM(download), 0),
	COALESCE(SUM(upload), 0),
	COALESCE(SUM(CASE WHEN is_proxy = 1 THEN download ELSE 0 END), 0),
	COALESCE(SUM(CASE WHEN is_proxy = 1 THEN upload ELSE 0 END), 0),
	COALESCE(SUM(CASE WHEN is_proxy = 0 THEN download ELSE 0 END), 0),
	COALESCE(SUM(CASE WHEN is_proxy = 0 THEN upload ELSE 0 END), 0),
	COALESCE(SUM(connections), 0),
	COUNT(DISTINCT app_name),
	COUNT(DISTINCT domain)
FROM traffic_hourly
WHERE hour_ts >= ?`+proxyFilter, cutoff)
	if err := row.Scan(
		&out.TotalDownload,
		&out.TotalUpload,
		&out.ProxyDownload,
		&out.ProxyUpload,
		&out.DirectDownload,
		&out.DirectUpload,
		&out.TotalConnections,
		&out.UniqueApps,
		&out.UniqueDomains,
	); err != nil {
		return out, err
	}

	rows, err := s.db.Query(`
SELECT hour_ts, COALESCE(SUM(download),0), COALESCE(SUM(upload),0)
FROM traffic_hourly
WHERE hour_ts >= ?`+proxyFilter+`
GROUP BY hour_ts
ORDER BY hour_ts ASC`, cutoff)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	for rows.Next() {
		var b SeriesBucket
		if err := rows.Scan(&b.BucketTS, &b.Download, &b.Upload); err == nil {
			out.Series = append(out.Series, b)
		}
	}
	if out.Series == nil {
		out.Series = []SeriesBucket{}
	}
	return out, nil
}

func (s *Store) QueryBreakdown(dimension string, r TimeRange, proxyOnly bool, search string, limit int, now time.Time) ([]TrafficRankRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return []TrafficRankRow{}, nil
	}

	col := ""
	switch dimension {
	case "app":
		col = "app_name"
	case "domain":
		col = "domain"
	case "node":
		col = "node"
	case "subscription":
		col = "subscription"
	default:
		return nil, fmt.Errorf("invalid breakdown dimension: %s", dimension)
	}

	if limit <= 0 || limit > 500 {
		limit = 100
	}
	cutoff := rangeCutoff(r, now)

	args := []any{cutoff}
	where := "WHERE hour_ts >= ?"
	if proxyOnly {
		where += " AND is_proxy = 1"
	}
	if dimension == "subscription" {
		where += " AND subscription != ''"
	}
	if q := strings.TrimSpace(search); q != "" {
		where += " AND LOWER(" + col + ") LIKE ?"
		args = append(args, "%"+strings.ToLower(q)+"%")
	}
	args = append(args, limit)

	query := fmt.Sprintf(`
SELECT %s, COALESCE(SUM(download),0), COALESCE(SUM(upload),0), COALESCE(SUM(connections),0)
FROM traffic_hourly
%s
GROUP BY %s
ORDER BY (SUM(download) + SUM(upload)) DESC
LIMIT ?`, col, where, col)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []TrafficRankRow{}
	for rows.Next() {
		var item TrafficRankRow
		if err := rows.Scan(&item.Name, &item.Download, &item.Upload, &item.Connections); err == nil {
			item.Total = item.Download + item.Upload
			result = append(result, item)
		}
	}
	return result, nil
}

func (s *Store) QueryAccessLog(search string, proxyOnly bool, limit int) ([]AccessLogRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return []AccessLogRow{}, nil
	}
	if limit <= 0 || limit > 500 {
		limit = 150
	}

	where := "WHERE 1=1"
	var args []any
	if proxyOnly {
		where += " AND is_proxy = 1"
	}
	if q := strings.TrimSpace(search); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		where += " AND (LOWER(app_name) LIKE ? OR LOWER(host) LIKE ? OR LOWER(node) LIKE ? OR LOWER(rule) LIKE ?)"
		args = append(args, like, like, like, like)
	}
	args = append(args, limit)

	rows, err := s.db.Query(`
SELECT conn_id, ts, app_name, host, dst_ip, network, rule, node, subscription, is_proxy, download, upload
FROM access_logs
`+where+`
ORDER BY ts DESC
LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []AccessLogRow{}
	for rows.Next() {
		var r AccessLogRow
		var isProxy int
		if err := rows.Scan(&r.ID, &r.Timestamp, &r.AppName, &r.Host, &r.DstIP, &r.Network, &r.Rule, &r.Node, &r.Subscription, &isProxy, &r.Download, &r.Upload); err == nil {
			r.IsProxy = isProxy != 0
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *Store) ExportCSV(r TimeRange, proxyOnly bool, now time.Time) (string, error) {
	rows, err := s.QueryBreakdown("domain", r, proxyOnly, "", 500, now)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Domain", "DownloadBytes", "UploadBytes", "TotalBytes", "Connections"})
	for _, row := range rows {
		_ = w.Write([]string{
			row.Name,
			fmt.Sprintf("%d", row.Download),
			fmt.Sprintf("%d", row.Upload),
			fmt.Sprintf("%d", row.Total),
			fmt.Sprintf("%d", row.Connections),
		})
	}
	w.Flush()
	return buf.String(), w.Error()
}

func (s *Store) ClearHistory() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil
	}
	s.tracked = make(map[string]connTrack)
	if _, err := s.db.Exec(`DELETE FROM traffic_hourly`); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM access_logs`)
	return err
}

func normalizeAppName(process, processPath string) string {
	p := strings.TrimSpace(process)
	if p == "" && processPath != "" {
		p = filepath.Base(processPath)
	}
	if p == "" {
		return "Unknown"
	}
	// Collapse macOS/Electron helper names into parent app when obvious
	for _, suffix := range []string{" Helper (Renderer)", " Helper (GPU)", " Helper (Plugin)", " Helper"} {
		if strings.HasSuffix(p, suffix) {
			p = strings.TrimSuffix(p, suffix)
			break
		}
	}
	return p
}

func extractDomain(host string) string {
	host = strings.TrimSpace(strings.ToLower(host))
	if host == "" {
		return "unknown"
	}
	// Keep IP literals intact
	if strings.Contains(host, ":") || isIPv4(host) {
		return host
	}
	parts := strings.Split(host, ".")
	if len(parts) <= 2 {
		return host
	}
	// Handle common two-level TLDs (co.uk, com.cn, etc.)
	last2 := parts[len(parts)-2] + "." + parts[len(parts)-1]
	switch last2 {
	case "co.uk", "com.cn", "net.cn", "org.cn", "co.jp", "com.hk", "com.tw", "com.au":
		if len(parts) >= 3 {
			return strings.Join(parts[len(parts)-3:], ".")
		}
	}
	return last2
}

func isIPv4(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return false
	}
	for _, p := range parts {
		if len(p) == 0 || len(p) > 3 {
			return false
		}
		for _, ch := range p {
			if ch < '0' || ch > '9' {
				return false
			}
		}
	}
	return true
}

func primaryNode(chains []string) (string, bool) {
	if len(chains) == 0 {
		return "DIRECT", false
	}
	// Mihomo chains are ordered [leaf_node, ..., root_group]
	leaf := strings.TrimSpace(chains[0])
	if leaf == "" {
		return "DIRECT", false
	}
	upper := strings.ToUpper(leaf)
	if upper == "DIRECT" || upper == "REJECT" || upper == "REJECT-DROP" || upper == "PASS" {
		return upper, false
	}
	return leaf, true
}

func max0(v int64) int64 {
	if v < 0 {
		return 0
	}
	return v
}

// ActiveOutboundNodes extracts top unique proxy nodes currently carrying active connections.
func ActiveOutboundNodes(conns []mihomo.ConnectionItem) []string {
	counts := map[string]int{}
	for _, c := range conns {
		node, isProxy := primaryNode(c.Chains)
		if isProxy {
			counts[node]++
		}
	}
	if len(counts) == 0 {
		return nil
	}
	type kv struct {
		k string
		v int
	}
	arr := make([]kv, 0, len(counts))
	for k, v := range counts {
		arr = append(arr, kv{k, v})
	}
	sort.Slice(arr, func(i, j int) bool {
		if arr[i].v != arr[j].v {
			return arr[i].v > arr[j].v
		}
		return arr[i].k < arr[j].k
	})
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		out = append(out, item.k)
	}
	return out
}
