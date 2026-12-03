//go:build integration && kerberos

package kerberos_test

import (
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/stretchr/testify/require"

	"github.com/grafana/grafana-mssql-datasource/tests/integration/internal/harness"
)

const labAddress = "sql.b.test:1433"

func requireLab(t *testing.T) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", labAddress, 5*time.Second)
	if err != nil {
		t.Fatalf("Kerberos lab not reachable at %s: %v\nRun the tests inside the lab with:\ndocker compose -f tests/integration/kerberos/compose.yaml --profile test run --build --rm test go test -tags integration,kerberos ./tests/integration/kerberos/...", labAddress, err)
	}
	_ = conn.Close()
}

func newDS(t *testing.T, user, password string, jsonData map[string]any) harness.Datasource {
	t.Helper()
	requireLab(t)

	merged := map[string]any{"database": "master", "encrypt": "disable"}
	for k, v := range jsonData {
		merged[k] = v
	}
	raw, err := json.Marshal(merged)
	require.NoError(t, err)

	settings := backend.DataSourceInstanceSettings{
		URL:      labAddress,
		User:     user,
		JSONData: raw,
	}
	if password != "" {
		settings.DecryptedSecureJSONData = map[string]string{"password": password}
	}

	return harness.NewDatasource(t, settings, 1000000)
}

func checkHealth(t *testing.T, ds harness.Datasource) *backend.CheckHealthResult {
	t.Helper()
	// CheckHealth reads User.Role without a nil check.
	res, err := ds.CheckHealth(harness.GrafanaConfigContext(t.Context(), 1000000), &backend.CheckHealthRequest{
		PluginContext: backend.PluginContext{User: &backend.User{Role: "Admin"}},
	})
	require.NoError(t, err)
	return res
}

func queryLogin(t *testing.T, ds harness.Datasource) (login, scheme string) {
	t.Helper()
	q, err := json.Marshal(map[string]any{
		"rawSql": "SELECT SUSER_SNAME() AS login, auth_scheme FROM sys.dm_exec_connections WHERE session_id = @@SPID",
		"format": "table",
		"refId":  "A",
	})
	require.NoError(t, err)

	resp, err := ds.QueryData(harness.GrafanaConfigContext(t.Context(), 1000000), &backend.QueryDataRequest{
		PluginContext: backend.PluginContext{User: &backend.User{Role: "Admin"}},
		Queries:       []backend.DataQuery{{RefID: "A", JSON: q, TimeRange: backend.TimeRange{From: time.Now().Add(-time.Hour), To: time.Now()}}},
	})
	require.NoError(t, err)
	r, ok := resp.Responses["A"]
	require.True(t, ok, "no response for refId A")
	require.NoError(t, r.Error)
	require.Len(t, r.Frames, 1)
	require.Len(t, r.Frames[0].Fields, 2)

	l, ok := r.Frames[0].Fields[0].ConcreteAt(0)
	require.True(t, ok)
	s, ok := r.Frames[0].Fields[1].ConcreteAt(0)
	require.True(t, ok)
	login, ok = l.(string)
	require.True(t, ok, "login is %T, want string", l)
	scheme, ok = s.(string)
	require.True(t, ok, "auth_scheme is %T, want string", s)
	return login, scheme
}
