package json2toon

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/alecthomas/chroma/v3"
	"github.com/alecthomas/chroma/v3/lexers"
	"github.com/skatkov/devtui/internal/editor"
	"github.com/skatkov/devtui/internal/ui"
)

func TestNewJsonToonModel(t *testing.T) {
	t.Parallel()

	common := &ui.CommonModel{Width: 80, Height: 24}
	model := NewJsonToonModel(common)

	if model.Title != Title || model.Common != common {
		t.Errorf("unexpected model header/common: title=%q common=%v", model.Title, model.Common)
	}
	if model.indent != 2 || model.lengthMarker != "" {
		t.Errorf("unexpected defaults: indent=%d lengthMarker=%q", model.indent, model.lengthMarker)
	}
}

func TestIndentKeyTogglesIndent(t *testing.T) {
	t.Parallel()

	model := updateModel(t, newModel(), editor.EditorFinishedMsg{Content: `{"user":{"id":1}}`})

	model = updateModel(t, model, textKeypress('i'))
	if model.FormattedContent != "user:\n    id: 1" {
		t.Errorf("expected four-space indent, got %q", model.FormattedContent)
	}
	if model.StatusMessage != "Indent: 4 spaces" {
		t.Errorf("expected indent status, got %q", model.StatusMessage)
	}

	model = updateModel(t, model, textKeypress('i'))
	if model.indent != 2 {
		t.Errorf("expected indent 2 after second toggle, got %d", model.indent)
	}
}

func TestLengthMarkerKeyTogglesMarker(t *testing.T) {
	t.Parallel()

	model := updateModel(t, newModel(), editor.EditorFinishedMsg{Content: `{"tags":["a","b"]}`})

	model = updateModel(t, model, textKeypress('l'))
	if model.FormattedContent != "tags[#2]: a,b" {
		t.Errorf("expected length marker, got %q", model.FormattedContent)
	}
	if model.StatusMessage != "Length marker: on" {
		t.Errorf("expected length marker status, got %q", model.StatusMessage)
	}

	model = updateModel(t, model, textKeypress('l'))
	if model.FormattedContent != "tags[2]: a,b" {
		t.Errorf("expected no length marker, got %q", model.FormattedContent)
	}
	if model.StatusMessage != "Length marker: off" {
		t.Errorf("expected length marker status, got %q", model.StatusMessage)
	}
}

func TestOptionKeysWithoutContentShowNoStatus(t *testing.T) {
	t.Parallel()

	for _, key := range []rune{'i', 'l'} {
		model := updateModel(t, newModel(), textKeypress(key))
		if model.State != ui.PagerStateBrowse {
			t.Errorf("expected browse state after %q, got %v", key, model.State)
		}
	}
}

func TestOptionKeysWithInvalidContentShowError(t *testing.T) {
	t.Parallel()

	for _, key := range []rune{'i', 'l'} {
		model := newModel()
		model.Content = `{`

		model = updateModel(t, model, textKeypress(key))
		if model.State != ui.PagerStateErrorMessage {
			t.Errorf("expected error state after %q, got %v", key, model.State)
		}
		if !strings.HasPrefix(model.StatusMessage, "error converting JSON to TOON") {
			t.Errorf("expected conversion error after %q, got %q", key, model.StatusMessage)
		}
	}
}

func TestEditorFinishedMsgSetsContent(t *testing.T) {
	t.Parallel()

	model := updateModel(t, newModel(), editor.EditorFinishedMsg{Content: `{"a":1}`})

	if model.FormattedContent != "a: 1" {
		t.Errorf("expected formatted TOON %q, got %q", "a: 1", model.FormattedContent)
	}
	if got := model.Viewport.GetContent(); !strings.Contains(got, "\x1b[38;2;") {
		t.Errorf("expected truecolor highlighted TOON in viewport, got %q", got)
	}
	if model.StatusMessage != "Pasted. Press 'c' to copy result." {
		t.Errorf("expected paste status, got %q", model.StatusMessage)
	}
}

func TestToonHighlighting(t *testing.T) {
	t.Parallel()

	input := `{
		"name": "Alice",
		"active": true,
		"items": [{"id": 1, "name": "Widget"}, {"id": 2, "name": "Gadget"}],
		"mixed": [{"k": 1}, {"k": 2, "extra": "x"}]
	}`
	model := newModel()
	model.lengthMarker = "#"
	if err := model.SetContent(input); err != nil {
		t.Fatalf("SetContent() error = %v", err)
	}

	got := model.Viewport.GetContent()
	// Verify each token class across multiple lines (also exercises Pop(1) transitions out of line_value and fields).
	for _, want := range []string{
		"\x1b[38;2;129;161;193mname\x1b[0m",        // key on first line
		"\x1b[38;2;163;190;140mAlice\x1b[0m",       // string value
		"\x1b[38;2;129;161;193mactive\x1b[0m",      // key after line_value Pop(1)
		"\x1b[1m\x1b[38;2;129;161;193mtrue\x1b[0m", // boolean keyword
		"\x1b[38;2;143;188;187mid\x1b[0m",          // tabular field header inside fields state
		"\x1b[38;2;180;142;173m1\x1b[0m",           // numeric cell after fields Pop(1)
		"\x1b[38;2;163;190;140mWidget\x1b[0m",      // string cell after fields Pop(1)
		"\x1b[38;2;129;161;193mextra\x1b[0m",       // nested key after tabular array
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected highlighted TOON to contain %q, got %q", want, got)
		}
	}

	it, err := lexers.Get("toon").Tokenise(model.FormattedContent)
	if err != nil {
		t.Fatalf("Tokenise() error = %v", err)
	}
	for tok := range it {
		if tok.Type == chroma.Error {
			t.Errorf("unexpected chroma.Error token %q", tok.Value)
		}
	}
}

func TestHelpViewShowsCurrentOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		indent       int
		lengthMarker string
		want         []string
	}{
		{"defaults", 2, "", []string{"toggle indent (current: 2)", "toggle length marker (current: off)"}},
		{"toggled", 4, "#", []string{"toggle indent (current: 4)", "toggle length marker (current: on)"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			model := newModel()
			model.indent = tt.indent
			model.lengthMarker = tt.lengthMarker

			help := model.helpView()
			for _, want := range tt.want {
				if !strings.Contains(help, want) {
					t.Errorf("expected help to contain %q, got %q", want, help)
				}
			}
		})
	}
}

func TestViewShowsHelp(t *testing.T) {
	t.Parallel()

	model := updateModel(t, newModel(), tea.WindowSizeMsg{Width: 80, Height: 24})
	if strings.Contains(model.View().Content, "copy TOON") {
		t.Fatal("expected help to be hidden")
	}

	model = updateModel(t, model, textKeypress('?'))
	if !strings.Contains(model.View().Content, "copy TOON") {
		t.Errorf("expected help in view, got %q", model.View().Content)
	}
}

func newModel() JsonToonModel {
	return NewJsonToonModel(&ui.CommonModel{Width: 80, Height: 24})
}

func updateModel(t *testing.T, model JsonToonModel, msg tea.Msg) JsonToonModel {
	t.Helper()

	next, _ := model.Update(msg)
	return next.(JsonToonModel)
}

func textKeypress(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: r, Text: string(r)})
}
