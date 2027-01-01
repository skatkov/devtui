package ui

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/chroma/v3/quick"
	"github.com/skatkov/devtui/internal/editor"
)

func TestFormatHelpColumnsHandlesShortColumnList(t *testing.T) {
	t.Parallel()

	m := BasePagerModel{Common: &CommonModel{Width: 80, Height: 24}}

	if m.formatHelpColumns([]string{"copy", "edit"}) == "" {
		t.Fatal("expected non-empty help output")
	}
}

func TestFormatHelpColumns(t *testing.T) {
	t.Parallel()

	rows := []string{
		"  ",
		"  k/↑      up                  a",
		"  j/↓      down                b",
		"  b/pgup   page up             c",
		"  f/pgdn   page down           d",
		"  u        ½ page up           e",
		"  d        ½ page down         f",
		"",
	}
	padded := make([]string, len(rows))
	for i, row := range rows {
		padded[i] = fmt.Sprintf("%-40s", row)
	}

	tests := []struct {
		name  string
		width int
		want  string
	}{
		{"pads lines to the width", 40, strings.Join(padded, "\n")},
		{"pads only shorter lines", 1, strings.Join(rows[:len(rows)-1], "\n") + "\n "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := BasePagerModel{Common: &CommonModel{Width: tt.width}}
			got := m.formatHelpColumns([]string{"a", "b", "c", "d", "e", "f"})
			if want := HelpViewStyle(tt.want); got != want {
				t.Fatalf("formatHelpColumns() = %q, want %q", got, want)
			}
		})
	}
}

func TestHelpColumnValueBounds(t *testing.T) {
	t.Parallel()

	columns := []string{"a", "b"}

	if got := helpColumnValue(columns, 0); got != "a" {
		t.Fatalf("expected first value to be 'a', got %q", got)
	}

	if got := helpColumnValue(columns, 1); got != "b" {
		t.Fatalf("expected second value to be 'b', got %q", got)
	}

	if got := helpColumnValue(columns, 5); got != "" {
		t.Fatalf("expected out-of-range value to be empty, got %q", got)
	}

	if got := helpColumnValue(columns, -1); got != "" {
		t.Fatalf("expected negative index value to be empty, got %q", got)
	}
}

func nopSetContent(string) error { return nil }

func TestSetHighlightedContent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		lexer string
		src   string
	}{
		{name: "json", lexer: "json", src: `{"a": 1}`},
		{name: "go", lexer: "go", src: "type Root struct {\n\tA int `json:\"a\"`\n}\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := NewBasePagerModel(&CommonModel{Width: 40, Height: 10}, "T")
			m.SetHighlightedContent(tt.src, tt.lexer)

			if m.FormattedContent != tt.src {
				t.Fatalf("FormattedContent = %q, want %q", m.FormattedContent, tt.src)
			}
			var want bytes.Buffer
			if err := quick.Highlight(&want, tt.src, tt.lexer, "terminal16m", "nord"); err != nil {
				t.Fatalf("quick.Highlight() error = %v", err)
			}
			got := m.Viewport.GetContent()
			if got != want.String() || !strings.Contains(got, "\x1b[38;2;") {
				t.Fatalf("Viewport.GetContent() = %q, want truecolor highlighted %q", got, want.String())
			}
		})
	}
}

