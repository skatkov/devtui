package root

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/adrg/xdg"
	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/internal/uitest"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func TestNewListModelLayout(t *testing.T) {
	useTempConfig(t)

	m := newListModel(&ui.CommonModel{})
	if m.list.Width() != defaultListWidth || m.list.Height() != listHeight {
		t.Fatalf("expected default size %dx%d, got %dx%d", defaultListWidth, listHeight, m.list.Width(), m.list.Height())
	}

	sized := newListModel(&ui.CommonModel{Width: 100, Height: 30})
	if sized.list.Width() != 100 || sized.list.Height() != 30 {
		t.Fatalf("expected custom size 100x30, got %dx%d", sized.list.Width(), sized.list.Height())
	}

	lines := strings.Split(stripANSI(m.View().Content), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}

	want := []string{
		"",
		"   DevTUI",
		"",
		"  25 tools",
		"",
		"│ Base64 Encoder",
		"  Base64 Decoder",
		"  UUID Decoder",
		"  Number Base Converter",
		"  UUID Generator",
		"",
		"  •••••",
		"",
		"  ↑/k up • ↓/j down • / filter • q quit • ? more",
		"",
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Fatalf("unexpected menu layout:\nGOT:\n%s\nWANT:\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
	if len(lines) != listHeight {
		t.Fatalf("expected menu height %d, got %d", listHeight, len(lines))
	}
}

func TestListFilterCanonicalBehaviorAndStyling(t *testing.T) {
	useTempConfig(t)

	m := newListModel(&ui.CommonModel{Width: 80, Height: 24})
	if got, want := m.list.FilterInput.Styles().Focused.Prompt.Render("Filter: "), m.list.Styles.Filter.Focused.Prompt.Render("Filter: "); got != want {
		t.Fatalf("expected FilterInput to use list.Styles.Filter prompt styling, got %q want %q", got, want)
	}

	// Open filter: top padding stays aligned with title bar (line 0 blank, line 1 Filter:).
	var model tea.Model = m
	model = uitest.Update(model, tea.KeyPressMsg(tea.Key{Code: '/', Text: "/"}))
	lines := strings.Split(stripANSI(model.View().Content), "\n")
	if strings.TrimSpace(lines[0]) != "" || !strings.HasPrefix(lines[1], "  Filter:") {
		t.Fatalf("expected Filter bar on line 1 below blank line, got line0=%q line1=%q", lines[0], lines[1])
	}

	// Type filter and drain async filter command.
	for _, r := range "json" {
		model = uitest.Update(model, tea.KeyPressMsg(tea.Key{Code: r, Text: string(r)}))
	}
	filteredView := model.View().Content
	plainFiltered := stripANSI(filteredView)
	if !strings.Contains(plainFiltered, "filtered") {
		t.Fatalf("expected status bar to report filtered count, got %q", plainFiltered)
	}
	if !strings.Contains(filteredView, ";4m") && !strings.Contains(filteredView, "[4m") && !strings.Contains(filteredView, "[4;") {
		t.Fatalf("expected matched filter runes to be underlined, got %q", filteredView)
	}

	// First enter while typing applies the filter instead of launching a tool.
	model = uitest.Update(model, uitest.Key(tea.KeyEnter))
	lm, ok := model.(*listModel)
	if !ok {
		t.Fatalf("expected enter while filtering to stay on menu, got %T", model)
	}
	if lm.list.FilterState() != list.FilterApplied {
		t.Fatalf("expected FilterApplied after enter, got %v", lm.list.FilterState())
	}
	if !strings.Contains(stripANSI(lm.View().Content), "“json”") {
		t.Fatalf("expected applied filter in status bar, got %q", stripANSI(lm.View().Content))
	}

	// Second enter opens the selected filtered tool.
	opened, _ := lm.Update(uitest.Key(tea.KeyEnter))
	if _, stillMenu := opened.(*listModel); stillMenu {
		t.Fatal("expected second enter to open the selected filtered tool")
	}
}

func TestNewListModelKeepsMenuOrderWithoutUsage(t *testing.T) {
	useTempConfig(t)

	m := newListModel(&ui.CommonModel{})
	options := getMenuOptions(&ui.CommonModel{})
	for i, item := range m.list.Items() {
		if got := item.(MenuOption).id; got != options[i].id {
			t.Fatalf("expected %q at position %d, got %q", options[i].id, i, got)
		}
	}
	if !m.list.FilteringEnabled() {
		t.Fatal("expected filtering to be enabled")
	}
}

func TestNewListModelSortsByUsage(t *testing.T) {
	writeStats(t, useTempConfig(t), `{"yaml": 3, "json": 5}`)

	m := newListModel(&ui.CommonModel{})
	first := m.list.Items()[0].(MenuOption)
	second := m.list.Items()[1].(MenuOption)
	if first.id != "json" || first.usageCount != 5 || second.id != "yaml" || second.usageCount != 3 {
		t.Fatalf("expected json then yaml, got %+v and %+v", first, second)
	}
}

func TestNewListModelKeepsMenuOrderAmongUnusedTools(t *testing.T) {
	writeStats(t, useTempConfig(t), `{"json": 2}`)

	m := newListModel(&ui.CommonModel{})
	var want []string
	for _, option := range getMenuOptions(&ui.CommonModel{}) {
		if option.id != "json" {
			want = append(want, option.id)
		}
	}
	for i, item := range m.list.Items()[1:] {
		if got := item.(MenuOption).id; got != want[i] {
			t.Fatalf("expected %q at position %d, got %q", want[i], i+1, got)
		}
	}
}

func TestNewListModelReportsBrokenStats(t *testing.T) {
	dir := useTempConfig(t)

	if out := captureStderr(t, func() { newListModel(&ui.CommonModel{}) }); out != "" {
		t.Fatalf("expected no warning without stats, got %q", out)
	}

	writeStats(t, dir, "not json")
	out := captureStderr(t, func() { newListModel(&ui.CommonModel{}) })
	if !strings.Contains(out, "Failed to load usage stats") {
		t.Fatalf("expected load warning, got %q", out)
	}
}

func TestLoadUsageStats(t *testing.T) {
	dir := useTempConfig(t)

	stats, err := loadUsageStats()
	if err != nil || stats == nil || len(stats) != 0 {
		t.Fatalf("expected empty stats without a file, got %v and %v", stats, err)
	}

	writeStats(t, dir, `{"json": 2}`)
	stats, err = loadUsageStats()
	if err != nil || stats["json"] != 2 {
		t.Fatalf("expected json count 2, got %v and %v", stats, err)
	}

	writeStats(t, dir, "not json")
	if _, err := loadUsageStats(); err == nil {
		t.Fatal("expected error for invalid stats")
	}
}

func TestLoadUsageStatsUnreadableFileReturnsError(t *testing.T) {
	dir := useTempConfig(t)
	if err := os.MkdirAll(filepath.Join(dir, "devtui", "usage_stats.json"), 0o750); err != nil {
		t.Fatal(err)
	}

	if _, err := loadUsageStats(); err == nil {
		t.Fatal("expected error when stats path is a directory")
	}
}

func TestSaveUsageStats(t *testing.T) {
	dir := useTempConfig(t)

	if err := saveUsageStats([]MenuOption{{id: "json", usageCount: 2}, {id: "yaml"}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := readStats(t, dir); len(got) != 2 || got["json"] != 2 || got["yaml"] != 0 {
		t.Fatalf("expected json 2 and yaml 0, got %v", got)
	}
	assertPerm(t, filepath.Join(dir, "devtui"), 0o750)
	assertPerm(t, filepath.Join(dir, "devtui", "usage_stats.json"), 0o600)
}

func TestSaveUsageStatsReturnsError(t *testing.T) {
	dir := useTempConfig(t)
	if err := os.WriteFile(filepath.Join(dir, "devtui"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := saveUsageStats(nil); err == nil {
		t.Fatal("expected error when config path is a file")
	}
}

func TestEnterOpensToolAndCountsUsage(t *testing.T) {
	dir := useTempConfig(t)
	common := &ui.CommonModel{Width: 80, Height: 24}
	m := newListModel(common)

	for range 3 {
		m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))
	}
	next, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))

	if _, ok := next.(*listModel); ok {
		t.Fatal("expected the selected tool to open")
	}
	if !sendsWindowSize(cmd, tea.WindowSizeMsg{Width: 80, Height: 24}) {
		t.Fatal("expected the tool to receive the window size")
	}
	if common.LastSelectedItem != 3 {
		t.Fatalf("expected last selected item 3, got %d", common.LastSelectedItem)
	}

	for id, count := range readStats(t, dir) {
		want := 0
		if id == "numbers" {
			want = 1
		}
		if count != want {
			t.Fatalf("expected %s used %d times, got %d", id, want, count)
		}
	}
}

func TestEnterShowsSaveError(t *testing.T) {
	dir := useTempConfig(t)
	m := newListModel(&ui.CommonModel{Width: 80, Height: 24})
	if err := os.WriteFile(filepath.Join(dir, "devtui"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))

	lines := strings.Split(m.View().Content, "\n")
	if len(lines) != 5 || strings.TrimSpace(lines[1]) != "" || !strings.HasPrefix(lines[2], "  Failed to save usage stats:") {
		t.Fatalf("expected padded save error, got %q", m.View().Content)
	}
}

func TestListWindowSizeMsgResizesList(t *testing.T) {
	useTempConfig(t)
	common := &ui.CommonModel{}
	m := newListModel(common)

	_, cmd := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	if cmd != nil {
		t.Fatal("expected no command")
	}
	if common.Width != 100 || common.Height != 40 || m.list.Width() != 100 || m.list.Height() != 40 {
		t.Fatalf("expected 100x40, got common %dx%d list %dx%d", common.Width, common.Height, m.list.Width(), m.list.Height())
	}
}

func TestListQuitKeys(t *testing.T) {
	useTempConfig(t)
	m := newListModel(&ui.CommonModel{})

	for _, key := range []tea.KeyPressMsg{
		tea.KeyPressMsg(tea.Key{Code: 'q', Text: "q"}),
		tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}),
	} {
		_, cmd := m.Update(key)
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("expected quit for %q", key.String())
		}
	}
}

