package client

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/danvergara/dblab/pkg/command"
	"github.com/danvergara/dblab/pkg/drivers"
)

// TestOracleViewDefinitionPreservesCatalogNames drives the Oracle view definition lookup against a real
// instance. Oracle stores a quoted name exactly as it was written, so a view created as "view details" is
// listed by the catalog under that casing and only resolves when the lookup binds the name unchanged. The
// lookup also has to use the numbered markers go-ora binds, unlike the "?" squirrel emits by default.
// Both are checked through ViewMetadata, and a view created with an ordinary name is checked to make sure
// the upper case Oracle folds it to still resolves.
//
// danvergara/sakila publishes no Oracle image, so the shared suite cannot carry an Oracle case and this
// test brings up its own instance. It stays out of the default run because it starts that instance once
// per DB_DRIVER leg; run it directly:
//
//	DBLAB_TEST_ORACLE=1 go test -count=1 -run TestOracleViewDefinitionPreservesCatalogNames ./pkg/client
func TestOracleViewDefinitionPreservesCatalogNames(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration tests in short mode.")
	}

	if os.Getenv("DBLAB_TEST_ORACLE") == "" {
		t.Skip("set DBLAB_TEST_ORACLE=1 to run the Oracle integration test.")
	}

	ctx := context.Background()

	ctr, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "gvenzl/oracle-free:23-slim",
			ExposedPorts: []string{"1521/tcp"},
			Env: map[string]string{
				"ORACLE_PASSWORD":   "Sakila2026",
				"APP_USER":          "sakila",
				"APP_USER_PASSWORD": "sakila",
			},
			WaitingFor: wait.ForLog("DATABASE IS READY TO USE!").WithStartupTimeout(8 * time.Minute),
		},
		Started: true,
	})
	require.NoError(t, err)
	testcontainers.CleanupContainer(t, ctr)

	host, err := ctr.Host(ctx)
	require.NoError(t, err)
	mappedPort, err := ctr.MappedPort(ctx, "1521")
	require.NoError(t, err)

	c, err := New(command.Options{
		Driver: drivers.Oracle,
		User:   "sakila",
		Pass:   "sakila",
		Host:   host,
		Port:   mappedPort.Port(),
		DBName: "FREEPDB1",
		Schema: "SAKILA",
		SSL:    "disable",
		Limit:  100,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, c.DB().Close()) })

	for _, statement := range []string{
		`CREATE TABLE "order details" (id NUMBER)`,
		`INSERT INTO "order details" (id) VALUES (1)`,
		`CREATE VIEW "view details" AS SELECT id FROM "order details"`,
		`CREATE TABLE ordinary_table (id NUMBER)`,
		`INSERT INTO ordinary_table (id) VALUES (1)`,
		`CREATE VIEW ordinary_view AS SELECT id FROM ordinary_table`,
	} {
		_, err = c.DB().Exec(statement)
		require.NoError(t, err)
	}

	tableMetadata, err := c.Metadata(TableRef{Schema: "SAKILA", Name: "order details"})
	require.NoError(t, err)
	require.Equal(t, [][]string{{"1"}}, tableMetadata.TableContent.Rows)

	viewMetadata, err := c.ViewMetadata(ViewRef{Schema: "SAKILA", Name: "view details"})
	require.NoError(t, err)
	require.Equal(t, [][]string{{"1"}}, viewMetadata.TableContent.Rows)
	require.Len(t, viewMetadata.ViewDef.Rows, 1)
	require.Len(t, viewMetadata.ViewDef.Rows[0], 1)
	require.Contains(t, viewMetadata.ViewDef.Rows[0][0], "order details")

	// An ordinary name is folded to upper case by Oracle itself, so the catalog, the catalog walk and the
	// definition lookup all agree without any case handling on our side.
	catalog, err := c.Catalog(ctx)
	require.NoError(t, err)
	entityNames := make(map[string]string)
	for _, node := range catalog.Children {
		for _, child := range node.Children {
			entityNames[child.EntityName] = child.Type
		}
	}
	require.Equal(t, "table", entityNames["ORDINARY_TABLE"])
	require.Equal(t, "view", entityNames["ORDINARY_VIEW"])

	tableMetadata, err = c.Metadata(TableRef{Schema: "SAKILA", Name: "ORDINARY_TABLE"})
	require.NoError(t, err)
	require.Equal(t, [][]string{{"1"}}, tableMetadata.TableContent.Rows)
	require.NotEmpty(t, tableMetadata.Structure.Rows)

	viewMetadata, err = c.ViewMetadata(ViewRef{Schema: "SAKILA", Name: "ORDINARY_VIEW"})
	require.NoError(t, err)
	require.Equal(t, [][]string{{"1"}}, viewMetadata.TableContent.Rows)
	require.Len(t, viewMetadata.ViewDef.Rows, 1)
	require.Len(t, viewMetadata.ViewDef.Rows[0], 1)
	// ALL_VIEWS.TEXT holds the statement as it was written, so the unquoted name in it keeps its case.
	require.Contains(t, viewMetadata.ViewDef.Rows[0][0], "ordinary_table")
}
