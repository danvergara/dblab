package config

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/kkyr/fig"
	"github.com/spf13/cobra"

	"github.com/danvergara/dblab/pkg/command"
	"github.com/danvergara/dblab/pkg/drivers"
)

// Config struct is used to store the db connection data.
type Config struct {
	Database []Profile
	User     string
	Pswd     string
	Host     string
	Port     string
	DBName   string
	Driver   string
	Limit    uint `fig:"limit" default:"100"`
	// Application theme.
	Theme string            `fig:"theme"`
	Icons map[string]string `fig:"icons"`
}

type KeyMapConfig struct {
	KeyBindings KeyBindings
}

type iconsConfig struct {
	Icons map[string]string `fig:"icons"`
}

type Profile struct {
	Name string `fig:"name"`

	Host     string
	Port     string
	DB       string
	User     string
	Password string
	Driver   string `validate:"required"`
	Schema   string

	// SSH Tunnel.
	SSHHost          string `fig:"ssh-host"`
	SSHPort          string `fig:"ssh-port"`
	SSHUser          string `fig:"ssh-user"`
	SSHPass          string `fig:"ssh-pass"`
	SSHKeyFile       string `fig:"ssh-key-file"`
	SSHKeyPassphrase string `fig:"ssh-key-pass"`

	// SSL connection params.
	SSL string `default:"disable"`

	SSLCert     string `fig:"sslcert"`
	SSLKey      string `fig:"sslkey"`
	SSLPassword string `fig:"sslpassword"`
	SSLRootcert string `fig:"sslrootcert"`

	// oracle specific.
	TraceFile string `fig:"trace"`
	SSLVerify string `fig:"ssl-verify"`
	Wallet    string `fig:"wallet"`

	// sql server.
	Encrypt                string `fig:"encrypt"`
	TrustServerCertificate string `fig:"trust-server-certificate"`
	ConnectionTimeout      string `fig:"connection-timeout"`

	// Read Only mode.
	ReadOnly bool `fig:"readonly"`
}

type KeyBindings struct {
	Help       string `fig:"help" default:"?"`
	Quit       string `fig:"quit" default:"ctrl+c"`
	History    string `fig:"history" default:"alt+h"`
	FullScreen string `fig:"fullscreen" default:"alt+f"`
	Schemas    string `fig:"schemas" default:"ctrl+s"`
	Navigation NavigationBindgins
	Editor     EditorKeyMap
	Sidebar    SidebarKeyMap
	ResultSet  ResultSetKeyMap
}

type NavigationBindgins struct {
	Up    string `fig:"up" default:"ctrl+k"`
	Down  string `fig:"down" default:"ctrl+j"`
	Left  string `fig:"left" default:"ctrl+h"`
	Right string `fig:"right" default:"ctrl+l"`
}

type EditorKeyMap struct {
	// Normal Mode Navigation.
	Up    string `fig:"up" default:"k"`
	Down  string `fig:"down" default:"j"`
	Left  string `fig:"left" default:"h"`
	Right string `fig:"right" default:"l"`

	// Internal Navigation.
	LineStart  string `fig:"line-start" default:"0"`
	LineEnd    string `fig:"line-end" default:"$"`
	GoToTop    string `fig:"go-top" default:"g"`
	GoToBottom string `fig:"go-bottom" default:"G"`

	// Word motions.
	WordForward  string `fig:"word-forward" default:"w"`
	WordEnd      string `fig:"word-end" default:"e"`
	WordBackward string `fig:"word-backward" default:"b"`

	// Mode Switching.
	Insert          string `fig:"insert" default:"i"`
	Normal          string `fig:"normal" default:"esc"`
	Append          string `fig:"append" default:"a"`
	AppendLineEnd   string `fig:"append-line-end" default:"A"`
	InsertLineStart string `fig:"insert-line-start" default:"I"`
	OpenLineBelow   string `fig:"open-line-below" default:"o"`
	OpenLineAbove   string `fig:"open-line-above" default:"O"`

	// History.
	Undo string `fig:"undo" default:"u"`
	Redo string `fig:"redo" default:"U"`

	// Actions.
	ExecuteQuery       string `fig:"execute-query" default:"ctrl+e"`
	ExecuteSingleQuery string `fig:"execute-single-query" default:"ctrl+r"`
	Save               string `fig:"save" default:"ctrl+w"`
	Open               string `fig:"open" default:"ctrl+o"`
}

