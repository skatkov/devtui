// devtui/internal/ui/base_pager_model.go
package ui

import (
	"bytes"
	"cmp"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/alecthomas/chroma/v3/quick"
	"github.com/mattn/go-runewidth"
	"github.com/muesli/ansi"
	"github.com/muesli/reflow/truncate"
	"github.com/skatkov/devtui/internal/clipboard"
	"github.com/skatkov/devtui/internal/editor"
	"miren.dev/proof/constrain"
)

// BasePagerModel provides common functionality for pager-based TUI views. There is a lot of common
type BasePagerModel struct {
	Common           *CommonModel
	Title            string
	Content          string
	FormattedContent string
	Viewport         viewport.Model
	ShowHelp         bool
	Ready            bool
	State            PagerState
	StatusMessage    string
	statusSeq        int
	HelpHeight       int
}

const DefaultPasteStatus = "Pasted. Press 'c' to copy result."

var (
	copyToClipboard    = clipboard.Copy
	pasteFromClipboard = clipboard.Paste
	openInEditor       = editor.OpenEditor
)

func NewBasePagerModel(common *CommonModel, title string) BasePagerModel {
	vp := viewport.New()
	vp.Style = lipgloss.NewStyle().Padding(1, 2)
	model := BasePagerModel{
		Common:   common,
		Title:    title,
		Viewport: vp,
		State:    PagerStateBrowse,
	}

	model.SetSize(common.Width, common.Height)
	return model
}

func (m BasePagerModel) Init() tea.Cmd {
	return nil
}

func (m *BasePagerModel) SetHighlightedContent(formatted, lexer string) {
	m.FormattedContent = formatted
	var buf bytes.Buffer
	_ = quick.Highlight(&buf, formatted, lexer, "terminal16m", "nord")
	m.Viewport.SetContent(buf.String())
}

func (m BasePagerModel) RenderView(helpView func() string) tea.View {
	constrain.Requires(func() bool { return !m.ShowHelp || helpView != nil })
	var b strings.Builder

	b.WriteString(m.Viewport.View())
	b.WriteByte('\n')
	b.WriteString(m.StatusBarView())

	if m.ShowHelp {
		b.WriteByte('\n')
		b.WriteString(helpView())
	}

	return AltScreenView(b.String())
}

func (m *BasePagerModel) HandleWindowSizeMsg(msg tea.WindowSizeMsg) tea.Cmd {
	m.SetSize(msg.Width, msg.Height)

	if !m.Ready {
		if m.Viewport.GetContent() == "" {
			m.Viewport.SetContent(m.Content)
		}
		m.Ready = true
	}
	return nil
}

func (m *BasePagerModel) applyContent(content string, err error, status string, setContent func(string) error) tea.Cmd {
	constrain.Requires(func() bool { return err != nil || setContent != nil })
	if err == nil {
		err = setContent(content)
	}
	if err != nil {
		return m.ShowErrorMessage(err.Error())
	}
	return m.ShowStatusMessage(status)
}

func (m *BasePagerModel) HandlePagerInput(msg tea.Msg, ext, pasteStatus, editStatus string, setContent func(string) error) tea.Cmd {
	constrain.Requires(func() bool { return setContent != nil })
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return tea.Quit
		case "esc":
			return func() tea.Msg {
				return ReturnToListMsg{Common: m.Common}
			}
		case "?":
			m.ToggleHelp()
			return nil
		case "c":
			if err := copyToClipboard(m.FormattedContent); err != nil {
				return m.ShowErrorMessage(err.Error())
			}
			return m.ShowStatusMessage("Copied.")
		case "e":
			return openInEditor(m.Content, ext)
		case "v":
			content, err := pasteFromClipboard()
			return m.applyContent(content, err, cmp.Or(pasteStatus, DefaultPasteStatus), setContent)
		}
	case editor.EditorFinishedMsg:
		return m.applyContent(msg.Content, msg.Err, cmp.Or(editStatus, DefaultPasteStatus), setContent)
	case StatusMessageTimeoutMsg:
		if msg.seq == m.statusSeq {
			m.State = PagerStateBrowse
		}
		return nil
	case tea.WindowSizeMsg:
		return m.HandleWindowSizeMsg(msg)
	}

	var cmd tea.Cmd
	m.Viewport, cmd = m.Viewport.Update(msg)
	return cmd
}

func (m *BasePagerModel) showMessage(state PagerState, message string) tea.Cmd {
	m.State = state
	m.StatusMessage = message
	m.statusSeq++
	return statusMessageTick(StatusMessageTimeout, m.statusSeq)
}

func (m *BasePagerModel) ShowErrorMessage(message string) tea.Cmd {
	return m.showMessage(PagerStateErrorMessage, message)
}

func (m *BasePagerModel) ShowStatusMessage(message string) tea.Cmd {
	return m.showMessage(PagerStateStatusMessage, message)
}