func TestRenderView(t *testing.T) {
	t.Parallel()

	m := NewBasePagerModel(&CommonModel{Width: 40, Height: 10}, "T")
	m.Content = "body"
	m.HandleWindowSizeMsg(tea.WindowSizeMsg{Width: 40, Height: 10})

	helpCalls := 0
	helpView := func() string {
		helpCalls++
		return "custom help"
	}

	withoutHelp := m.RenderView(helpView)
	if !withoutHelp.AltScreen {
		t.Fatal("expected alt screen view")
	}
	if helpCalls != 0 {
		t.Fatalf("expected helpView not to be called when hidden, got %d calls", helpCalls)
	}
	if want := m.Viewport.View() + "\n" + m.StatusBarView(); withoutHelp.Content != want {
		t.Fatalf("RenderView() without help = %q, want %q", withoutHelp.Content, want)
	}
	if top, right, bottom, left := m.Viewport.Style.GetPadding(); top != 1 || right != 2 || bottom != 1 || left != 2 {
		t.Fatalf("Viewport.Style.GetPadding() = (%d, %d, %d, %d), want (1, 2, 1, 2)", top, right, bottom, left)
	}
	lines := strings.Split(withoutHelp.Content, "\n")
	if len(lines) != 10 {
		t.Fatalf("expected RenderView without help to fit 10 lines, got %d", len(lines))
	}
	if strings.TrimSpace(lines[0]) != "" || !strings.HasPrefix(lines[1], "  body") || strings.TrimSpace(lines[8]) != "" {
		t.Fatalf("expected padded viewport (top=1, left=2, bottom=1), got line0=%q line1=%q line8=%q", lines[0], lines[1], lines[8])
	}

	m.ShowHelp = true
	withHelp := m.RenderView(helpView)
	if helpCalls != 1 {
		t.Fatalf("expected helpView to be called once when shown, got %d calls", helpCalls)
	}
	if want := m.Viewport.View() + "\n" + m.StatusBarView() + "\ncustom help"; withHelp.Content != want {
		t.Fatalf("RenderView() with help = %q, want %q", withHelp.Content, want)
	}

	// Default help panel fits inside the window without clipping bottom padding.
	sized := NewBasePagerModel(&CommonModel{Width: 80, Height: 24}, "T")
	sized.ToggleHelp()
	rendered := sized.RenderView(func() string { return sized.FormatKeyBindings(PagerKeys("copy", "edit", "paste")) })
	if got := len(strings.Split(rendered.Content, "\n")); got != 24 {
		t.Fatalf("expected RenderView with help to fit 24 lines, got %d", got)
	}
}

func TestHandleCommonKeys(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		key  tea.KeyPressMsg
		want tea.Msg
	}{
		{"q quits", tea.KeyPressMsg{Code: 'q', Text: "q"}, tea.QuitMsg{}},
		{"ctrl+c quits", tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}, tea.QuitMsg{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := NewBasePagerModel(&CommonModel{Width: 80, Height: 24}, "Test")
			cmd := m.HandlePagerInput(tt.key, "txt", "", "", nopSetContent)
			if cmd == nil {
				t.Fatalf("expected %q to return a command", tt.key.String())
			}
			if got := cmd(); got != tt.want {
				t.Fatalf("expected %T, got %T", tt.want, got)
			}
		})
	}
}

func TestHandleCommonKeysEscReturnsToList(t *testing.T) {
	t.Parallel()

	common := &CommonModel{Width: 80, Height: 24}
	m := NewBasePagerModel(common, "Test")

	cmd := m.HandlePagerInput(tea.KeyPressMsg{Code: tea.KeyEscape}, "txt", "", "", nopSetContent)
	if cmd == nil {
		t.Fatal("expected esc to return a command")
	}
	msg, ok := cmd().(ReturnToListMsg)
	if !ok || msg.Common != common {
		t.Fatalf("expected ReturnToListMsg with the common model, got %#v", msg)
	}
}

func TestHandleCommonKeysQuestionMarkTogglesHelp(t *testing.T) {
	t.Parallel()

	m := NewBasePagerModel(&CommonModel{Width: 80, Height: 24}, "Test")

	if cmd := m.HandlePagerInput(tea.KeyPressMsg{Code: '?', Text: "?"}, "txt", "", "", nopSetContent); cmd != nil {
		t.Fatalf("expected nil command, got %v", cmd)
	}
	if !m.ShowHelp {
		t.Fatal("expected help to be shown")
	}
}

func TestHandleCommonKeysIgnoresOtherKeys(t *testing.T) {
	t.Parallel()

	m := NewBasePagerModel(&CommonModel{Width: 80, Height: 24}, "Test")

	if cmd := m.HandlePagerInput(tea.KeyPressMsg{Code: 'x', Text: "x"}, "txt", "", "", nopSetContent); cmd != nil {
		t.Fatalf("expected nil command for unhandled key, got %v", cmd)
	}
}