type SidebarKeyMap struct {
	GoToTop    string `fig:"go-top" default:"alt+k"`
	GoToBottom string `fig:"go-bottom" default:"alt+j"`
}

type ResultSetKeyMap struct {
	NextTab    string `fig:"next-tab" default:"tab"`
	PrevTab    string `fig:"prev-tab" default:"shift+tab"`
	LineEnd    string `fig:"line-end" default:"$"`
	LineStart  string `fig:"line-start" default:"0"`
	GoToTop    string `fig:"go-top" default:"g"`
	GoToBottom string `fig:"go-bottom" default:"G"`
}

// New returns a config instance the with db connection data inplace based on the flags of a cobra command.
func New(cmd *cobra.Command) *Config {
	conf := &Config{}

	cmd.PersistentFlags().StringVarP(&conf.User, "user", "", os.Getenv("DB_USER"), "DB user name")
	cmd.PersistentFlags().StringVarP(&conf.Pswd, "pswd", "", os.Getenv("DB_PASSWORD"), "DB pass")
	cmd.PersistentFlags().StringVarP(&conf.Port, "port", "", os.Getenv("DB_PORT"), "DB port")
	cmd.PersistentFlags().StringVarP(&conf.Host, "host", "", os.Getenv("DB_HOST"), "DB host")
	cmd.PersistentFlags().StringVarP(&conf.DBName, "name", "", os.Getenv("DB_NAME"), "DB name")
	cmd.PersistentFlags().
		StringVarP(&conf.Driver, "driver", "", os.Getenv("DB_DRIVER"), "DB driver")

	return conf
}

// Init reads in config file and returns a commands/Options instance.
func Init(configName string) (command.Options, error) {
	var opts command.Options
	var cfg Config
	var db Profile

	configDir, err := os.UserConfigDir()
	if err != nil {
		return opts, err
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return opts, err
	}

	if err := fig.Load(&cfg, fig.File(".dblab.yaml"), fig.Dirs(".", home, configDir)); err != nil {
		return opts, err
	}

	if len(cfg.Database) == 0 {
		return opts, errors.New("empty database connection section on config file")
	}

	if configName != "" {
		for _, d := range cfg.Database {
			if configName == d.Name {
				db = d
			}
		}
	} else {
		db = cfg.Database[0]
	}

	opts = command.Options{
		Driver:                 db.Driver,
		Host:                   db.Host,
		Port:                   db.Port,
		User:                   db.User,
		Pass:                   db.Password,
		DBName:                 db.DB,
		Schema:                 db.Schema,
		Limit:                  cfg.Limit,
		SSL:                    db.SSL,
		SSLCert:                db.SSLCert,
		SSLKey:                 db.SSLKey,
		SSLPassword:            db.SSLPassword,
		SSLRootcert:            db.SSLRootcert,
		TraceFile:              db.TraceFile,
		SSLVerify:              db.SSLVerify,
		Wallet:                 db.Wallet,
		Encrypt:                db.Encrypt,
		TrustServerCertificate: db.TrustServerCertificate,
		ConnectionTimeout:      db.ConnectionTimeout,
		SSHHost:                db.SSHHost,
		SSHPort:                db.SSHPort,
		SSHUser:                db.SSHUser,
		SSHPass:                db.SSHPass,
		SSHKeyFile:             db.SSHKeyFile,
		SSHKeyPassphrase:       db.SSHKeyPassphrase,
		ReadOnly:               db.ReadOnly,
		Theme:                  cfg.Theme,
	}

	return opts, nil
}

