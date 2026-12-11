package form_test

import (
	"reflect"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/stretchr/testify/assert"

	"github.com/danvergara/dblab/pkg/command"
	"github.com/danvergara/dblab/pkg/drivers"
	"github.com/danvergara/dblab/pkg/form"
)

func TestIsEmpty(t *testing.T) {
	var cases = []struct {
		name   string
		given  command.Options
		wanted bool
	}{
		{
			name:   "total empty",
			given:  command.Options{},
			wanted: true,
		},
		{
			name: "ignoring ssl",
			given: command.Options{
				SSL: "disable",
			},
			wanted: true,
		},
		{
			name: "ignoring theme",
			given: command.Options{
				Theme: "cyberpunk",
			},
			wanted: true,
		},
		{
			name: "not empty",
			given: command.Options{
				Driver: "postgres",
				Host:   "localhost",
				Port:   "5432",
				User:   "user",
				Pass:   "password",
				DBName: "users",
			},
			wanted: false,
		},
		{
			name: "not empty for sqlite3",
			given: command.Options{
				Driver: "postgres",
				DBName: "users",
			},
			wanted: false,
		},
		{
			name: "not empty with url",
			given: command.Options{
				URL: "postgres://user:password@host:port/db?sslmode=mode",
			},
			wanted: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			actual := form.IsEmpty(tc.given)

			assert.Equal(t, tc.wanted, actual)
		})
	}
}

func TestBuildForm(t *testing.T) {
	cases := []struct {
		name   string
		inputs []string
		wanted command.Options
	}{
		{
			name: "postgres - ssl disable and default limit",
			inputs: []string{
				"",          // driver: postgres
				"localhost", // host
				"5432",      // port
				"postgres",  // username
				"secret",    // password
				"mydb",      // database
				"",          // limit: empty -> default 100
				"public",    // schema
				"",          // ssl: disable
			},
			wanted: command.Options{
				Driver: drivers.Postgres,
				Host:   "localhost",
				Port:   "5432",
				User:   "postgres",
				Pass:   "secret",
				DBName: "mydb",
				Limit:  100,
				Schema: "public",
				SSL:    "disable",
			},
		},
		{
			name: "postgres - ssl require",
			inputs: []string{
				"",               // driver: postgres
				"localhost",      // host
				"5432",           // port
				"postgres",       // username
				"secret",         // password
				"mydb",           // database
				"50",             // limit
				"public",         // schema
				"j",              // ssl: require
				"/cert.pem",      // ssl cert
				"/key.pem",       // ssl key
				"sslpass",        // ssl password
				"/root-cert.pem", // ssl root cert
			},
			wanted: command.Options{
				Driver:      drivers.Postgres,
				Host:        "localhost",
				Port:        "5432",
				User:        "postgres",
				Pass:        "secret",
				DBName:      "mydb",
				Limit:       50,
				Schema:      "public",
				SSL:         "require",
				SSLCert:     "/cert.pem",
				SSLKey:      "/key.pem",
				SSLPassword: "sslpass",
				SSLRootcert: "/root-cert.pem",
			},
		},
		{
			name: "mysql - ssl false",
			inputs: []string{
				"j",         // driver: mysql
				"127.0.0.1", // host
				"3306",      // port
				"root",      // username
				"pass",      // password
				"shop",      // database
				"25",        // limit
				"j",         // ssl: false
			},
			wanted: command.Options{
				Driver: drivers.MySQL,
				Host:   "127.0.0.1",
				Port:   "3306",
				User:   "root",
				Pass:   "pass",
				DBName: "shop",
				Limit:  25,
				SSL:    "false",
			},
		},
		{
			name: "mysql - ssl preferred",
			inputs: []string{
				"j",         // driver: mysql
				"127.0.0.1", // host
				"3306",      // port
				"root",      // username
				"pass",      // password
				"shop",      // database
				"25",        // limit
				"jjj",       // ssl: preferred
				"/ca.pem",   // ssl cert
			},
			wanted: command.Options{
				Driver:  drivers.MySQL,
				Host:    "127.0.0.1",
				Port:    "3306",
				User:    "root",
				Pass:    "pass",
				DBName:  "shop",
				Limit:   25,
				SSL:     "preferred",
				SSLCert: "/ca.pem",
			},
		},
		{
			name: "sqlite",
			inputs: []string{
				"jj",           // driver: sqlite
				"/tmp/test.db", // file path
				"200",          // limit
			},
			wanted: command.Options{
				Driver: drivers.SQLite,
				URL:    "file:/tmp/test.db",
				Limit:  200,
			},
		},
		{
			name: "oracle - ssl disable",
			inputs: []string{
				"jjj",       // driver: oracle
				"localhost", // host
				"1521",      // port
				"system",    // username
				"oracle",    // password
				"xe",        // database
				"100",       // limit
				"HR",        // schema
				"j",         // ssl: disable
			},
			wanted: command.Options{
				Driver: drivers.Oracle,
				Host:   "localhost",
				Port:   "1521",
				User:   "system",
				Pass:   "oracle",
				DBName: "xe",
				Limit:  100,
				Schema: "HR",
				SSL:    "disable",
			},
		},
		{
			name: "oracle - ssl enable",
			inputs: []string{
				"jjj",         // driver: oracle
				"localhost",   // host
				"1521",        // port
				"system",      // username
				"oracle",      // password
				"xe",          // database
				"100",         // limit
				"HR",          // schema
				"",            // ssl: enable
				"/trace.log",  // trace file
				"true",        // ssl verify
				"/opt/wallet", // wallet
			},
			wanted: command.Options{
				Driver:    drivers.Oracle,
				Host:      "localhost",
				Port:      "1521",
				User:      "system",
				Pass:      "oracle",
				DBName:    "xe",
				Limit:     100,
				Schema:    "HR",
				SSL:       "enable",
				TraceFile: "/trace.log",
				SSLVerify: "true",
				Wallet:    "/opt/wallet",
			},
		},
		{
			name: "sqlserver - ssl disable",
			inputs: []string{
				"jjjj",      // driver: sqlserver
				"localhost", // host
				"1433",      // port
				"sa",        // username
				"pass123",   // password
				"master",    // database
				"100",       // limit
				"dbo",       // schema
				"j",         // ssl: disable
			},
			wanted: command.Options{
				Driver: drivers.SQLServer,
				Host:   "localhost",
				Port:   "1433",
				User:   "sa",
				Pass:   "pass123",
				DBName: "master",
				Limit:  100,
				Schema: "dbo",
				SSL:    "disable",
			},
		},
		{
			name: "sqlserver - ssl strict",
			inputs: []string{
				"jjjj",      // driver: sqlserver
				"localhost", // host
				"1433",      // port
				"sa",        // username
				"pass123",   // password
				"master",    // database
				"100",       // limit
				"dbo",       // schema
				"",          // ssl: strict
				"j",         // trust server certificate: false
			},
			wanted: command.Options{
				Driver:                 drivers.SQLServer,
				Host:                   "localhost",
				Port:                   "1433",
				User:                   "sa",
				Pass:                   "pass123",
				DBName:                 "master",
				Limit:                  100,
				Schema:                 "dbo",
				SSL:                    "strict",
				TrustServerCertificate: "false",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var opts command.Options

			f := form.BuildForm(&opts)
			execCmd(f, f.Init())

			for _, input := range tc.inputs {
				for _, r := range input {
					_, cmd := f.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
					execCmd(f, cmd)
				}
				_, cmd := f.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
				execCmd(f, cmd)
			}

			assert.Equal(t, huh.StateCompleted, f.State)
			assert.Equal(t, tc.wanted, opts)
		})
	}
}