func TestHandleCommonKeysCopy(t *testing.T) {
	tests := []struct {
		name        string
		copyErr     error
		wantState   PagerState
		wantMessage string
	}{
		{"copies formatted content", nil, PagerStateStatusMessage, "Copied."},
		{"shows copy error", errors.New("no clipboard"), PagerStateErrorMessage, "no clipboard"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := copyToClipboard
			t.Cleanup(func() { copyToClipboard = original })
			var copied string
			copyToClipboard = func(text string) error {
				copied = text
				return tt.copyErr
			}

			m := NewBasePagerModel(&CommonModel{Width: 80, Height: 24}, "Test")
			m.FormattedContent = "formatted"

			if cmd := m.HandlePagerInput(tea.KeyPressMsg{Code: 'c', Text: "c"}, "txt", "", "", nopSetContent); cmd == nil {
				t.Fatal("expected copy key to return a command")
			}
			if copied != "formatted" {
				t.Fatalf("expected formatted content to be copied, got %q", copied)
			}
			if m.State != tt.wantState || m.StatusMessage != tt.wantMessage {
				t.Fatalf("got state %v message %q, want %v %q", m.State, m.StatusMessage, tt.wantState, tt.wantMessage)
			}
		})
	}
}

func TestHandleWindowSizeMsg(t *testing.T) {
	t.Parallel()

	common := &CommonModel{}
	m := NewBasePagerModel(common, "Test")
	m.Content = "hello"

	m.HandleWindowSizeMsg(tea.WindowSizeMsg{Width: 30, Height: 10})
	if !m.Ready {
		t.Fatal("expected model to be ready")
	}
	if common.Width != 30 || common.Height != 10 {
		t.Fatalf("expected common size 30x10, got %dx%d", common.Width, common.Height)
	}
	if m.Viewport.Width() != 30 || m.Viewport.Height() != 9 {
		t.Fatalf("expected viewport 30x9, got %dx%d", m.Viewport.Width(), m.Viewport.Height())
	}
	if !strings.Contains(m.Viewport.View(), "hello") {
		t.Fatalf("expected viewport to show content, got %q", m.Viewport.View())
	}

	m.Content = "other"
	m.HandleWindowSizeMsg(tea.WindowSizeMsg{Width: 40, Height: 20})
	if m.Viewport.Width() != 40 || m.Viewport.Height() != 19 {
		t.Fatalf("expected viewport 40x19, got %dx%d", m.Viewport.Width(), m.Viewport.Height())
	}
	if !strings.Contains(m.Viewport.View(), "hello") {
		t.Fatalf("expected resize to keep the viewport, got %q", m.Viewport.View())
	}
}

func TestHandleWindowSizeMsgPreservesFormattedViewportHelpAndScroll(t *testing.T) {
	t.Parallel()

	m := NewBasePagerModel(&CommonModel{Width: 40, Height: 10}, "Test")
	m.Content = "raw"
	m.FormattedContent = strings.Repeat("formatted\n", 30)
	m.Viewport.SetContent(m.FormattedContent)
	m.ToggleHelp()
	m.HandlePagerInput(tea.KeyPressMsg{Code: tea.KeyDown}, "txt", "", "", nopSetContent)

	m.HandleWindowSizeMsg(tea.WindowSizeMsg{Width: 50, Height: 20})
	if !m.Ready {
		t.Fatal("expected model to be ready")
	}
	if m.Viewport.Width() != 50 || m.Viewport.Height() != 11 {
		t.Fatalf("expected help-adjusted viewport 50x11, got %dx%d", m.Viewport.Width(), m.Viewport.Height())
	}
	if offset := m.Viewport.YOffset(); offset != 1 {
		t.Fatalf("expected scroll offset 1 to be preserved, got %d", offset)
	}
	if view := m.Viewport.View(); !strings.Contains(view, "formatted") || strings.Contains(view, "raw") {
		t.Fatalf("expected formatted viewport content to be preserved, got %q", view)
	}
}