func (m *BasePagerModel) SetSize(w, h int) {
	m.Common.Width = w
	m.Common.Height = h

	viewportHeight := m.Common.Height - StatusBarHeight

	if m.ShowHelp {
		// Help view renders 1 top padding line + 6 binding rows + 1 bottom padding line.
		viewportHeight -= cmp.Or(m.HelpHeight, 8)
	}

	m.Viewport.SetWidth(m.Common.Width)
	m.Viewport.SetHeight(viewportHeight)
}

func (m *BasePagerModel) ToggleHelp() {
	m.ShowHelp = !m.ShowHelp
	m.SetSize(m.Common.Width, m.Common.Height)

	if m.Viewport.PastBottom() {
		m.Viewport.GotoBottom()
	}
}

func (m *BasePagerModel) StatusBarView() string {
	appName := AppNameStyle(" " + m.Title + " ")

	// Scroll percent
	scrollPercent := ""
	if m.Content != "" {
		scrollPercent = fmt.Sprintf(" %3.f%% ", m.Viewport.ScrollPercent()*100)
		scrollPercent = StatusBarScrollPosStyle(scrollPercent)
	}

	noteStyle, helpStyle := StatusBarNoteStyle, StatusBarHelpStyle
	var note string
	switch m.State {
	case PagerStateStatusMessage:
		noteStyle, helpStyle = StatusBarMessageStyle, StatusBarMessageHelpStyle
		note = m.StatusMessage
	case PagerStateErrorMessage:
		noteStyle, helpStyle = StatusBarErrorStyle, StatusBarErrorHelpStyle
		note = m.StatusMessage
	default:
		if m.Content == "" {
			note = "Press 'v' to paste"
		}
	}
	helpNote := helpStyle(" ? Help ")

	free := m.Common.Width -
		ansi.PrintableRuneWidth(appName) -
		ansi.PrintableRuneWidth(scrollPercent) -
		ansi.PrintableRuneWidth(helpNote)
	// Without free columns the note is left out, so the bar stays inside the window.
	if free > 0 {
		note = truncate.StringWithTail(" "+note+" ", uint(free), Ellipsis)
	} else {
		note = ""
	}
	emptySpace := strings.Repeat(" ", max(0, free-ansi.PrintableRuneWidth(note)))

	return appName + noteStyle(note) + noteStyle(emptySpace) + scrollPercent + helpNote
}

// PagerKeys builds the standard copy/edit/paste/extra/quit key bindings for a pager screen.
func PagerKeys(copyDesc, editDesc, pasteDesc string, extra ...KeyBinding) []KeyBinding {
	constrain.Needs()
	constrain.Ensures(func(keys []KeyBinding) bool { return len(keys) == len(extra)+4 })
	keys := make([]KeyBinding, len(extra)+4)
	keys[0] = KeyBinding{Key: "c", Description: copyDesc}
	keys[1] = KeyBinding{Key: "e", Description: editDesc}
	keys[2] = KeyBinding{Key: "v", Description: pasteDesc}
	copy(keys[3:], extra)
	keys[len(extra)+3] = KeyBinding{Key: "q/ctrl+c", Description: "quit"}
	return keys
}

// FormatKeyBindings formats key bindings into the right-hand help column.
func (m *BasePagerModel) FormatKeyBindings(keys []KeyBinding) string {
	col1 := make([]string, len(keys))
	for i, k := range keys {
		col1[i] = fmt.Sprintf("%-14s %s", k.Key, k.Description)
	}
	return m.formatHelpColumns(col1)
}

func (m *BasePagerModel) formatHelpColumns(col1 []string) string {
	s := "\n"
	s += "k/↑      up                  " + helpColumnValue(col1, 0) + "\n"
	s += "j/↓      down                " + helpColumnValue(col1, 1) + "\n"
	s += "b/pgup   page up             " + helpColumnValue(col1, 2) + "\n"
	s += "f/pgdn   page down           " + helpColumnValue(col1, 3) + "\n"
	s += "u        ½ page up           " + helpColumnValue(col1, 4) + "\n"
	s += "d        ½ page down         " + helpColumnValue(col1, 5)

	s = Indent(s, 2)

	// Fill up empty cells with spaces for background coloring
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] += strings.Repeat(" ", max(m.Common.Width-runewidth.StringWidth(lines[i]), 0))
	}
	s = strings.Join(lines, "\n")

	return HelpViewStyle(s)
}

func helpColumnValue(columns []string, index int) string {
	constrain.Ensures(func(res string) bool { return (0 <= index && index < len(columns)) || len(res) == 0 })
	constrain.NoPanic()
	constrain.NoWrite()
	constrain.Terminates()
	if index < 0 || index >= len(columns) {
		return ""
	}

	return columns[index]
}