// GetIcons reads the icons field from the config file.
func GetIcons() map[string]string {
	var icons iconsConfig

	configDir, err := os.UserConfigDir()
	if err != nil {
		return icons.Icons
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return icons.Icons
	}

	if err := fig.Load(&icons, fig.File(".dblab.yaml"), fig.Dirs(".", home, configDir)); err != nil {
		return icons.Icons
	}

	return icons.Icons
}

// GetKeyMap reads the keybindings field from the config file and populates
// the KeyMapConfig struct and returns the result.
func GetKeyMap() (KeyMapConfig, error) {
	var kbc KeyMapConfig

	configDir, err := os.UserConfigDir()
	if err != nil {
		return kbc, err
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return kbc, err
	}

	if err := fig.Load(&kbc, fig.File(".dblab.yaml"), fig.Dirs(".", home, configDir)); err != nil {
		return kbc, err
	}

	return kbc, nil
}

// Open returns a db connection using the data from the config object.
func (c *Config) Open() (*sql.DB, error) {
	db, err := sql.Open(c.Driver, c.GetDBConnStr())
	if err != nil {
		fmt.Printf("Error Opening DB: %v \n", err)
		return nil, err
	}

	return db, err
}

// Get returns a config object with the db connection data already in place.
func Get() *Config {
	conf := &Config{}

	flag.StringVar(&conf.User, "dbuser", os.Getenv("DB_USER"), "DB user name")
	flag.StringVar(&conf.Pswd, "dbpswd", os.Getenv("DB_PASSWORD"), "DB pass")
	flag.StringVar(&conf.Port, "dbport", os.Getenv("DB_PORT"), "DB port")
	flag.StringVar(&conf.Host, "dbhost", os.Getenv("DB_HOST"), "DB host")
	flag.StringVar(&conf.DBName, "dbname", os.Getenv("DB_NAME"), "DB name")
	flag.StringVar(&conf.Driver, "dbdriver", os.Getenv("DB_DRIVER"), "DB driver")

	return conf
}

// GetDBConnStr returns the connection string.
func (c *Config) GetDBConnStr() string {
	return c.getDBConnStr(c.Host, c.DBName)
}

// GetSQLXDBConnStr returns the connection string.
func (c *Config) GetSQLXDBConnStr() string {
	return c.getSQLXConnStr(c.Host, c.DBName)
}

// getDBConnStr returns the connection string based on the provided host and db name.
func (c *Config) getDBConnStr(dbhost, dbname string) string {
	switch c.Driver {
	case drivers.Postgres:
		return fmt.Sprintf(
			"%s://%s:%s@%s:%s/%s?sslmode=disable",
			c.Driver,
			c.User,
			c.Pswd,
			dbhost,
			c.Port,
			dbname,
		)
	case drivers.MySQL:
		return fmt.Sprintf(
			"%s://%s:%s@tcp(%s:%s)/%s",
			c.Driver,
			c.User,
			c.Pswd,
			dbhost,
			c.Port,
			dbname,
		)
	case drivers.SQLite:
		return c.DBName
	case drivers.SQLServer:
		return fmt.Sprintf(
			"%s://%s:%s@%s:%s?database=%s",
			c.Driver,
			c.User,
			c.Pswd,
			dbhost,
			c.Port,
			dbname,
		)
	default:
		return ""
	}
}

// getSQLXConnStr returns the connection string based on the provided host and db name.
func (c *Config) getSQLXConnStr(dbhost, dbname string) string {
	switch c.Driver {
	case drivers.Postgres:
		return fmt.Sprintf(
			"%s://%s:%s@%s:%s/%s?sslmode=disable",
			c.Driver,
			c.User,
			c.Pswd,
			dbhost,
			c.Port,
			dbname,
		)
	case drivers.MySQL:
		return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", c.User, c.Pswd, dbhost, c.Port, dbname)
	case drivers.SQLite:
		return c.DBName
	case drivers.SQLServer:
		return fmt.Sprintf(
			"%s://%s:%s@%s:%s?database=%s",
			c.Driver,
			c.User,
			c.Pswd,
			dbhost,
			c.Port,
			dbname,
		)
	default:
		return ""
	}
}
