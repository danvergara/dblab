package bubbletui

import (
	"cmp"
	"context"
	"image/color"
	"io"
	"os"
	"slices"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/Digital-Shane/treeview/v2"
	"github.com/common-nighthawk/go-figure"
	"github.com/danvergara/dblab/pkg/bubbletui/keys"
	"github.com/danvergara/dblab/pkg/client"
	"github.com/danvergara/dblab/pkg/drivers"
	"github.com/davecgh/go-spew/spew"
)

// MaxQueries limits the total number of queries executed per batch.
const MaxQueries = 5

type focusState int

const (
	// focus state management.
	focusEditor focusState = iota
	focusList
	focusTable
	focusHistory
	focusHelp
	focusSchemas
	focusSave
	focusOpen
)

func (f focusState) String() string {
	switch f {
	case focusEditor:
		return "Editor"
	case focusList:
		return "Sidebar"
	case focusTable:
		return "Results"
	default:
		return "-"
	}
}

var (
	baseStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1)

	tablesListStyle = baseStyle
	editorStyle     = baseStyle
	resultSetStyle  = baseStyle

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Bold(true).
			Padding(1, 2)
	successStyle = lipgloss.NewStyle().
			Foreground(cyberGreenColor).
			Bold(true).
			Padding(1, 2)
)

// metadataSucessMsg struct used to retrieve a given table's metadata asynchronously.
type metadataSuccessMsg struct {
	metadata *client.Metadata
	isTable  bool
}

// metadataErrMsg struct used to report error to user at the time to retrieve metadata.
type metadataErrMsg struct{ err error }

// querySuccessMsg struct used to get result sets from executed queries asynchronously.
// Sometimes, tables can be created, altered of deleted, so the this returns a refreshed list of tables.
type querySuccessMsg struct {
	reloadCatalog bool
	queriesResult []client.QueryResult
}

// queryErrMsg struct used to report when the query execution fails.
type queryErrMsg struct{ err error }

// updateGraphMsg struct used to refresh the database graph from executed queries asynchronously.
// It's triggered when the user either submits a DDL (Data Definition Language) query with a drop, create, alter, etc.
type updateGraphMsg struct {
	tree *treeview.TuiTreeModel[*client.DBNode]
}

// queryErrMsg struct used to report when the grap update fails.
type updateGraphErrMsg struct{ err error }

type Model struct {
	// database client.
	c *client.Client

	// models.
	editor          Editor
	sidebarViewport SidebarViewport
	resulstset      ResultSet
	queryHistory    *HistoryModel
	help            help.Model
	statusBar       StatusBar
	schemas         *SchemaModel
	saveModal       SaveModal
	openModal       OpenModal

	// Manages the focus on the app.
	focus focusState

	// widget dimensions.
	width                 int
	height                int
	leftWidth             int
	rightWidth            int
	titleHeight           int
	titleWidth            int
	sidebarViewportHeight int
	sidebarViewportWidth  int
	resultSetHeight       int
	resultSetWidth        int
	editorHeight          int
	editorWidth           int

	// Key Bindings.
	keyMap keys.KeyMap

	// constant text on the client.
	renderedTitle string

	// FullScreen flag
	fullScreen bool

	dump io.Writer

	// Stores the kill switch.
	cancelQuery context.CancelFunc

	theme Theme

	icons map[string]string
}

