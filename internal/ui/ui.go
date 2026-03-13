package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/dchill72/dd2-saves/internal/backup"
	"github.com/dchill72/dd2-saves/internal/steam"
)

// ---------------------------------------------------------------------------
// Styles
// ---------------------------------------------------------------------------

var (
	appTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("214")).
			Background(lipgloss.Color("235")).
			Padding(0, 2)

	listTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("214"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	statusOKStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("10"))

	statusErrStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("9"))

	dialogBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("214")).
			Padding(1, 3)

	labelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("247"))

	valueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("255")).
			Bold(true)

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))

	warnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("220"))
)

// ---------------------------------------------------------------------------
// List item types
// ---------------------------------------------------------------------------

type backupItem struct{ b backup.Backup }

func (i backupItem) Title() string {
	return fmt.Sprintf("%-24s  %s",
		i.b.Meta.CharacterName,
		i.b.Meta.Timestamp.Local().Format("2006-01-02  15:04:05"))
}
func (i backupItem) Description() string { return i.b.Meta.Filename }
func (i backupItem) FilterValue() string { return i.b.Meta.CharacterName }

type userItem struct{ u steam.User }

func (i userItem) Title() string       { return i.u.Name }
func (i userItem) Description() string { return "Steam ID: " + i.u.ID }
func (i userItem) FilterValue() string { return i.u.Name }

// ---------------------------------------------------------------------------
// App state
// ---------------------------------------------------------------------------

type appState int

const (
	stateUserSelect    appState = iota
	stateBackupList
	stateNamePrompt
	stateConfirmRestore
	stateConfirmDelete
)

// ---------------------------------------------------------------------------
// Tea messages
// ---------------------------------------------------------------------------

type backupsLoadedMsg struct{ backups []backup.Backup }
type opSuccessMsg string
type opErrMsg struct{ err error }

// ---------------------------------------------------------------------------
// Key bindings
// ---------------------------------------------------------------------------

var (
	keyNew     = key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new backup"))
	keyRestore = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "restore"))
	keyDelete  = key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete"))
	keyQuit    = key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit"))
)

// ---------------------------------------------------------------------------
// Model
// ---------------------------------------------------------------------------

// Model is the root bubbletea model.
type Model struct {
	state      appState
	savePath   string

	// User selection (only used when >1 Steam user found)
	users    []steam.User
	userList list.Model

	// Backup list
	backups    []backup.Backup
	backupList list.Model

	// Name prompt (create backup)
	nameInput textinput.Model

	// Pending operation (restore / delete)
	pending *backup.Backup

	// Active Steam user display name
	userName string

	// Status bar
	statusMsg string
	statusErr bool

	// Terminal dimensions
	width  int
	height int
}

// New initialises the model. If savePath is empty the user selection screen is
// shown first; otherwise the backup list is shown immediately.
func New(users []steam.User, savePath string) Model {
	m := Model{
		savePath: savePath,
		users:    users,
	}

	// Name input
	ti := textinput.New()
	ti.Placeholder = "e.g. Arisen"
	ti.CharLimit = 64
	m.nameInput = ti

	if len(users) > 1 {
		m.state = stateUserSelect
		items := make([]list.Item, len(users))
		for i, u := range users {
			items[i] = userItem{u}
		}
		m.userList = newList(items, "Select Steam Account", 80, 20)
	} else {
		m.state = stateBackupList
		m.backupList = newList(nil, "", 80, 20)
		if len(users) == 1 {
			m.userName = users[0].Name
		}
	}

	return m
}

func newList(items []list.Item, title string, w, h int) list.Model {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Foreground(lipgloss.Color("214")).
		BorderLeftForeground(lipgloss.Color("214"))
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.
		Foreground(lipgloss.Color("172")).
		BorderLeftForeground(lipgloss.Color("214"))

	l := list.New(items, delegate, w, h)
	l.Title = title
	l.Styles.Title = listTitleStyle
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(false)
	l.KeyMap.Quit.SetEnabled(false) // we handle quit ourselves

	return l
}

// ---------------------------------------------------------------------------
// Init
// ---------------------------------------------------------------------------

