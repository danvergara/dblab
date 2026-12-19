package form

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/danvergara/dblab/pkg/bubbletui"
	"github.com/danvergara/dblab/pkg/command"
	"github.com/danvergara/dblab/pkg/drivers"
)

const (
	defaultLimit = 100
	formMaxWidth = 54
)

type model struct {
	form   *huh.Form
	width  int
	height int
}

func (m *model) Init() tea.Cmd {
	return m.form.Init()
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = ws.Width
		m.height = ws.Height
		if w := min(formMaxWidth, m.width-6); w > 0 {
			m.form.WithWidth(w)
		}
	}

	f, cmd := m.form.Update(msg)
	if updated, ok := f.(*huh.Form); ok {
		m.form = updated
	}

	if m.form.State == huh.StateCompleted || m.form.State == huh.StateAborted {
		return m, tea.Quit
	}

	return m, cmd
}

func (m *model) View() tea.View {
	var v tea.View
	v.AltScreen = true

	if m.form.State == huh.StateCompleted || m.form.State == huh.StateAborted {
		return v
	}

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(bubbletui.NeonPurple)).
		Padding(1, 2)

	content := lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		boxStyle.Render(m.form.View()),
	)
	v.SetContent(content)
	return v
}

// Run runs the menus programs to introduced the required data to connect with a database.
func Run() (command.Options, error) {
	var opts command.Options
	m := &model{
		form: BuildForm(&opts).WithWidth(formMaxWidth),
	}

	if _, err := tea.NewProgram(m).Run(); err != nil {
		return command.Options{}, err
	}
	if m.form.State == huh.StateAborted {
		return command.Options{}, huh.ErrUserAborted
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