func TestListFilterTakesQAsText(t *testing.T) {
	useTempConfig(t)
	m := newListModel(&ui.CommonModel{})

	for _, r := range "/gq" {
		_, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: r, Text: string(r)}))
		if cmd == nil {
			continue
		}
		if _, ok := cmd().(tea.QuitMsg); ok {
			t.Fatalf("expected %q not to quit", r)
		}
	}
	if got := m.list.FilterValue(); got != "gq" {
		t.Fatalf("expected filter %q, got %q", "gq", got)
	}

	_, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("expected ctrl+c to quit while filtering")
	}
}

func TestRefreshOrder(t *testing.T) {
	useTempConfig(t)
	m := newListModel(&ui.CommonModel{})

	m.RefreshOrder()
	options := getMenuOptions(&ui.CommonModel{})
	for i, item := range m.list.Items() {
		if got := item.(MenuOption).id; got != options[i].id {
			t.Fatalf("expected %q at position %d, got %q", options[i].id, i, got)
		}
	}

	m.items[0].usageCount = 2
	m.items[24].usageCount = 1
	m.RefreshOrder()
	first := m.list.Items()[0].(MenuOption).id
	second := m.list.Items()[1].(MenuOption).id
	if first != options[0].id || second != options[24].id {
		t.Fatalf("expected %q then %q, got %q then %q", options[0].id, options[24].id, first, second)
	}
}