func (m Model) Init() tea.Cmd {
	if m.state == stateBackupList {
		return loadBackups
	}
	return nil
}

func loadBackups() tea.Msg {
	bs, err := backup.List()
	if err != nil {
		return opErrMsg{err}
	}
	return backupsLoadedMsg{bs}
}

// ---------------------------------------------------------------------------
// Update
// ---------------------------------------------------------------------------

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Reserve space for our header and footer bars.
		listH := msg.Height - 4
		if m.state == stateUserSelect {
			m.userList.SetSize(msg.Width, listH)
		} else {
			m.backupList.SetSize(msg.Width, listH)
		}
		return m, nil

	case backupsLoadedMsg:
		m.backups = msg.backups
		items := make([]list.Item, len(m.backups))
		for i, b := range m.backups {
			items[i] = backupItem{b}
		}
		m.backupList.SetItems(items)
		return m, nil

	case opSuccessMsg:
		m.statusMsg = string(msg)
		m.statusErr = false
		return m, loadBackups

	case opErrMsg:
		m.statusMsg = msg.err.Error()
		m.statusErr = true
		return m, nil
	}

	switch m.state {
	case stateUserSelect:
		return m.updateUserSelect(msg)
	case stateBackupList:
		return m.updateBackupList(msg)
	case stateNamePrompt:
		return m.updateNamePrompt(msg)
	case stateConfirmRestore:
		return m.updateConfirmRestore(msg)
	case stateConfirmDelete:
		return m.updateConfirmDelete(msg)
	}
	return m, nil
}

func (m Model) updateUserSelect(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
			if item, ok := m.userList.SelectedItem().(userItem); ok {
				sp, err := steam.SavePath(item.u.ID)
				if err != nil {
					m.statusMsg = err.Error()
					m.statusErr = true
					return m, nil
				}
				m.savePath = sp
				m.userName = item.u.Name
				m.state = stateBackupList
				m.backupList = newList(nil, "", m.width, m.height-4)
				return m, loadBackups
			}
		}
	}
	var cmd tea.Cmd
	m.userList, cmd = m.userList.Update(msg)
	return m, cmd
}

func (m Model) updateBackupList(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		// Clear old status message on any keypress.
		m.statusMsg = ""

		switch {
		case key.Matches(km, keyQuit):
			return m, tea.Quit

		case key.Matches(km, keyNew):
			m.state = stateNamePrompt
			m.nameInput.SetValue("")
			m.nameInput.Focus()
			return m, textinput.Blink

		case key.Matches(km, keyRestore):
			if item, ok := m.backupList.SelectedItem().(backupItem); ok {
				b := item.b
				m.pending = &b
				m.state = stateConfirmRestore
			}
			return m, nil

		case key.Matches(km, keyDelete):
			if item, ok := m.backupList.SelectedItem().(backupItem); ok {
				b := item.b
				m.pending = &b
				m.state = stateConfirmDelete
			}
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.backupList, cmd = m.backupList.Update(msg)
	return m, cmd
}

func (m Model) updateNamePrompt(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc":
			m.state = stateBackupList
			return m, nil

		case "enter":
			name := strings.TrimSpace(m.nameInput.Value())
			if name == "" {
				return m, nil
			}
			m.state = stateBackupList
			savePath := m.savePath
			return m, func() tea.Msg {
				b, err := backup.Create(savePath, name)
				if err != nil {
					return opErrMsg{err}
				}
				return opSuccessMsg(fmt.Sprintf("Backup created for '%s'", b.Meta.CharacterName))
			}
		}
	}
	var cmd tea.Cmd
	m.nameInput, cmd = m.nameInput.Update(msg)
	return m, cmd
}

