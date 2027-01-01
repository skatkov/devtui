package root

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/internal/uitest"
)

func TestRootScreenWithSize(t *testing.T) {
	useTempConfig(t)

	m := RootScreenWithSize(80, 24)
	if m.common.Width != 80 || m.common.Height != 24 || m.common.Styles == nil {
		t.Fatalf("expected styled 80x24 common model, got %+v", m.common)
	}
	if m.currentView != m.listModel || m.Init() != nil {
		t.Fatal("expected root to start on the menu")
	}
}

func TestRootWindowSizeMsgUpdatesCommon(t *testing.T) {
	useTempConfig(t)

	m := RootScreen()
	if m.common.Width != 0 || m.common.Height != 0 {
		t.Fatalf("expected zero initial size, got %dx%d", m.common.Width, m.common.Height)
	}
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	if m.common.Width != 100 || m.common.Height != 40 || m.listModel.list.Width() != 100 {
		t.Fatalf("expected 100x40, got %dx%d", m.common.Width, m.common.Height)
	}
}

func TestRootReturnToListRestoresSelection(t *testing.T) {
	useTempConfig(t)

	m := RootScreen()
	common := &ui.CommonModel{Width: 90, Height: 30, LastSelectedItem: 2}
	next, _ := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	if next.(RootModel).currentView == m.listModel {
		t.Fatal("expected a tool to open")
	}

	next, _ = next.Update(ui.ReturnToListMsg{Common: common})
	got := next.(RootModel)
	if got.currentView != got.listModel || got.listModel.common != common {
		t.Fatal("expected the menu with the returned common model")
	}
	if got.listModel.list.Index() != 2 || got.listModel.list.Width() != 90 {
		t.Fatalf("expected selection 2 at width 90, got %d at %d", got.listModel.list.Index(), got.listModel.list.Width())
	}
	if !got.View().AltScreen {
		t.Fatal("expected alt screen view")
	}
}

func TestRootReturnToListPreservesAppliedFilterMatches(t *testing.T) {
	useTempConfig(t)

	var model tea.Model = RootScreenWithSize(80, 24)
	model = uitest.Update(model, tea.KeyPressMsg(tea.Key{Code: '/', Text: "/"}))
	for _, r := range "mark" {
		model = uitest.Update(model, tea.KeyPressMsg(tea.Key{Code: r, Text: string(r)}))
	}
	// Apply filter, then open the selected tool.
	model = uitest.Update(model, uitest.Key(tea.KeyEnter))
	model = uitest.Update(model, uitest.Key(tea.KeyEnter))

	if model.(RootModel).currentView == model.(RootModel).listModel {
		t.Fatal("expected filtered tool to open")
	}

	// Return to the menu with Esc; RefreshOrder must re-run the filter command.
	model = uitest.Update(model, uitest.Key(tea.KeyEscape))
	plain := stripANSI(model.View().Content)
	if strings.Contains(plain, "No tools.") {
		t.Fatalf("expected filtered matches after returning from tool, got:\n%s", plain)
	}
	if !strings.Contains(plain, "Markdown Renderer") {
		t.Fatalf("expected Markdown Renderer in filtered menu after return, got:\n%s", plain)
	}
}