// useTempConfig points the xdg config home at a temporary directory, so tests
// never touch the real usage stats.
func useTempConfig(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	original := xdg.ConfigHome
	xdg.ConfigHome = dir
	t.Cleanup(func() { xdg.ConfigHome = original })

	return dir
}

func writeStats(t *testing.T, dir, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Join(dir, "devtui"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "devtui", "usage_stats.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readStats(t *testing.T, dir string) map[string]int {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, "devtui", "usage_stats.json"))
	if err != nil {
		t.Fatal(err)
	}

	var stats map[string]int
	if err := json.Unmarshal(data, &stats); err != nil {
		t.Fatal(err)
	}
	return stats
}

func assertPerm(t *testing.T, path string, want os.FileMode) {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Fatalf("expected %s to have mode %v, got %v", path, want, got)
	}
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	original := os.Stderr
	os.Stderr = w
	fn()
	os.Stderr = original
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

func TestCatalog(t *testing.T) {
	t.Parallel()

	tools := Catalog()
	if len(tools) != len(getMenuOptions(&ui.CommonModel{})) {
		t.Fatalf("Catalog() len = %d, want %d", len(tools), len(getMenuOptions(&ui.CommonModel{})))
	}
	seen := map[string]ToolInfo{}
	for i, tool := range tools {
		if i > 0 && tools[i-1].Title > tool.Title {
			t.Fatalf("Catalog() not sorted: %q before %q", tools[i-1].Title, tool.Title)
		}
		seen[tool.Name] = tool
	}
	if _, ok := seen["uuid-decode"]; !ok {
		t.Fatal("expected docSlug uuid-decode in Catalog()")
	}
	if _, ok := seen["uuid-generate"]; !ok {
		t.Fatal("expected docSlug uuid-generate in Catalog()")
	}
	if len(seen["json"].KeyBindings) == 0 {
		t.Fatal("expected key bindings for json in Catalog()")
	}
}

func TestSimplePagers(t *testing.T) {
	t.Parallel()

	samples := map[string]struct {
		input string
		want  string
	}{
		"base64-decoder": {"aGVsbG8=", "hello"},
		"json":           {`{"a":1}`, "{\n  \"a\": 1\n}\n"},
		"yaml":           {"a:   1", "a: 1\n"},
		"markdown":       {"# hi", "hi"},
		"jsonstruct":     {`{"a":1}`, "type Root struct"},
		"yamlstruct":     {"a: 1", "type Root struct"},
		"csv2json":       {"a\n1", `"a": "1"`},
		"toml2json":      {"a = 1", `"a": 1`},
		"json2toml":      {`{"a":1}`, "a = 1"},
		"toml":           {"a=1", "a = 1"},
		"html":           {"<div><p>hi</p></div>", "<div>\n  <p>\n    hi\n  </p>\n</div>"},
		"xml":            {"<a><b>1</b></a>", "<a>\n\t  <b>1</b>\n\t</a>"},
		"css":            {"a{b:c}", "a {\n  b: c;\n}\n"},
		"graphql-query":  {"{ a }", "query {\n\ta\n}\n"},
		"jsonrepair":     {"{'a':1,}", `{"a":1}`},
	}

	for id, tc := range samples {
		t.Run(id, func(t *testing.T) {
			t.Parallel()

			var opt *MenuOption
			for _, candidate := range getMenuOptions(&ui.CommonModel{Width: 80, Height: 24}) {
				if candidate.id == id {
					opt = &candidate
					break
				}
			}
			if opt == nil {
				t.Fatalf("missing menu option %q", id)
			}
			m, ok := opt.model().(ui.SimplePager)
			if !ok {
				t.Fatalf("option %q returned %T, want ui.SimplePager", id, opt.model())
			}
			if err := m.SetContent(tc.input); err != nil {
				t.Fatalf("SetContent(%q) error = %v", tc.input, err)
			}
			if !strings.Contains(m.FormattedContent, tc.want) {
				t.Fatalf("FormattedContent = %q, want substring %q", m.FormattedContent, tc.want)
			}
			if id != "base64-decoder" && id != "markdown" {
				if got := m.Viewport.GetContent(); !strings.Contains(got, "\x1b[38;2;") {
					t.Fatalf("Viewport.GetContent() = %q, want truecolor syntax highlighting", got)
				}
			}
			wantMouse := tea.MouseModeNone
			if id == "css" || id == "graphql-query" {
				wantMouse = tea.MouseModeCellMotion
			}
			if got := m.View().MouseMode; got != wantMouse {
				t.Fatalf("MouseMode = %v, want %v", got, wantMouse)
			}
		})
	}
}

func sendsWindowSize(cmd tea.Cmd, want tea.WindowSizeMsg) bool {
	batch, ok := cmd().(tea.BatchMsg)
	if !ok {
		return false
	}
	for _, c := range batch {
		done := make(chan tea.Msg, 1)
		go func() { done <- c() }()
		select {
		case msg := <-done:
			if msg == want {
				return true
			}
		case <-time.After(200 * time.Millisecond):
		}
	}
	return false
}
