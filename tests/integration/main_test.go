//go:build integration

package integration

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	_ "github.com/microsoft/go-mssqldb"
)

const host = "127.0.0.1"

type target struct {
	name string
	port int
}

var targets = []target{
	{"mssql-2017", 35617},
	{"mssql-2019", 35619},
	{"mssql-2022", 35622},
	{"mssql-2025", 35625},
}

var down map[string]error

func TestMain(m *testing.M) {
	if os.Getenv("REQUIRE_ALL_SERVERS") == "1" {
		if err := waitForTargets(2 * time.Minute); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else {
		down = probeTargets(context.Background())
		if len(down) == len(targets) {
			for _, tgt := range targets {
				fmt.Fprintf(os.Stderr, "target %s: %v\n", tgt.name, down[tgt.name])
			}
			fmt.Fprintln(os.Stderr, "Start them with: docker compose -f tests/integration/docker-compose.yaml up -d --wait")
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

func selectOne(ctx context.Context, tgt target) error {
	ctx, cancel := context.WithTimeoutCause(ctx, 5*time.Second, fmt.Errorf("select 1 on %s: attempt timed out after 5s", tgt.name))
	defer cancel()

	db, err := sql.Open("mssql", testDSN(tgt))
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer func() { _ = db.Close() }()

	var one int
	if err := db.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil {
		if cause := context.Cause(ctx); cause != nil {
			err = cause
		}
		return fmt.Errorf("select 1: %w", err)
	}
	return nil
}

func waitForTargets(timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for _, tgt := range targets {
		for {
			err := selectOne(context.Background(), tgt)
			if err == nil {
				break
			}
			select {
			case <-deadline.C:
				return fmt.Errorf("target %s: %w", tgt.name, err)
			case <-ticker.C:
			}
		}
	}
	return nil
}

func probeTargets(ctx context.Context) map[string]error {
	failed := make(map[string]error)
	for _, tgt := range targets {
		if err := selectOne(ctx, tgt); err != nil {
			failed[tgt.name] = err
		}
	}
	return failed
}

func forEachTarget(t *testing.T, f func(t *testing.T, tgt target)) {
	t.Helper()
	for _, tgt := range targets {
		t.Run(tgt.name, func(t *testing.T) {
			if err, ok := down[tgt.name]; ok {
				t.Skipf("target %s not up: %v", tgt.name, err)
			}
			f(t, tgt)
		})
	}
}

func testDSN(tgt target) string {
	return fmt.Sprintf("server=%s;port=%d;database=grafanatest;user id=grafana;password=Password!;encrypt=disable", host, tgt.port)
}

func setupDB(t testing.TB, tgt target) *sql.DB {
	t.Helper()
	db, err := sql.Open("mssql", testDSN(tgt))
	if err != nil {
		t.Fatalf("sql.Open(mssql, %s) error = %v, want nil", tgt.name, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func instanceSettings(tgt target) backend.DataSourceInstanceSettings {
	return backend.DataSourceInstanceSettings{
		URL:                     net.JoinHostPort(host, strconv.Itoa(tgt.port)),
		User:                    "grafana",
		Database:                "grafanatest",
		JSONData:                []byte(`{"encrypt":"disable"}`),
		DecryptedSecureJSONData: map[string]string{"password": "Password!"},
	}
}
