package csv2md

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/chroma/v3"
	"github.com/alecthomas/chroma/v3/lexers"
	"github.com/skatkov/devtui/internal/editor"
	"github.com/skatkov/devtui/internal/ui"
)

const (
	testCSV       = "name,age\nAl,3"
	testMarkdown  = "| name | age | \n| ---- | --- | \n| Al   | 3   | "
	testUnaligned = "| name | age | \n| --- | --- | \n| Al | 3 | "
)

func TestHelpViewListsKeys(t *testing.T) {
	t.Parallel()

	m := NewCSV2MDModel(&ui.CommonModel{Width: 80, Height: 24})
	help := m.helpView()
	for _, want := range []string{"copy markdown", "edit", "paste to convert", "toggle column alignment", "quit"} {
		if !strings.Contains(help, want) {
			t.Errorf("expected help to contain %q, got %q", want, help)
		}
	}
}

func TestSetContentConvertsCSV(t *testing.T) {
	t.Parallel()

	m := newSizedModel()
	if err := m.SetContent(testCSV); err != nil {
		t.Fatalf("SetContent() error = %v", err)
	}
	if m.Content != testCSV {
		t.Errorf("expected content %q, got %q", testCSV, m.Content)
	}
	if m.FormattedContent != testMarkdown {
		t.Errorf("expected formatted content %q, got %q", testMarkdown, m.FormattedContent)
	}
	got := m.Viewport.GetContent()
	for _, want := range []string{
		"\x1b[1m\x1b[38;2;136;192;208mname \x1b[0m", // bold cyan header cell
		"\x1b[38;2;97;110;135m----\x1b[0m",          // muted slate separator
		"\x1b[38;2;163;190;140mAl   \x1b[0m",        // green text cell
		"\x1b[38;2;180;142;173m3\x1b[0m",            // purple numeric cell
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected highlighted markdown table to contain %q, got %q", want, got)
		}
	}
	it, err := lexers.Get("markdown-table").Tokenise(m.FormattedContent)
	if err != nil {
		t.Fatalf("Tokenise() error = %v", err)
	}
	for tok := range it {
		if tok.Type == chroma.Error {
			t.Errorf("unexpected chroma.Error token %q", tok.Value)
		}
	}
}

func TestEditorFinishedMsgConvertsContent(t *testing.T) {
	t.Parallel()

	m := newSizedModel()
	next, cmd := m.Update(editor.EditorFinishedMsg{Content: testCSV})
	if cmd == nil {
		t.Fatal("expected status message command")
	}
	got := next.(CSV2MDModel)
	assertStatus(t, &got, ui.PagerStateStatusMessage, "Pasted. Press 'c' to copy result.")
	if got.FormattedContent != testMarkdown {
		t.Errorf("expected formatted content %q, got %q", testMarkdown, got.FormattedContent)
	}
}

func TestSetContentInvalidReturnsError(t *testing.T) {
	t.Parallel()

	m := newSizedModel()
	if err := m.SetContent("a\n\"x"); err == nil {
		t.Fatal("expected error for invalid CSV")
	}
	if m.FormattedContent != "" {
		t.Errorf("expected empty formatted content, got %q", m.FormattedContent)
	}
}

func TestEditorFinishedMsgShowsConvertError(t *testing.T) {
	t.Parallel()

	m := newSizedModel()
	next, _ := m.Update(editor.EditorFinishedMsg{Content: ""})
	got := next.(CSV2MDModel)
	assertStatus(t, &got, ui.PagerStateErrorMessage, "empty content")
}

func TestAlignKeyTogglesColumnAlignment(t *testing.T) {
	t.Parallel()

	m := newSizedModel()
	_ = m.SetContent(testCSV)
	next, _ := m.Update(alignKeypress())
	got := next.(CSV2MDModel)
	assertStatus(t, &got, ui.PagerStateStatusMessage, "Columns unaligned")
	if got.FormattedContent != testUnaligned {
		t.Errorf("expected formatted content %q, got %q", testUnaligned, got.FormattedContent)
	}

	next, _ = got.Update(alignKeypress())
	got = next.(CSV2MDModel)
	assertStatus(t, &got, ui.PagerStateStatusMessage, "Columns aligned")
	if got.FormattedContent != testMarkdown {
		t.Errorf("expected formatted content %q, got %q", testMarkdown, got.FormattedContent)
	}
}

func TestAlignKeyWithoutContentOnlyToggles(t *testing.T) {
	t.Parallel()

	m := newSizedModel()
	next, _ := m.Update(alignKeypress())
	got := next.(CSV2MDModel)
	if got.AlignColumns {
		t.Error("expected columns to be unaligned")
	}
	if got.State != ui.PagerStateBrowse {
		t.Errorf("expected browse state, got %v", got.State)
	}
}

func TestAlignKeyShowsConvertError(t *testing.T) {
	t.Parallel()

	m := newSizedModel()
	_ = m.SetContent("a\n\"x")
	next, _ := m.Update(alignKeypress())
	got := next.(CSV2MDModel)
	if got.State != ui.PagerStateErrorMessage {
		t.Errorf("expected error state, got %v", got.State)
	}
}

func TestViewShowsHelp(t *testing.T) {
	t.Parallel()

	m := newSizedModel()
	if strings.Contains(m.View().Content, "toggle column alignment") {
		t.Fatal("expected help to be hidden")
	}
	next, _ := m.Update(tea.KeyPressMsg(tea.Key{Code: '?', Text: "?"}))
	if !strings.Contains(next.(CSV2MDModel).View().Content, "toggle column alignment") {
		t.Error("expected help to be shown")
	}
}

func newSizedModel() *CSV2MDModel {
	m := NewCSV2MDModel(&ui.CommonModel{Width: 80, Height: 24})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	model := next.(CSV2MDModel)
	return &model
}

func assertStatus(t *testing.T, m *CSV2MDModel, state ui.PagerState, message string) {
	t.Helper()

	if m.State != state {
		t.Errorf("expected state %v, got %v", state, m.State)
	}
	if m.StatusMessage != message {
		t.Errorf("expected status message %q, got %q", message, m.StatusMessage)
	}
}

func alignKeypress() tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: 'a', Text: "a"})
}