// NewModel returns a pointer to the main dblab bubbletea model.
// It also buids the sub-models, along with styling and the app title.
// If DBLAB_DEBUG is set, the constructor function will create a messages.log file to log bubbletui events.
func NewModel(c *client.Client, km keys.KeyMap, theme Theme, icons map[string]string) (*Model, error) {
	var dump *os.File
	if _, ok := os.LookupEnv("DBLAB_DEBUG"); ok {
		var err error
		dump, err = os.OpenFile("messages.log", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
		if err != nil {
			os.Exit(1)
		}
	}

	registerJSONSyntax(theme.JSON)
	registerSQLSyntax(theme.SQL)

	ctx := context.Background()
	svp, err := NewSidebarViewport(ctx, c, km.Sidebar, theme.Sidebar, icons)
	if err != nil {
		return nil, err
	}

	dblabTitle := figure.NewFigure("dblab", "", true).String()

	h := help.New()
	h.ShowAll = true
	h.Styles.FullKey = lipgloss.NewStyle().Foreground(theme.Help.FullKeyFg).Bold(true)
	h.Styles.FullDesc = lipgloss.NewStyle().Foreground(theme.Help.FullDescFg)
	h.Styles.FullSeparator = lipgloss.NewStyle().Foreground(theme.Help.FullSeparatorFg)

	editor, err := NewEditor(km.Editor, theme.Editor)
	if err != nil {
		return nil, err
	}
	editor.Focus()

	m := &Model{
		focus:           focusEditor,
		c:               c,
		keyMap:          km,
		editor:          editor,
		sidebarViewport: svp,
		resulstset:      NewResultSet(km.ResultSet, theme.ResultSet),
		help:            h,
		statusBar:       NewStatusBar(km, c.Driver(), c.Conn(), c.Schema()),
		schemas:         NewSchemaModel(c, theme.Modal),
		renderedTitle:   dblabTitle,
		titleHeight:     lipgloss.Height(dblabTitle),
		dump:            dump,
		queryHistory:    NewHistoryModel(theme.Modal),
		fullScreen:      false,
		theme:           theme,
		icons:           icons,
	}

	return m, nil
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.dump != nil {
		spew.Fdump(m.dump, msg)
	}
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Bubble Tea can deliver a transient zero-sized resize event before the
		// real terminal size is known; sizing the layout to it would produce
		// negative widths/heights downstream, so ignore it.
		if msg.Width <= 0 || msg.Height <= 0 {
			return m, tea.Batch(cmds...)
		}

		m.height = msg.Height
		m.width = msg.Width

		m.applySizes()
		return m, tea.Batch(cmds...)

	case tea.KeyPressMsg:
		if m.focus == focusSave || m.focus == focusOpen {
			break
		}
		switch msg.String() {
		case "esc":
			if m.focus == focusHelp {
				m.focus = focusEditor
				m.editor.Focus()
				m.resulstset.Blur()
				m.sidebarViewport.selected = false
				m.applySizes()
				return m, cmd
			}
			if m.fullScreen {
				m.toggleFullScreen()
			}
		}
		switch {
		case key.Matches(msg, m.keyMap.Help):
			m.focus = focusHelp
		case key.Matches(msg, m.keyMap.Quit):
			if m.cancelQuery != nil {
				m.cancelQuery()
				m.cancelQuery = nil
			} else if key.Matches(msg, m.keyMap.Quit) {
				return m, tea.Quit
			}
		case key.Matches(msg, m.keyMap.History):
			m.focus = focusHistory
			m.queryHistory.state = stateLoading
			cmd = m.queryHistory.Init()
			cmds = append(cmds, cmd)
		case key.Matches(msg, m.keyMap.FullScreen):
			if !m.fullScreen {
				m.toggleFullScreen()
			}
		case key.Matches(msg, m.keyMap.Schemas):
			if !m.c.DefaultSchemaSelected() {
				switch m.c.Driver() {
				case drivers.PostgreSQL, drivers.Postgres, drivers.PostgresSSH, drivers.Oracle:
					m.focus = focusSchemas
					m.schemas.state = stateLoading
					cmd = m.schemas.Init()
					cmds = append(cmds, cmd)
				default:
					return m, nil
				}
			}
		case key.Matches(msg, m.keyMap.Navigation.Right):
			if m.focus == focusList {
				m.focus = focusEditor
				m.sidebarViewport.selected = false
				m.editor.Focus()
				m.statusBar.ShowFocus(m.focus)
			}
			m.applySizes()
		case key.Matches(msg, m.keyMap.Navigation.Down):
			if m.focus == focusEditor {
				m.focus = focusTable
				m.editor.Blur()
				m.resulstset.Focus()
				m.statusBar.ShowFocus(m.focus)
			}
			m.applySizes()
		case key.Matches(msg, m.keyMap.Navigation.Left):
			if m.focus == focusTable {
				m.focus = focusList
				m.sidebarViewport.selected = true
				m.resulstset.Blur()
				m.statusBar.ShowFocus(m.focus)
			}

			if m.focus == focusEditor {
				m.editor.Blur()
				m.focus = focusList
				m.sidebarViewport.selected = true
				m.statusBar.ShowFocus(m.focus)
			}

			// Full screen only applies to the editor and result set panels,
			// so leave it when navigating into the sidebar.
			m.fullScreen = false
			m.applySizes()
		case key.Matches(msg, m.keyMap.Navigation.Up):
			if m.focus == focusTable {
				m.focus = focusEditor
				m.editor.Focus()
				m.resulstset.Blur()
				m.statusBar.ShowFocus(m.focus)
			}
			m.applySizes()
		}
	case selectTableMsg:
		tableRef := client.TableRef{Name: msg.Table}
		switch m.c.Driver() {
		case drivers.PostgreSQL, drivers.Postgres, drivers.PostgresSSH, drivers.Oracle:
			tableRef.Schema = msg.Schema
		}
		return m, m.runTableMetadata(tableRef)
	case selectViewMsg:
		viewRef := client.ViewRef{Name: msg.View}
		switch m.c.Driver() {
		case drivers.PostgreSQL, drivers.Postgres, drivers.PostgresSSH, drivers.Oracle:
			viewRef.Schema = msg.Schema
		}
		return m, m.runViewMetadata(viewRef)
	case executeQueryMsg:
		ctx, cancel := context.WithCancel(context.Background())

		m.cancelQuery = cancel
		return m, m.runConcurrentlyCmd(ctx, msg.queriesToRun, 4)
	case metadataErrMsg, metadataSuccessMsg, queryErrMsg, querySuccessMsg:
		m.cancelQuery = nil
		m.resulstset, cmd = m.resulstset.Update(msg)
		cmds = append(cmds, cmd)
		m.sidebarViewport, cmd = m.sidebarViewport.Update(msg)
		cmds = append(cmds, cmd)
		return m, tea.Batch(cmds...)
	case updateGraphMsg, updateGraphErrMsg:
		m.sidebarViewport, cmd = m.sidebarViewport.Update(msg)
		cmds = append(cmds, cmd)
		m.resulstset, cmd = m.resulstset.Update(msg)
		cmds = append(cmds, cmd)
		return m, tea.Batch(cmds...)
	case schemaSelectedMsg:
		m.backToNormal()
		m.c.SetSchema(msg.Name)
		m.statusBar.SetSchema(msg.Name)
		m.editor, cmd = m.editor.Update(msg)
		cmds = append(cmds, cmd)
		return m, tea.Batch(cmds...)
	case querySelectedMsg, queryHistoryErrMsg, backToNormalMsg:
		m.backToNormal()
		m.editor, cmd = m.editor.Update(msg)
		return m, cmd
	case openSaveModalMsg:
		m.saveModal = NewSaveModal(msg.content, m.theme.Modal)
		m.saveModal.SetSize(m.width, m.height)
		m.focus = focusSave
		m.editor.Blur()
		return m, textinput.Blink
	case saveCancelledMsg:
		m.backToNormal()
		return m, nil
	case saveDoneMsg:
		m.backToNormal()
		return m, nil
	case openOpenModalMsg:
		m.openModal = NewOpenModal(m.theme.Modal)
		m.openModal.SetSize(m.width, m.height)
		m.focus = focusOpen
		m.editor.Blur()
		return m, textinput.Blink
	case openCancelledMsg:
		m.backToNormal()
		return m, nil
	case openDoneMsg:
		m.backToNormal()
		m.editor, cmd = m.editor.Update(msg)
		return m, cmd
	}

	switch m.focus {
	case focusEditor:
		m.editor, cmd = m.editor.Update(msg)
		cmds = append(cmds, cmd)
	case focusList:
		m.sidebarViewport, cmd = m.sidebarViewport.Update(msg)
		cmds = append(cmds, cmd)
	case focusTable:
		m.resulstset, cmd = m.resulstset.Update(msg)
		cmds = append(cmds, cmd)
	case focusHistory:
		m.queryHistory, cmd = m.queryHistory.Update(msg)
		cmds = append(cmds, cmd)
	case focusSchemas:
		m.schemas, cmd = m.schemas.Update(msg)
		cmds = append(cmds, cmd)
	case focusSave:
		m.saveModal, cmd = m.saveModal.Update(msg)
		cmds = append(cmds, cmd)
	case focusOpen:
		m.openModal, cmd = m.openModal.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) backToNormal() {
	m.focus = focusEditor
	m.resulstset.Blur()
	m.sidebarViewport.selected = false
	m.editor.Focus()
	m.applySizes()
}

func (m Model) View() tea.View {
	var v tea.View
	v.AltScreen = true

	switch m.focus {
	case focusHistory:
		v.SetContent(m.queryHistory.View().Content)
	case focusHelp:
		v.SetContent(setModalContent(m.help.View(m.keyMap), m.width, m.height, m.theme.Modal.BorderFg))
	case focusSchemas:
		v.SetContent(m.schemas.View().Content)
	case focusSave:
		v.SetContent(m.saveModal.View())
	case focusOpen:
		v.SetContent(m.openModal.View())
	default:
		if m.fullScreen {
			v.SetContent(m.fullScreenView())
			return v
		}

		fullStatusBar := m.statusBar.View().Content
		lipgloss.JoinVertical(
			lipgloss.Left,
			fullStatusBar,
		)

		tightBlock := lipgloss.NewStyle().
			Align(lipgloss.Left).
			Render(m.renderedTitle)

		titleStyle := lipgloss.NewStyle().
			Bold(true).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(m.theme.Banner.Border).
			Foreground(m.theme.Banner.Text).
			AlignVertical(lipgloss.Center).
			Align(lipgloss.Center)

		centeredLogo := titleStyle.
			Width(m.titleWidth).
			MaxHeight(m.titleHeight + 2).
			Height(m.titleHeight).
			Align(lipgloss.Center).
			Render(tightBlock)

		leftColumn := lipgloss.JoinVertical(lipgloss.Left, centeredLogo, m.sidebarViewport.View())
		leftColumn = lipgloss.NewStyle().
			Width(m.leftWidth).
			MaxWidth(m.leftWidth).
			Height(m.height - lipgloss.Height(m.statusBar.View().Content)).
			MaxHeight(m.height - lipgloss.Height(m.statusBar.View().Content)).
			Render(leftColumn)

		rightColumn := lipgloss.JoinVertical(lipgloss.Left, m.editor.View().Content, m.resulstset.View().Content)

		contentLayout := lipgloss.JoinHorizontal(lipgloss.Bottom, leftColumn, rightColumn)
		v.SetContent(lipgloss.JoinVertical(lipgloss.Left, contentLayout, fullStatusBar))
	}

	return v
}

// fullScreenView renders only the currently focused panel, filling the
// entire terminal, without the title, status bar, or the other panels.
func (m Model) fullScreenView() string {
	switch m.focus {
	case focusEditor:
		return m.editor.View().Content
	case focusTable:
		return m.resulstset.View().Content
	default:
		return ""
	}
}

func (m *Model) Run() error {
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		return err
	}

	return nil
}

