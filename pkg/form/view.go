package form

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/huh/v2"
	"github.com/danvergara/dblab/pkg/command"
	"github.com/danvergara/dblab/pkg/drivers"
)

type fileURIValue struct {
	target *string
}

func (f *fileURIValue) Get() string {
	return strings.TrimPrefix(*f.target, "file:")
}

func (f *fileURIValue) Set(v string) {
	v = strings.TrimSpace(v)
	if v != "" && !strings.HasPrefix(v, "file:") {
		v = "file:" + v
	}
	*f.target = v
}

type limitAccessor struct {
	target *uint
}

func (l *limitAccessor) Get() string {
	if *l.target == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(*l.target), 10)
}

func (l *limitAccessor) Set(v string) {
	v = strings.TrimSpace(v)
	if v == "" {
		*l.target = defaultLimit
		return
	}
	if n, err := strconv.ParseUint(v, 10, 64); err == nil {
		*l.target = uint(n)
	}
}

var sslMode = map[string][]string{
	drivers.Postgres:  {"disable", "require", "verify-full", "verify-ca"},
	drivers.MySQL:     {"true", "false", "skip-verify", "preferred"},
	drivers.Oracle:    {"enable", "disable"},
	drivers.SQLServer: {"strict", "disable", "false", "true"},
}

func newInlineInput(title, placeholder string, charLimit int, value *string) *huh.Input {
	return huh.NewInput().
		Title(title).
		Placeholder(placeholder).
		Prompt(": ").
		Inline(true).
		CharLimit(charLimit).
		Value(value)
}

func getStandardFields(opts *command.Options) []huh.Field {
	return []huh.Field{
		newInlineInput("Host", "Host", 200, &opts.Host),
		newInlineInput("Port", "Port", 200, &opts.Port),
		newInlineInput("Username", "Username", 200, &opts.User),
		newInlineInput("Password", "Password", 200, &opts.Pass).
			EchoMode(huh.EchoModePassword),
		newInlineInput("Database", "Database", 200, &opts.DBName),
		getLimitInput(&opts.Limit),
	}
}

func standardGroup(opts *command.Options) *huh.Group {
	return huh.NewGroup(getStandardFields(opts)...).WithHideFunc(func() bool {
		return opts.Driver != drivers.MySQL
	})
}

func schemaGroup(opts *command.Options) *huh.Group {
	fields := append(
		getStandardFields(opts),
		newInlineInput("Schema", "Schema", 200, &opts.Schema),
	)
	return huh.NewGroup(fields...).WithHideFunc(func() bool {
		return opts.Driver == drivers.MySQL ||
			opts.Driver == drivers.SQLite
	})
}

func sqliteGroup(opts *command.Options) *huh.Group {
	return huh.NewGroup(
		huh.NewInput().
			Title("File Path").
			Placeholder("File Path").
			Prompt(": ").
			Inline(true).
			CharLimit(1000).
			Accessor(&fileURIValue{target: &opts.URL}),
		getLimitInput(&opts.Limit),
	).WithHideFunc(func() bool {
		return opts.Driver != drivers.SQLite
	})
}

func sslGroup(opts *command.Options) *huh.Group {
	return huh.NewGroup(huh.NewSelect[string]().
		TitleFunc(func() string {
			return fmt.Sprintf("SSL Mode for %v\n", opts.Driver)
		}, &opts.Driver).
		Value(&opts.SSL).
		OptionsFunc(func() []huh.Option[string] {
			return huh.NewOptions(sslMode[opts.Driver]...)
		}, &opts.Driver),
	).WithHideFunc(func() bool { return opts.Driver == drivers.SQLite })
}

func postgresSqlSslGroup(opts *command.Options) *huh.Group {
	return huh.NewGroup(
		newInlineInput("SSL Certificate", "Path to certificate", 1000, &opts.SSLCert),
		newInlineInput("SSL Key", "Path to key", 1000, &opts.SSLKey),
		newInlineInput("SSL Password", "Password", 1000, &opts.SSLPassword).
			EchoMode(huh.EchoModePassword),
		newInlineInput("SSL Root Cert", "Path to root cert", 1000, &opts.SSLRootcert),
	).WithHideFunc(func() bool {
		if opts.Driver != drivers.Postgres {
			return true
		}
		switch opts.SSL {
		case "require", "verify-full", "verify-ca":
			return false
		default:
			return true
		}
	})
}

func mysqlSslGroup(opts *command.Options) *huh.Group {
	return huh.NewGroup(
		newInlineInput("SSL Connection Params", "SSL params", 1000, &opts.SSLCert),
	).WithHideFunc(func() bool {
		return opts.Driver != drivers.MySQL || opts.SSL != "preferred"
	})
}

func oracleSslGroup(opts *command.Options) *huh.Group {
	return huh.NewGroup(
		newInlineInput("Trace File", "Trace File", 1000, &opts.TraceFile),
		newInlineInput("SSL Verify", "SSL Verify", 200, &opts.SSLVerify),
		newInlineInput("Wallet", "Path to wallet", 1000, &opts.Wallet),
	).WithHideFunc(func() bool {
		return opts.Driver != drivers.Oracle ||
			opts.SSL != "enable"
	})
}

func sqlServerSslGroup(opts *command.Options) *huh.Group {
	return huh.NewGroup(
		huh.NewSelect[string]().
			Title("Server Certificate").
			OptionsFunc(func() []huh.Option[string] {
				return huh.NewOptions("true", "false")
			}, &opts.SSL).
			Value(&opts.TrustServerCertificate),
	).WithHideFunc(func() bool {
		return opts.Driver != drivers.SQLServer ||
			(opts.SSL != "strict" && opts.SSL != "true")
	})
}

func getLimitInput(limit *uint) *huh.Input {
	return huh.NewInput().
		Title("Limit").
		Placeholder(strconv.Itoa(defaultLimit)).
		Prompt(": ").
		Inline(true).
		CharLimit(200).
		Accessor(&limitAccessor{target: limit}).
		Validate(func(s string) error {
			if strings.TrimSpace(s) == "" {
				return nil
			}
			v, err := strconv.Atoi(s)
			if err != nil {
				return fmt.Errorf("limit must be a number")
			}
			if v <= 0 {
				return fmt.Errorf("limit greater than 0")
			}
			return nil
		})
}