func (m Model) updateConfirmRestore(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc", "n", "N":
			m.state = stateBackupList
			return m, nil

		case "y", "Y":
			b := m.pending
			savePath := m.savePath
			m.state = stateBackupList
			return m, func() tea.Msg {
				// Auto-backup the current save before restoring.
				autoName := fmt.Sprintf("[auto] pre-restore %s", b.Meta.CharacterName)
				if _, err := backup.Create(savePath, autoName); err != nil {
					return opErrMsg{fmt.Errorf("auto-backup failed: %w", err)}
				}
				if err := backup.Restore(b, savePath); err != nil {
					return opErrMsg{fmt.Errorf("restore failed: %w", err)}
				}
				return opSuccessMsg(fmt.Sprintf("Restored '%s'", b.Meta.CharacterName))
			}
		}
	}
	return m, nil
}

func (m Model) updateConfirmDelete(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc", "n", "N":
			m.state = stateBackupList
			return m, nil

		case "y", "Y":
			b := m.pending
			m.state = stateBackupList
			return m, func() tea.Msg {
				if err := backup.Delete(b); err != nil {
					return opErrMsg{err}
				}
				return opSuccessMsg(fmt.Sprintf("Deleted backup for '%s'", b.Meta.CharacterName))
			}
		}
	}
	return m, nil
}

// ---------------------------------------------------------------------------
// View
// ---------------------------------------------------------------------------

func (m Model) View() string {
	switch m.state {
	case stateUserSelect:
		return m.viewUserSelect()
	case stateBackupList:
		return m.viewBackupList()
	case stateNamePrompt:
		return m.viewNamePrompt()
	case stateConfirmRestore:
		return m.viewConfirm(
			"Restore Backup",
			m.pending,
			warnStyle.Render("Current save will be backed up automatically before restoring."),
			"y/Y to confirm",
		)
	case stateConfirmDelete:
		return m.viewConfirm(
			"Delete Backup",
			m.pending,
			statusErrStyle.Render("This cannot be undone."),
			"y/Y to confirm",
		)
	}
	return ""
}

func (m Model) viewUserSelect() string {
	header := appTitleStyle.Render("DD2 Save Manager  —  Select Steam Account")
	footer := helpStyle.Render("  ↑/↓ navigate   enter select   q quit")
	return lipgloss.JoinVertical(lipgloss.Left,
		header,
		m.userList.View(),
		footer,
	)
}

func (m Model) viewBackupList() string {
	title := "DD2 Save Manager"
	if m.userName != "" {
		title += "  —  " + m.userName
	}
	header := appTitleStyle.Render(title)

	var bodyView string
	if len(m.backups) == 0 {
		empty := lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")).
			Padding(2, 4).
			Render("No backups yet.\n\nPress n to create your first backup.")
		bodyView = empty
	} else {
		bodyView = m.backupList.View()
	}

	// Help bar.
	helpText := helpStyle.Render("  n new   enter restore   d delete   q quit")

	// Status bar.
	var statusBar string
	if m.statusMsg != "" {
		if m.statusErr {
			statusBar = statusErrStyle.Render("  ✗ " + m.statusMsg)
		} else {
			statusBar = statusOKStyle.Render("  ✓ " + m.statusMsg)
		}
	}

	parts := []string{header, bodyView, helpText}
	if statusBar != "" {
		parts = append(parts, statusBar)
	}
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func (m Model) viewNamePrompt() string {
	content := lipgloss.JoinVertical(lipgloss.Left,
		valueStyle.Render("Create New Backup"),
		"",
		labelStyle.Render("Character name:"),
		m.nameInput.View(),
		"",
		dimStyle.Render("enter to confirm   esc to cancel"),
	)
	box := dialogBoxStyle.Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) viewConfirm(title string, b *backup.Backup, note, hint string) string {
	if b == nil {
		return ""
	}
	content := lipgloss.JoinVertical(lipgloss.Left,
		valueStyle.Render(title),
		"",
		labelStyle.Render("Character: ")+valueStyle.Render(b.Meta.CharacterName),
		labelStyle.Render("Saved:     ")+dimStyle.Render(b.Meta.Timestamp.Local().Format("2006-01-02 15:04:05")),
		labelStyle.Render("File:      ")+dimStyle.Render(b.Meta.Filename),
		"",
		note,
		"",
		dimStyle.Render(hint+"   esc/n to cancel"),
	)
	box := dialogBoxStyle.Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}