func TestHandlePagerInput(t *testing.T) {
	origPaste := pasteFromClipboard
	origOpen := openInEditor
	t.Cleanup(func() {
		pasteFromClipboard = origPaste
		openInEditor = origOpen
	})

	type editorOpenedMsg struct {
		content string
		ext     string
	}
	openInEditor = func(content, ext string) tea.Cmd {
		return func() tea.Msg { return editorOpenedMsg{content: content, ext: ext} }
	}

	m := NewBasePagerModel(&CommonModel{Width: 40, Height: 10}, "Test")
	m.Content = "seed"

	apply := func(s string) error {
		if s == "bad" {
			return errors.New("parse failed")
		}
		m.Content = s
		m.Viewport.SetContent(strings.Repeat(s+"\n", 20))
		return nil
	}

	if cmd := m.HandlePagerInput(tea.KeyPressMsg{Code: 'q', Text: "q"}, "yaml", "pasted", "edited", apply); cmd == nil || cmd() != (tea.QuitMsg{}) {
		t.Fatal("expected q to return tea.QuitMsg")
	}

	editCmd := m.HandlePagerInput(tea.KeyPressMsg{Code: 'e', Text: "e"}, "yaml", "pasted", "edited", apply)
	if editCmd == nil || editCmd() != (editorOpenedMsg{content: "seed", ext: "yaml"}) {
		t.Fatalf("unexpected open editor command result: %v", editCmd)
	}

	pasteFromClipboard = func() (string, error) { return "from-clip", nil }
	if cmd := m.HandlePagerInput(tea.KeyPressMsg{Code: 'v', Text: "v"}, "yaml", "pasted", "edited", apply); cmd == nil {
		t.Fatal("expected status command on paste")
	}
	if m.Content != "from-clip" || m.State != PagerStateStatusMessage || m.StatusMessage != "pasted" {
		t.Fatalf("unexpected state after paste: content=%q state=%v msg=%q", m.Content, m.State, m.StatusMessage)
	}

	pasteFromClipboard = func() (string, error) { return "ignored", errors.New("no clipboard") }
	m.HandlePagerInput(tea.KeyPressMsg{Code: 'v', Text: "v"}, "yaml", "pasted", "edited", apply)
	if m.Content != "from-clip" || m.State != PagerStateErrorMessage || m.StatusMessage != "no clipboard" {
		t.Fatalf("unexpected state after clipboard error: content=%q state=%v msg=%q", m.Content, m.State, m.StatusMessage)
	}

	pasteFromClipboard = func() (string, error) { return "bad", nil }
	m.HandlePagerInput(tea.KeyPressMsg{Code: 'v', Text: "v"}, "yaml", "pasted", "edited", apply)
	if m.State != PagerStateErrorMessage || m.StatusMessage != "parse failed" {
		t.Fatalf("unexpected state after paste parse error: state=%v msg=%q", m.State, m.StatusMessage)
	}

	m.HandlePagerInput(editor.EditorFinishedMsg{Content: "from-editor"}, "yaml", "pasted", "edited", apply)
	if m.Content != "from-editor" || m.State != PagerStateStatusMessage || m.StatusMessage != "edited" {
		t.Fatalf("unexpected state after edit: content=%q state=%v msg=%q", m.Content, m.State, m.StatusMessage)
	}

	m.HandlePagerInput(editor.EditorFinishedMsg{Err: errors.New("editor crash"), Content: "ignored"}, "yaml", "pasted", "edited", apply)
	if m.Content != "from-editor" || m.State != PagerStateErrorMessage || m.StatusMessage != "editor crash" {
		t.Fatalf("unexpected state after editor error: content=%q state=%v msg=%q", m.Content, m.State, m.StatusMessage)
	}

	m.HandlePagerInput(tea.WindowSizeMsg{Width: 50, Height: 12}, "yaml", "pasted", "edited", apply)
	if !m.Ready || m.Viewport.Width() != 50 || m.Viewport.Height() != 11 {
		t.Fatalf("expected 50x11 viewport, got ready=%v %dx%d", m.Ready, m.Viewport.Width(), m.Viewport.Height())
	}

	m.HandlePagerInput(tea.KeyPressMsg{Code: tea.KeyDown}, "yaml", "pasted", "edited", apply)
	if offset := m.Viewport.YOffset(); offset != 1 {
		t.Fatalf("expected scroll offset 1, got %d", offset)
	}
}

