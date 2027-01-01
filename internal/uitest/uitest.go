package uitest

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"miren.dev/proof/constrain"
)

func _() {
	constrain.Needs(constrain.Clock)
}

// Update sends msg to model and drains immediate follow-up commands.
func Update(model tea.Model, msg tea.Msg) tea.Model {
	next, cmd := model.Update(msg)
	return Batch(next, cmd)
}

// Batch drains immediate commands up to a small depth, dropping blocking ticks.
func Batch(model tea.Model, cmd tea.Cmd) tea.Model {
	return runCmd(model, cmd, 0)
}

func runCmd(model tea.Model, cmd tea.Cmd, depth int) tea.Model {
	if cmd == nil || depth > 3 {
		return model
	}

	done := make(chan tea.Msg, 1) //gooze:ignore numbers reason="buffer of 1 prevents goroutine leak when cmd finishes after timeout"
	go func() { done <- cmd() }()

	var msg tea.Msg
	select {
	case msg = <-done:
	case <-time.After(200 * time.Millisecond):
		return model
	}

	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			model = runCmd(model, c, depth+1)
		}
		return model
	}

	next, nextCmd := model.Update(msg)
	return runCmd(next, nextCmd, depth+1)
}

// Key returns a KeyPressMsg for a non-printable key code (e.g. tea.KeyEnter).
func Key(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: code})
}

// Type sends each rune in text as a KeyPressMsg.
func Type(model tea.Model, text string) tea.Model {
	for _, r := range text {
		model, _ = model.Update(tea.KeyPressMsg(tea.Key{Code: r, Text: string(r)}))
	}
	return model
}