// runTableMetadata gets the given table's metadata asynchronously.
// If the query succeeds, it returns metadataSucessMsg with the metadata,
// otherwise it returns metadataErrMsg with the error.
func (m *Model) runTableMetadata(table client.TableRef) tea.Cmd {
	return func() tea.Msg {
		metadata, err := m.c.Metadata(table)
		if err != nil {
			return metadataErrMsg{err}
		}

		return metadataSuccessMsg{metadata: metadata, isTable: true}
	}
}

// runViewMetadata gets the given view's metadata asynchronously.
// If the query succeeds, it returns viewMetadataSucessMsg with the metadata,
// otherwise it returns viewMetadataErrMsg with the error.
func (m *Model) runViewMetadata(view client.ViewRef) tea.Cmd {
	return func() tea.Msg {
		metadata, err := m.c.ViewMetadata(view)
		if err != nil {
			return metadataErrMsg{err}
		}

		return metadataSuccessMsg{metadata: metadata}
	}
}

// runConcurrentlyCmd runs multiple queries concurrently by calling AsyncQuery.
// First off, it check if any query is about to alter the database graph shown in the UI.
// If so, then sets reloadCatalog to true.
// Then, it calls AsyncQuery to run multiple concurrently.
// Finally, it reads results from the resultChan channel, in a blocking way, but it does not matter,
// because this is an asynchronous function handled by the bubbletea runtime, so it does not freeze the app execution.
func (m *Model) runConcurrentlyCmd(ctx context.Context, queries []string, maxConcurrency int) tea.Cmd {
	return func() tea.Msg {
		qsMsg := querySuccessMsg{}

		for _, q := range queries {
			cleanQuery := strings.TrimSpace(q)
			firstWord := ""
			if parts := strings.Fields(cleanQuery); len(parts) > 0 {
				firstWord = strings.ToLower(parts[0])
			}
			// Check if any query runs a DDL commands.
			switch firstWord {
			case "create", "drop", "alter", "truncate", "rename":
				qsMsg.reloadCatalog = true
			}
		}

		resultChan := m.c.AsyncQuery(ctx, queries, maxConcurrency)

		var finalResults []client.QueryResult

		// Range over the channel to collect results.
		// NOTE: This blocks, but because it is inside a tea.Cmd,
		// Bubble Tea is running it in a background goroutine.
		for res := range resultChan {
			finalResults = append(finalResults, res)
		}

		// Sort the finalResults by the query index, because they ared added in a random order to the finalResults slice,
		// due to the concurrent nature of the AsyncQuery method.
		slices.SortFunc(finalResults, func(a, b client.QueryResult) int {
			return cmp.Compare(a.QueryIndex, b.QueryIndex)
		})

		qsMsg.queriesResult = finalResults
		return qsMsg
	}
}

