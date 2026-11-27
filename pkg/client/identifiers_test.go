package client

import (
	"testing"

	"github.com/danvergara/dblab/pkg/drivers"
	"github.com/stretchr/testify/require"
)

func TestSanitizeIdentifierByDriver(t *testing.T) {
	tests := []struct {
		name    string
		queryer databaseQuerier
		input   string
		want    string
	}{
		{name: "sqlite", queryer: &sqlite{}, input: `odd"name`, want: `"odd""name"`},
		{name: "postgres", queryer: &postgres{}, input: `odd"name`, want: `"odd""name"`},
		{name: "mysql", queryer: &mysql{}, input: "odd`name", want: "`odd``name`"},
		{name: "mssql", queryer: &mssql{}, input: "odd]name", want: "[odd]]name]"},
		{name: "oracle", queryer: &oracle{}, input: `odd"name`, want: `"odd""name"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.queryer.SanitizeIdentifier(tt.input))
		})
	}
}

func TestContentQueryQuotesIdentifiersForEachDriver(t *testing.T) {
	tests := []struct {
		name    string
		driver  string
		queryer databaseQuerier
		want    string
	}{
		{
			name:    "postgres",
			driver:  drivers.Postgres,
			queryer: &postgres{},
			want:    `SELECT * FROM "my schema"."order details" LIMIT 7 OFFSET 3;`,
		},
		{
			name:    "mysql",
			driver:  drivers.MySQL,
			queryer: &mysql{},
			want:    "SELECT * FROM `order details` LIMIT 7 OFFSET 3;",
		},
		{
			name:    "sqlite",
			driver:  drivers.SQLite,
			queryer: &sqlite{},
			want:    `SELECT * FROM "order details" LIMIT 7 OFFSET 3;`,
		},
		{
			name:    "mssql",
			driver:  drivers.SQLServer,
			queryer: &mssql{},
			want:    "SELECT * FROM [my schema].[order details] ORDER BY (SELECT NULL) OFFSET 3 ROWS FETCH NEXT 7 ROWS ONLY",
		},
		{
			name:    "oracle",
			driver:  drivers.Oracle,
			queryer: &oracle{},
			want:    `SELECT * FROM "my schema"."order details" OFFSET 3 ROWS FETCH NEXT 7 ROWS ONLY`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := contentQuery(tt.driver, tt.queryer, "my schema", "order details", 7, 3)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestMySQLMetadataQueriesQuoteIdentifiers(t *testing.T) {
	queryer := &mysql{}
	table := TableRef{Name: "order details"}

	query, args, err := queryer.TableStructure(table)
	require.NoError(t, err)
	require.Equal(t, "DESCRIBE `order details`;", query)
	require.Empty(t, args)

	query, args, err = queryer.Indexes(table)
	require.NoError(t, err)
	require.Equal(t, "SHOW INDEX FROM `order details`", query)
	require.Empty(t, args)
}

// TestMetadataQueriesDoNotQuoteCatalogNames pins down why SQL Server and Oracle only sanitize the content query. Both
// read the name as data in a catalog lookup rather than splintering it into the statement as an identifier, so quoting
// it there would search for a name that includes the quotes.
func TestMetadataQueriesDoNotQuoteCatalogNames(t *testing.T) {
	table := TableRef{Schema: "my schema", Name: "order details"}

	// SQL Server passes the name to OBJECT_ID as a string literal.
	mssqlQuery, mssqlArgs, err := (&mssql{}).TableStructure(table)
	require.NoError(t, err)
	require.Contains(t, mssqlQuery, "OBJECT_ID('order details')")
	require.Empty(t, mssqlArgs)
	require.NotContains(t, mssqlQuery, "[order details]")

	// SQL Server also binds names as values in the constraints, indexes and view-definition lookups.
	mssqlQuery, mssqlArgs, err = (&mssql{}).Constraints(table)
	require.NoError(t, err)
	require.Contains(t, mssqlQuery, "@p1")
	require.Contains(t, mssqlArgs, "order details")

	// Oracle binds the upper-cased name against ALL_TAB_COLUMNS; quoting it would compare against a quoted value.
	oracleQuery, oracleArgs, err := (&oracle{}).TableStructure(table)
	require.NoError(t, err)
	require.Contains(t, oracleQuery, "ALL_TAB_COLUMNS")
	require.Contains(t, oracleArgs, "ORDER DETAILS")
	require.NotContains(t, oracleQuery, `"ORDER DETAILS"`)

	// Oracle folds an unquoted name to upper case, so the content query still needs the quotes to read back a name
	// that was created with them.
	require.Equal(t, `"my schema"."order details"`,
		(&oracle{}).SanitizeIdentifier("my schema")+"."+(&oracle{}).SanitizeIdentifier("order details"))
}

// TestPostgresViewDefinitionQuotesRegclassArgument pins the one metadata lookup that cannot bind a bare name: the
// regclass cast parses its argument as an identifier expression, so a name with a space only resolves when the
// bound literal already carries the quotes.
func TestPostgresViewDefinitionQuotesRegclassArgument(t *testing.T) {
	query, args, err := (&postgres{}).GetViewDefinition(ViewRef{Schema: "my schema", Name: "view details"})
	require.NoError(t, err)
	require.Contains(t, query, "pg_get_viewdef($1::text::regclass, true)")
	require.Equal(t, []any{`"my schema"."view details"`}, args)

	// Space-free names keep the shape they had before the quoting was added.
	query, args, err = (&postgres{}).GetViewDefinition(ViewRef{Schema: "public", Name: "plainview"})
	require.NoError(t, err)
	require.Contains(t, query, "pg_get_viewdef($1::text::regclass, true)")
	require.Equal(t, []any{`"public"."plainview"`}, args)
}

// TestOracleViewDefinitionBindsCatalogName pins the two things the ALL_VIEWS lookup has to get right. go-ora
// binds the numbered markers the rest of the Oracle queries use and not "?", and the name has to reach the
// catalog exactly as the caller read it, because Oracle stores a quoted name with the case it was written in
// while it folds an unquoted one to upper case on its own.
func TestOracleViewDefinitionBindsCatalogName(t *testing.T) {
	query, args, err := (&oracle{}).GetViewDefinition(ViewRef{Schema: "SAKILA", Name: "view details"})
	require.NoError(t, err)
	require.Equal(t,
		"SELECT TEXT AS view_definition FROM ALL_VIEWS WHERE OWNER = :1 AND VIEW_NAME = :2", query)
	require.NotContains(t, query, "?")
	require.Equal(t, []any{"SAKILA", "view details"}, args)

	// The owner is bound folded to upper case, matching every other Oracle catalog lookup.
	_, args, err = (&oracle{}).GetViewDefinition(ViewRef{Schema: "sakila", Name: "ORDINARY_VIEW"})
	require.NoError(t, err)
	require.Equal(t, []any{"SAKILA", "ORDINARY_VIEW"}, args)
}