func TestHandlePagerInputDefaultStatusesAndKeyBindings(t *testing.T) {
	originalPaste := pasteFromClipboard
	t.Cleanup(func() { pasteFromClipboard = originalPaste })
	pasteFromClipboard = func() (string, error) { return "pasted", nil }

	m := NewBasePagerModel(&CommonModel{Width: 80, Height: 10}, "Test")
	m.HandlePagerInput(tea.KeyPressMsg{Code: 'v', Text: "v"}, "json", "", "", func(s string) error {
		m.Content = s
		return nil
	})
	if m.Content != "pasted" || m.State != PagerStateStatusMessage || m.StatusMessage != DefaultPasteStatus {
		t.Fatalf("paste default status = (%q, %v, %q)", m.Content, m.State, m.StatusMessage)
	}

	m.HandlePagerInput(editor.EditorFinishedMsg{Content: "edited"}, "json", "", "", func(s string) error {
		m.Content = s
		return nil
	})
	if m.Content != "edited" || m.State != PagerStateStatusMessage || m.StatusMessage != DefaultPasteStatus {
		t.Fatalf("edit default status = (%q, %v, %q)", m.Content, m.State, m.StatusMessage)
	}

	keys := PagerKeys("copy text", "edit text", "paste text", KeyBinding{Key: "a", Description: "align"})
	wantKeys := []KeyBinding{
		{Key: "c", Description: "copy text"},
		{Key: "e", Description: "edit text"},
		{Key: "v", Description: "paste text"},
		{Key: "a", Description: "align"},
		{Key: "q/ctrl+c", Description: "quit"},
	}
	if !reflect.DeepEqual(keys, wantKeys) {
		t.Fatalf("PagerKeys() = %+v, want %+v", keys, wantKeys)
	}
	help := m.FormatKeyBindings(keys)
	for _, want := range []string{"c              copy text", "a              align", "q/ctrl+c       quit"} {
		if !strings.Contains(help, want) {
			t.Fatalf("FormatKeyBindings() missing %q in %q", want, help)
		}
	}
}

func TestSetSize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		showHelp   bool
		helpHeight int
		want       int
	}{
		{"without help", false, 4, 23},
		{"with default help height", true, 0, 15},
		{"with measured help height", true, 4, 19},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := BasePagerModel{Common: &CommonModel{}, ShowHelp: tt.showHelp, HelpHeight: tt.helpHeight}
			m.SetSize(80, 24)
			if m.Viewport.Width() != 80 || m.Viewport.Height() != tt.want {
				t.Fatalf("expected viewport 80x%d, got %dx%d", tt.want, m.Viewport.Width(), m.Viewport.Height())
			}
		})
	}
}

func TestToggleHelp(t *testing.T) {
	t.Parallel()

	m := NewBasePagerModel(&CommonModel{Width: 80, Height: 24}, "Test")

	m.ToggleHelp()
	if !m.ShowHelp || m.Viewport.Height() != 15 {
		t.Fatalf("expected help shown with height 15, got %v %d", m.ShowHelp, m.Viewport.Height())
	}

	m.ToggleHelp()
	if m.ShowHelp || m.Viewport.Height() != 23 {
		t.Fatalf("expected help hidden with height 23, got %v %d", m.ShowHelp, m.Viewport.Height())
	}
}

