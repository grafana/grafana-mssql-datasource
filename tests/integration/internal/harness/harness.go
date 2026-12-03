//go:build integration

// Package harness builds plugin datasource instances for the integration tests.
package harness

import (
	"context"
	"strconv"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/grafana/grafana-plugin-sdk-go/config"

	"github.com/grafana/grafana-mssql-datasource/pkg/mssql"
)

// GrafanaConfigContext returns ctx with a Grafana config that sets the SQL row limit to rowLimit.
func GrafanaConfigContext(ctx context.Context, rowLimit int64) context.Context {
	cfg := config.NewGrafanaCfg(map[string]string{
		config.SQLRowLimit:                      strconv.FormatInt(rowLimit, 10),
		config.SQLMaxOpenConnsDefault:           "100",
		config.SQLMaxIdleConnsDefault:           "100",
		config.SQLMaxConnLifetimeSecondsDefault: "14400",
		config.UserFacingDefaultError:           "please inspect Grafana server log for details",
	})
	return config.WithGrafanaConfig(ctx, cfg)
}

// Datasource is a plugin instance that handles queries and health checks.
type Datasource interface {
	backend.QueryDataHandler
	backend.CheckHealthHandler
	instancemgmt.InstanceDisposer
}

// NewDatasource creates a plugin instance for settings and disposes of it when the test ends.
func NewDatasource(t testing.TB, settings backend.DataSourceInstanceSettings, rowLimit int64) Datasource {
	t.Helper()
	inst, err := mssql.NewInstanceSettings(log.DefaultLogger)(GrafanaConfigContext(t.Context(), rowLimit), settings)
	if err != nil {
		t.Fatalf("NewInstanceSettings(%s) error = %v, want nil", settings.URL, err)
	}
	ds, ok := inst.(Datasource)
	if !ok {
		t.Fatalf("NewInstanceSettings(%s) = %T, want Datasource", settings.URL, inst)
	}
	t.Cleanup(ds.Dispose)
	return ds
}
