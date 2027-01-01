package uitest

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

type (
	chainMsg      struct{ remaining int }
	batchChainMsg struct{ remaining int }
	textMsg       string
)

type stubModel struct {
	count int
	text  string
}

func (m stubModel) Init() tea.Cmd  { return nil }
func (m stubModel) View() tea.View { return tea.NewView(m.text) }

func (m stubModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case chainMsg:
		m.count++
		if msg.remaining > 0 {
			return m, func() tea.Msg { return chainMsg{remaining: msg.remaining - 1} }
		}
	case batchChainMsg:
		m.count++
		if msg.remaining > 0 {
			return m, tea.Batch(
				func() tea.Msg { return batchChainMsg{remaining: msg.remaining - 1} },
				func() tea.Msg { return nil },
			)
		}
	case textMsg:
		m.text += string(msg)
	case tea.KeyPressMsg:
		if msg.Text != "" {
			m.text += msg.Text
		} else if msg.Code == tea.KeyEnter {
			m.text += "\n"
		}
	}
	return m, nil
}

func TestUpdateAndBatch(t *testing.T) {
	t.Parallel()

	// Chain stops at depth > 3 (initial Update + 4 recursive steps = 5 total).
	got := Update(stubModel{}, chainMsg{remaining: 10}).(stubModel)
	if got.count != 5 {
		t.Fatalf("expected 5 chain updates (depth cap 3), got %d", got.count)
	}

	// Batch drains sub-commands in order.
	batched := Batch(stubModel{}, tea.Batch(
		func() tea.Msg { return textMsg("a") },
		func() tea.Msg { return textMsg("b") },
	)).(stubModel)
	if batched.text != "ab" {
		t.Fatalf("expected batched text %q, got %q", "ab", batched.text)
	}

	// Nested tea.Batch chains also respect the depth cap (initial Update + 2 batch rounds = 3).
	nestedBatch := Update(stubModel{}, batchChainMsg{remaining: 10}).(stubModel)
	if nestedBatch.count != 3 {
		t.Fatalf("expected 3 batched chain updates (depth cap 3), got %d", nestedBatch.count)
	}

	// Blocking commands time out cleanly.
	slow := Batch(stubModel{}, func() tea.Msg {
		time.Sleep(500 * time.Millisecond)
		return textMsg("late")
	}).(stubModel)
	if slow.text != "" {
		t.Fatalf("expected slow command to be dropped, got %q", slow.text)
	}
}

func TestKeyAndType(t *testing.T) {
	t.Parallel()

	m := Type(stubModel{}, "hi")
	m = Update(m, Key(tea.KeyEnter))
	if got := m.(stubModel).text; got != "hi\n" {
		t.Fatalf("expected %q, got %q", "hi\n", got)
	}
}