func TestShowMessages(t *testing.T) {
	t.Parallel()

	m := NewBasePagerModel(&CommonModel{Width: 80, Height: 24}, "Test")

	if m.ShowStatusMessage("saved") == nil {
		t.Fatal("expected a timeout command")
	}
	if m.State != PagerStateStatusMessage || m.StatusMessage != "saved" || m.statusSeq != 1 {
		t.Fatalf("got state %v message %q seq %d", m.State, m.StatusMessage, m.statusSeq)
	}

	if m.ShowErrorMessage("failed") == nil {
		t.Fatal("expected a timeout command")
	}
	if m.State != PagerStateErrorMessage || m.StatusMessage != "failed" || m.statusSeq != 2 {
		t.Fatalf("got state %v message %q seq %d", m.State, m.StatusMessage, m.statusSeq)
	}

	m.HandlePagerInput(StatusMessageTimeoutMsg{seq: 1}, "txt", "", "", nopSetContent)
	if m.State != PagerStateErrorMessage {
		t.Fatalf("expected stale timeout to be ignored, got %v", m.State)
	}

	m.HandlePagerInput(StatusMessageTimeoutMsg{seq: 3}, "txt", "", "", nopSetContent)
	if m.State != PagerStateErrorMessage {
		t.Fatalf("expected mismatched future timeout to be ignored, got %v", m.State)
	}

	m.HandlePagerInput(StatusMessageTimeoutMsg{seq: 2}, "txt", "", "", nopSetContent)
	if m.State != PagerStateBrowse {
		t.Fatalf("expected matching timeout to reset state, got %v", m.State)
	}
}

func TestStatusBarView(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("x", 40)

	tests := []struct {
		name    string
		state   PagerState
		message string
		content string
		width   int
		want    string
	}{
		{
			"empty content asks to paste", PagerStateBrowse, "", "", 40,
			AppNameStyle(" T ") + StatusBarNoteStyle(" Press 'v' to paste ") + StatusBarNoteStyle(strings.Repeat(" ", 9)) +
				StatusBarHelpStyle(" ? Help "),
		},
		{
			"content shows scroll percent", PagerStateBrowse, "", "hello", 40,
			AppNameStyle(" T ") + StatusBarNoteStyle("  ") + StatusBarNoteStyle(strings.Repeat(" ", 21)) +
				StatusBarScrollPosStyle(" 100% ") + StatusBarHelpStyle(" ? Help "),
		},
		{
			"status message", PagerStateStatusMessage, "Copied.", "hello", 40,
			AppNameStyle(" T ") + StatusBarMessageStyle(" Copied. ") + StatusBarMessageStyle(strings.Repeat(" ", 14)) +
				StatusBarScrollPosStyle(" 100% ") + StatusBarMessageHelpStyle(" ? Help "),
		},
		{
			"long error message is truncated", PagerStateErrorMessage, long, "hello", 40,
			AppNameStyle(" T ") + StatusBarErrorStyle(" "+long[:21]+Ellipsis) + StatusBarErrorStyle("") +
				StatusBarScrollPosStyle(" 100% ") + StatusBarErrorHelpStyle(" ? Help "),
		},
		{
			"one free column leaves only an ellipsis", PagerStateBrowse, "", "", 12,
			AppNameStyle(" T ") + StatusBarNoteStyle(Ellipsis) + StatusBarNoteStyle("") + StatusBarHelpStyle(" ? Help "),
		},
		{
			"no free columns leaves the note out", PagerStateBrowse, "", "", 11,
			AppNameStyle(" T ") + StatusBarNoteStyle("") + StatusBarNoteStyle("") + StatusBarHelpStyle(" ? Help "),
		},
		{
			"narrower than the bar leaves the note out", PagerStateBrowse, "", "", 5,
			AppNameStyle(" T ") + StatusBarNoteStyle("") + StatusBarNoteStyle("") + StatusBarHelpStyle(" ? Help "),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := NewBasePagerModel(&CommonModel{}, "T")
			m.Content = tt.content
			m.HandleWindowSizeMsg(tea.WindowSizeMsg{Width: tt.width, Height: 10})
			m.State = tt.state
			m.StatusMessage = tt.message

			if got := m.StatusBarView(); got != tt.want {
				t.Fatalf("StatusBarView() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStatusBarViewScrollPercent(t *testing.T) {
	t.Parallel()

	m := NewBasePagerModel(&CommonModel{}, "T")
	m.Content = strings.Repeat("line\n", 30)
	m.HandleWindowSizeMsg(tea.WindowSizeMsg{Width: 40, Height: 10})

	if got := m.StatusBarView(); !strings.Contains(got, "   0% ") {
		t.Fatalf("expected 0%% at the top, got %q", got)
	}

	m.Viewport.GotoBottom()
	if got := m.StatusBarView(); !strings.Contains(got, " 100% ") {
		t.Fatalf("expected 100%% at the bottom, got %q", got)
	}
}
