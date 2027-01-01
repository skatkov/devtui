package uuiddecode

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/internal/uitest"
)

const sampleUUID = "4326ff5f-774d-4506-a18c-4bc50c761863"

func TestUUIDDecodeShowsDecodedFields(t *testing.T) {
	t.Parallel()

	model := submitUUID(newTestModel(24), sampleUUID)
	if model.Form.State != huh.StateCompleted {
		t.Fatalf("expected form to complete, got state %v", model.Form.State)
	}

	view := model.View()
	if !view.AltScreen {
		t.Fatal("expected alt screen view")
	}
	content := view.Content
	for _, want := range []string{"Standard String Format", sampleUUID, "Version", "4"} {
		if !strings.Contains(content, want) {
			t.Fatalf("expected view to contain %q, got %q", want, content)
		}
	}
	if width := lipgloss.Width(strings.TrimSpace(strings.Split(content, "\n")[1])); width != 100 {
		t.Fatalf("expected table width 100, got %d", width)
	}
}

func TestUUIDDecodeRejectsInvalidUUID(t *testing.T) {
	t.Parallel()

	model := submitUUID(newTestModel(24), "not-a-uuid")
	if model.Form.State != huh.StateNormal {
		t.Fatalf("expected form to stay open, got state %v", model.Form.State)
	}
	if !strings.Contains(model.View().Content, Title) {
		t.Fatalf("expected title in form view, got %q", model.View().Content)
	}
}

func newTestModel(height int) *UUIDDecode {
	common := &ui.CommonModel{Width: 80, Height: 24, Styles: ui.NewStyle()}
	model := NewUUIDDecodeModel(common)
	model = uitest.Batch(model, model.Init()).(*UUIDDecode)
	return uitest.Update(model, tea.WindowSizeMsg{Width: 80, Height: height}).(*UUIDDecode)
}

func submitUUID(model *UUIDDecode, value string) *UUIDDecode {
	m := uitest.Type(model, value)
	return uitest.Update(m, uitest.Key(tea.KeyEnter)).(*UUIDDecode)
}
