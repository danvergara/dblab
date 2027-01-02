package client

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"testing"

	"github.com/jmoiron/sqlx"

	"github.com/danvergara/dblab/pkg/drivers"
)

func TestOracleSessionStatements(t *testing.T) {
	ctx := context.Background()
	db := sqlx.NewDb(sql.OpenDB(oracleTestConnector{}), drivers.Oracle)
	t.Cleanup(func() { _ = db.Close() })
	c := Client{db: db, driver: drivers.Oracle, databaseQuerier: newOracle("testdb", "", db)}

	schema, err := c.fetchActiveSchema(ctx)
	if err != nil || schema != "TEST_USER" {
		t.Fatalf("fetchActiveSchema returned %q, %v", schema, err)
	}
	c.SetSchema("APP_DATA")

	queries := []string{"SELECT 1 FROM DUAL", "UPDATE records SET value = 1"}
	results := 0
	for result := range c.AsyncQuery(ctx, queries, 2) {
		results++
		if result.Error != nil {
			t.Errorf("%s: %v", result.Query, result.Error)
		}
	}
	if results != len(queries) {
		t.Errorf("got %d query results, want %d", results, len(queries))
	}
}

type oracleTestConnector struct{}

func (oracleTestConnector) Connect(context.Context) (driver.Conn, error) {
	return &oracleTestSession{}, nil
}

func (oracleTestConnector) Driver() driver.Driver { return nil }

type oracleTestSession struct {
	driver.Conn
	schemaSet bool
}

func (*oracleTestSession) Close() error { return nil }

func (s *oracleTestSession) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	switch {
	case query == "ALTER SESSION SET CURRENT_SCHEMA = APP_DATA":
		s.schemaSet = true
	case query == "UPDATE records SET value = 1" && s.schemaSet:
		s.schemaSet = false
	default:
		return nil, fmt.Errorf("unexpected statement or session schema: %s", query)
	}
	return driver.RowsAffected(1), nil
}

func (s *oracleTestSession) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	switch {
	case query == "SELECT SYS_CONTEXT('USERENV', 'CURRENT_SCHEMA') FROM DUAL":
		return &oracleTestRow{value: "TEST_USER"}, nil
	case query == "SELECT 1 FROM DUAL" && s.schemaSet:
		s.schemaSet = false
		return &oracleTestRow{value: int64(1)}, nil
	default:
		return nil, fmt.Errorf("unexpected query or session schema: %s", query)
	}
}

type oracleTestRow struct {
	value driver.Value
}

func (*oracleTestRow) Columns() []string { return []string{"result"} }
func (*oracleTestRow) Close() error      { return nil }

func (r *oracleTestRow) Next(dest []driver.Value) error {
	if r.value == nil {
		return io.EOF
	}
	dest[0] = r.value
	r.value = nil
	return nil
}
