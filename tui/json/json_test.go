package json

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/skatkov/devtui/internal/editor"
	"github.com/skatkov/devtui/internal/ui"
)

func TestFormatJSONOnlyChangesWhitespace(t *testing.T) {
	input := `{"id":1234567890123456789,"zeta":1,"alpha":2.50,"u":"a&b<c>"}`
	want := `{
  "id": 1234567890123456789,
  "zeta": 1,
  "alpha": 2.50,
  "u": "a&b<c>"
}
`
	if got := FormatJSON(input); got != want {
		t.Errorf("FormatJSON() = %q, want %q", got, want)
	}
}

func TestFormatJSONReturnsInvalidInputUnchanged(t *testing.T) {
	input := `{"a":`
	if got := FormatJSON(input); got != input {
		t.Errorf("FormatJSON() = %q, want %q", got, input)
	}
}

func TestFormatJSONNewlineTerminatedInputIsIdempotent(t *testing.T) {
	for _, input := range []string{"{}", "{}\n", "{}\n\n", "{\"a\":1}\r\n", "  [1,2] \t\n"} {
		once := FormatJSON(input)
		if strings.HasSuffix(once, "\n\n") || !strings.HasSuffix(once, "\n") {
			t.Errorf("FormatJSON(%q) = %q, want exactly one trailing newline", input, once)
		}
		if twice := FormatJSON(once); twice != once {
			t.Errorf("FormatJSON(FormatJSON(%q)) = %q, want %q", input, twice, once)
		}
	}
	if got, want := FormatJSON("{}\n"), "{}\n"; got != want {
		t.Errorf("FormatJSON(%q) = %q, want %q", "{}\n", got, want)
	}
}

func TestFormatJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"object", `{"b":1,"a":[true,null]}`, "{\n  \"b\": 1,\n  \"a\": [\n    true,\n    null\n  ]\n}\n"},
		{"invalid json", `{"a":`, `{"a":`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := FormatJSON(tt.input); got != tt.want {
				t.Errorf("FormatJSON(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestSetContent(t *testing.T) {
	t.Parallel()

	model := newModel()
	if err := model.SetContent(`{"a":1}`); err != nil {
		t.Fatalf("SetContent() error = %v", err)
	}

	if model.Content != `{"a":1}` {
		t.Errorf("expected raw content to be kept, got %q", model.Content)
	}
	if model.FormattedContent != "{\n  \"a\": 1\n}\n" {
		t.Errorf("expected formatted JSON, got %q", model.FormattedContent)
	}
	if !strings.Contains(model.Viewport.GetContent(), "\x1b[") {
		t.Errorf("expected highlighted viewport content, got %q", model.Viewport.GetContent())
	}
}

func TestEditorFinishedMsgSetsContent(t *testing.T) {
	t.Parallel()

	model := updateModel(t, newModel(), editor.EditorFinishedMsg{Content: `[1]`})

	if model.FormattedContent != "[\n  1\n]\n" {
		t.Errorf("expected formatted JSON, got %q", model.FormattedContent)
	}
	if model.State != ui.PagerStateStatusMessage {
		t.Errorf("expected status message state, got %v", model.State)
	}
	if model.StatusMessage != "Pasted. Press 'c' to copy" {
		t.Errorf("expected paste status, got %q", model.StatusMessage)
	}
}

func TestEditorFinishedMsgWithErrorShowsError(t *testing.T) {
	t.Parallel()

	model := updateModel(t, newModel(), editor.EditorFinishedMsg{Err: errors.New("editor failed"), Content: `[1]`})

	if model.Content != "" {
		t.Errorf("expected content to stay empty, got %q", model.Content)
	}
	if model.State != ui.PagerStateErrorMessage {
		t.Errorf("expected error message state, got %v", model.State)
	}
	if model.StatusMessage != "editor failed" {
		t.Errorf("expected editor error, got %q", model.StatusMessage)
	}
}

func TestStatusMessageTimeoutReturnsToBrowse(t *testing.T) {
	t.Parallel()

	model := updateModel(t, newModel(), editor.EditorFinishedMsg{Content: `[1]`})
	model = updateModel(t, model, ui.StatusMessageTimeoutMsg{})

	if model.State != ui.PagerStateBrowse {
		t.Errorf("expected browse state, got %v", model.State)
	}
}

func TestViewShowsHelp(t *testing.T) {
	t.Parallel()

	model := updateModel(t, newModel(), tea.WindowSizeMsg{Width: 80, Height: 24})
	if strings.Contains(model.View().Content, "copy formatted JSON") {
		t.Fatal("expected help to be hidden")
	}

	model = updateModel(t, model, textKeypress('?'))
	if !strings.Contains(model.View().Content, "copy formatted JSON") {
		t.Errorf("expected help in view, got %q", model.View().Content)
	}
}

func newModel() JsonModel {
	return NewJsonModel(&ui.CommonModel{Width: 80, Height: 24})
}

func updateModel(t *testing.T, model JsonModel, msg tea.Msg) JsonModel {
	t.Helper()

	next, _ := model.Update(msg)
	return next.(JsonModel)
}

func textKeypress(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: r, Text: string(r)})
}
