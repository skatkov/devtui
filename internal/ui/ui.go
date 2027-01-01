package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"miren.dev/proof/constrain"
)

func _() {
	constrain.Needs(constrain.Clock, constrain.Fs, constrain.Env, constrain.Proc)
}

const AppTitle = "DevTUI"

type ReturnToListMsg struct {
	Common *CommonModel
}

type CommonModel struct {
	Width  int
	Height int

	LastSelectedItem int

	Styles *Styles
}

const StatusMessageTimeout = time.Second * 3 // how long to show status messages like "stashed!"

const (
	StatusBarHeight = 1
	Ellipsis        = "…"
)

type PagerState int

// KeyBinding describes a single keyboard shortcut shown in TUI help and docs.
type KeyBinding struct {
	Key         string
	Description string
}

const (
	PagerStateBrowse PagerState = iota
	PagerStateStatusMessage
	PagerStateErrorMessage
)

type StatusMessageTimeoutMsg struct {
	seq int
}

func statusMessageTick(d time.Duration, seq int) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg {
		return StatusMessageTimeoutMsg{seq: seq}
	})
}

func AltScreenView(content string) tea.View {
	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func WithAltScreen(v tea.View) tea.View {
	v.AltScreen = true
	return v
}

func Indent(s string, n int) string {
	constrain.Needs()
	constrain.Ensures(func(res string) bool { return (n > 0 && len(s) > 0) || len(res) == len(s) })
	if n <= 0 || s == "" {
		return s
	}
	l := strings.Split(s, "\n")
	b := strings.Builder{}
	i := strings.Repeat(" ", n)
	for _, v := range l {
		fmt.Fprintf(&b, "%s%s\n", i, v)
	}
	return b.String()
}
