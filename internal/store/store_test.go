package store

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/clash-prism/clash-prism/internal/mihomo"
)

func TestDeltaAccountingPreventsDoubleCounting(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "traffic.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	now := time.Now()
	nodeMap := map[string]string{"HK 01": "Provider A"}

	// First snapshot of conn-1: 1000 down, 200 up
	err = st.IngestConnections([]mihomo.ConnectionItem{
		{
			ID:       "conn-1",
			Upload:   200,
			Download: 1000,
			Chains:   []string{"HK 01", "PROXY"},
			Rule:     "DOMAIN-SUFFIX",
			RulePayload: "github.com",
			Metadata: mihomo.ConnectionMetadata{
				Host:    "api.github.com",
				Process: "Safari",
				Network: "tcp",
			},
		},
	}, nodeMap, now)
	if err != nil {
		t.Fatal(err)
	}

	// Second snapshot of same conn-1: cumulative 1600 down, 350 up -> delta must be +600 / +150, NOT +1600!
	err = st.IngestConnections([]mihomo.ConnectionItem{
		{
			ID:       "conn-1",
			Upload:   350,
			Download: 1600,
			Chains:   []string{"HK 01", "PROXY"},
			Rule:     "DOMAIN-SUFFIX",
			RulePayload: "github.com",
			Metadata: mihomo.ConnectionMetadata{
				Host:    "api.github.com",
				Process: "Safari",
				Network: "tcp",
			},
		},
	}, nodeMap, now.Add(2*time.Second))
	if err != nil {
		t.Fatal(err)
	}

	ov, err := st.QueryOverview(Range24h, false, now.Add(3*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if ov.TotalDownload != 1600 || ov.TotalUpload != 350 || ov.TotalConnections != 1 {
		t.Fatalf("double counting detected! got down=%d up=%d conns=%d", ov.TotalDownload, ov.TotalUpload, ov.TotalConnections)
	}

	apps, err := st.QueryBreakdown("app", Range24h, true, "", 10, now.Add(3*time.Second))
	if err != nil || len(apps) != 1 || apps[0].Name != "Safari" {
		t.Fatalf("unexpected apps breakdown: %+v, err=%v", apps, err)
	}

	csvData, err := st.ExportCSV(Range24h, false, now.Add(3*time.Second))
	if err != nil || !strings.Contains(csvData, "github.com") {
		t.Fatalf("unexpected CSV export: %q, err=%v", csvData, err)
	}
}