// toggleFullScreen toggles full-screen mode for the currently focused panel.
// Full screen is only supported for the editor and result set panels.
func (m *Model) toggleFullScreen() {
	if m.focus == focusEditor || m.focus == focusTable {
		m.fullScreen = !m.fullScreen
		m.applySizes()
	}
}

// applySizes recomputes widget dimensions, picking the full-screen layout
// when fullScreen is active and the split layout otherwise.
func (m *Model) applySizes() {
	if m.fullScreen {
		m.fullScreenSizes()
		return
	}
	m.defaultSizes()
}

// fullScreenSizes sizes only the currently focused panel to occupy the
// entire terminal, so the title, status bar, and other panels can be
// hidden from the view.
func (m *Model) fullScreenSizes() {
	m.help.SetWidth(m.width)
	m.queryHistory.SetSize(m.width, m.height)
	m.schemas.SetSize(m.width, m.height)
	m.statusBar.SetWidth(m.width)

	switch m.focus {
	case focusEditor:
		m.editorWidth = m.width - 1
		m.editorHeight = m.height
		m.editor.SetSize(m.editorWidth, m.editorHeight)
	case focusTable:
		m.resultSetWidth = m.width - 1
		m.resultSetHeight = m.height - 2
		m.resulstset.SetSize(m.resultSetWidth, m.resultSetHeight)
	}
}

