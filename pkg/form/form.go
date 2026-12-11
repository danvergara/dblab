package form

import (
	"charm.land/huh/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/danvergara/dblab/pkg/command"
	"github.com/danvergara/dblab/pkg/drivers"
)

const (
	defaultLimit = 100
)

// Run runs the menus programs to introduced the required data to connect with a database.
func Run() (command.Options, error) {
	var opts command.Options
	form := BuildForm(&opts)
	if err := form.Run(); err != nil {
		return command.Options{}, err
	}
	if opts.Limit == 0 {
		opts.Limit = defaultLimit
	}
	if opts.Driver == drivers.SQLServer {
		opts.Encrypt = opts.SSL
	}

	return opts, nil
}

// BuildForm constructs the interactive form used to populate connection options.
func BuildForm(opts *command.Options) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Key("driver").
				Value(&opts.Driver).
				Title("Select the database driver:").
				Options(
					huh.NewOptions(drivers.Postgres, drivers.MySQL, drivers.SQLite, drivers.Oracle, drivers.SQLServer)...),
		),
		// WithHideFunc skips group if true
		standardGroup(opts),
		schemaGroup(opts),
		sqliteGroup(opts),
		sslGroup(opts),
		postgresSqlSslGroup(opts),
		// original implementation doesn't have mysql ssl options
		mysqlSslGroup(opts),
		oracleSslGroup(opts),
		sqlServerSslGroup(opts),
	)
}

// IsEmpty checks if the given options objects are empty.
func IsEmpty(opts command.Options) bool {
	return cmp.Equal(
		opts,
		command.Options{},
		cmpopts.IgnoreFields(
			command.Options{},
			"SSL",
			"Limit",
			"Socket",
			"SSLCert",
			"SSLKey",
			"SSLPassword",
			"SSLRootcert",
			"TraceFile",
			"SSLVerify",
			"Wallet",
			"TrustServerCertificate",
			"Theme",
		),
	)
}