func TestBuildFormLimitValidation(t *testing.T) {
	cases := []struct {
		name      string
		limit     string
		wantedErr string
	}{
		{
			name:      "non-numeric limit",
			limit:     "abc",
			wantedErr: "limit must be a number",
		},
		{
			name:      "zero limit",
			limit:     "0",
			wantedErr: "limit greater than 0",
		},
		{
			name:      "negative limit",
			limit:     "-5",
			wantedErr: "limit greater than 0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var opts command.Options

			f := form.BuildForm(&opts)
			execCmd(f, f.Init())

			inputs := []string{
				"jj",           // driver: sqlite
				"/tmp/test.db", // file path
				tc.limit,       // invalid limit
			}
			for _, input := range inputs {
				for _, r := range input {
					_, cmd := f.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
					execCmd(f, cmd)
				}
				_, cmd := f.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
				execCmd(f, cmd)
			}

			assert.Equal(t, huh.StateNormal, f.State)
			if assert.NotEmpty(t, f.Errors()) {
				assert.EqualError(t, f.Errors()[0], tc.wantedErr)
			}
		})
	}
}

func execCmd(f *huh.Form, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	fnName := runtime.FuncForPC(reflect.ValueOf(cmd).Pointer()).Name()
	if strings.Contains(fnName, "bubbles") {
		return
	}
	msg := cmd()
	if msg == nil {
		return
	}
	v := reflect.ValueOf(msg)
	if v.Kind() == reflect.Slice && v.Type().Elem() == reflect.TypeOf((tea.Cmd)(nil)) {
		for i := range v.Len() {
			execCmd(f, v.Index(i).Interface().(tea.Cmd))
		}
		return
	}
	if v.Type().PkgPath() == "charm.land/huh/v2" {
		_, next := f.Update(msg)
		execCmd(f, next)
	}
}