func (m *Model) defaultSizes() {
	availableHeight := m.height - lipgloss.Height(m.statusBar.View().Content)

	m.leftWidth = m.width / 5
	m.rightWidth = m.width - m.leftWidth

	m.titleWidth = m.leftWidth

	m.sidebarViewportHeight = availableHeight - m.titleHeight - 2
	m.sidebarViewportWidth = m.leftWidth

	m.editorWidth = m.rightWidth
	m.editorHeight = availableHeight/3 - 2

	m.resultSetHeight = availableHeight - m.editorHeight - 2
	m.resultSetWidth = m.rightWidth

	m.help.SetWidth(m.width)
	m.editor.SetSize(m.editorWidth, m.editorHeight)
	m.sidebarViewport.SetSize(m.sidebarViewportWidth, m.sidebarViewportHeight)
	m.resulstset.SetSize(m.resultSetWidth, m.resultSetHeight)
	m.queryHistory.SetSize(m.width, m.height)
	m.schemas.SetSize(m.width, m.height)
	m.statusBar.SetWidth(m.width)
}

// prepareQueriesForExecution functions splits the text coming from the text editor by ';',
// into multiple queries,
// then, it removes the leading and trailing white spaces from every query.
// To keep resources under control, the maximum numbers allowed are 5 (MaxQueries).
func prepareQueriesForExecution(rawText string) []string {
	rawQueries := strings.Split(rawText, ";")

	var validQueries []string

	for _, q := range rawQueries {
		cleanQ := strings.TrimSpace(q)
		if cleanQ != "" {
			validQueries = append(validQueries, cleanQ)
		}
	}

	if len(validQueries) > MaxQueries {
		validQueries = validQueries[:MaxQueries]
	}

	return validQueries
}

// setModalContent places a text block vertically in a styled box.
// Receives the content as string and the dimensions as integers.
func setModalContent(content string, width, height int, bfg color.Color) string {
	formStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(bfg).
		Padding(1, 2)
	boxedForm := formStyle.Render(content)
	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		boxedForm,
	)
}
