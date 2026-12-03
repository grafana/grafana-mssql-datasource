package mssql

import (
	"fmt"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/stretchr/testify/assert"

	"github.com/grafana/grafana-mssql-datasource/pkg/mssql/utils"
)

func TestTransformQueryError(t *testing.T) {
	transformer := &utils.MSSQLQueryResultTransformer{}

	logger := backend.NewLoggerWith("logger", "mssql.test")

	t.Run("Should not return a connection error", func(t *testing.T) {
		err := fmt.Errorf("Unable to open tcp connection with host 'localhost:5000': dial tcp: connection refused")
		resultErr := transformer.TransformQueryError(logger, err)
		errorText := resultErr.Error()
		assert.NotEqual(t, err, resultErr)
		assert.NotContains(t, errorText, "Unable to open tcp connection with host")
		assert.Contains(t, errorText, "failed to connect to server")
	})

	t.Run("Should return a non-connection error unmodified", func(t *testing.T) {
		err := fmt.Errorf("normal error")
		resultErr := transformer.TransformQueryError(logger, err)
		assert.Equal(t, err, resultErr)
		assert.ErrorIs(t, err, resultErr)
	})
}
