package generator

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/tui/root"
)

func readFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestGenerateDescriptionFromTitle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		title string
		want  string
	}{
		{"JSON Formatter", "A text formatting tool that prettifies and standardizes code or data format."},
		{"CSV to JSON Converter", "A data conversion tool that transforms content between different formats."},
		{"Base64 Encoder", "An encoding tool that transforms text into encoded format."},
		{"Base64 Decoder", "A decoding tool that transforms encoded content back to readable format."},
		{"UUID Generator", "A utility tool that generates new content based on specified parameters."},
		{"Cron Job Parser", "A parsing tool that analyzes and interprets structured content."},
		{"Markdown Renderer", "A rendering tool that displays content in a formatted view."},
		{"JSON Repair", "An interactive TUI tool for text processing and manipulation."},
	}

	for _, tt := range tests {
		if got := generateDescriptionFromTitle(tt.title); got != tt.want {
			t.Errorf("generateDescriptionFromTitle(%q) = %q, want %q", tt.title, got, tt.want)
		}
	}
}

func TestModulesFromCatalog(t *testing.T) {
	t.Parallel()

	tools := []root.ToolInfo{
		{Name: "json", Title: "JSON Formatter", KeyBindings: []ui.KeyBinding{{Key: "c", Description: "copy"}}},
	}
	want := []TUIModule{
		{
			Name:        "json",
			Title:       "JSON Formatter",
			Description: "A text formatting tool that prettifies and standardizes code or data format.",
			KeyBindings: []ui.KeyBinding{{Key: "c", Description: "copy"}},
		},
	}
	if got := modulesFromCatalog(tools); !reflect.DeepEqual(got, want) {
		t.Errorf("modulesFromCatalog() = %+v, want %+v", got, want)
	}
}

func TestGenerateTUIDocumentationWritesFiles(t *testing.T) {
	t.Parallel()

	sitePath := filepath.Join(t.TempDir(), "site", "tui")
	modules := []TUIModule{
		{Name: "json", Title: "JSON Formatter", KeyBindings: []ui.KeyBinding{{Key: "c", Description: "copy text"}}},
		{Name: "cron", Title: "Cron Parser"},
	}
	if err := generateTUIDocumentation(modules, sitePath); err != nil {
		t.Fatal(err)
	}

	usage := "## Usage\n\n" +
		"1. Run `devtui` to open the main menu\n" +
		"2. Select \"%s\" from the list\n" +
		"3. Use the key bindings below to interact with the tool\n" +
		"4. Press `q` or `Ctrl+C` to return to the main menu\n\n" +
		"## Key Bindings\n\n"
	tests := []struct {
		file string
		want string
	}{
		{
			"json.md",
			"---\ntitle: JSON Formatter\nparent: TUI\ndescription: \"JSON Formatter in your terminal with DevTUI.  Usage and key bindings.\"\n---\n\n# JSON Formatter\n\n" +
				strings.Replace(usage, "%s", "JSON Formatter", 1) +
				"| Key | Action |\n|-----|--------|\n| `c` | copy text |\n\n\n",
		},
		{
			"cron.md",
			"---\ntitle: Cron Parser\nparent: TUI\ndescription: \"Cron Parser in your terminal with DevTUI.  Usage and key bindings.\"\n---\n\n# Cron Parser\n\n" +
				strings.Replace(usage, "%s", "Cron Parser", 1) +
				"Standard key bindings apply (see main TUI documentation).\n\n\n",
		},
	}
	for _, tt := range tests {
		if got := readFile(t, filepath.Join(sitePath, tt.file)); got != tt.want {
			t.Errorf("%s = %q, want %q", tt.file, got, tt.want)
		}
	}

	if index := readFile(t, filepath.Join(sitePath, "index.md")); !strings.HasPrefix(index, "---\ntitle: TUI\nnav_order: 4\ndescription: ") {
		t.Errorf("expected index front matter, got %q", index)
	}
}

func TestGenerateTUIDocumentation(t *testing.T) {
	t.Parallel()

	sitePath := filepath.Join(t.TempDir(), "tui")
	if err := GenerateTUIDocumentation(sitePath); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"index.md", "cron.md", "json.md", "uuid-decode.md", "uuid-generate.md"} {
		if _, err := os.Stat(filepath.Join(sitePath, file)); err != nil {
			t.Errorf("expected %s to be generated: %v", file, err)
		}
	}
}

func TestGenerateTUIDocumentationReturnsErrorOnBadPath(t *testing.T) {
	t.Parallel()

	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	err := GenerateTUIDocumentation(filepath.Join(blocker, "tui"))
	if err == nil || !strings.Contains(err.Error(), "failed to generate TUI documentation") {
		t.Fatalf("expected generate error, got %v", err)
	}
}

func TestRemoveStaleModuleFiles(t *testing.T) {
	t.Parallel()

	sitePath := t.TempDir()
	for _, name := range []string{"json.md", "old.md", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(sitePath, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(sitePath, "dir.md"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := removeStaleModuleFiles(sitePath, map[string]bool{"json.md": true}); err != nil {
		t.Fatalf("removeStaleModuleFiles() error = %v", err)
	}

	entries, err := os.ReadDir(sitePath)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if want := []string{"dir.md", "json.md", "notes.txt"}; !reflect.DeepEqual(names, want) {
		t.Errorf("left %v, want %v", names, want)
	}
}

func TestRemoveStaleModuleFilesMissingDirReturnsError(t *testing.T) {
	t.Parallel()

	if err := removeStaleModuleFiles(filepath.Join(t.TempDir(), "missing"), nil); err == nil {
		t.Fatal("expected an error for a missing directory")
	}
}

func TestRemoveStaleModuleFilesReturnsRemoveError(t *testing.T) {
	t.Parallel()

	if os.Getuid() == 0 {
		t.Skip("root can remove files from a read-only directory")
	}
	sitePath := t.TempDir()
	if err := os.WriteFile(filepath.Join(sitePath, "old.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(sitePath, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(sitePath, 0o755) })

	if err := removeStaleModuleFiles(sitePath, nil); err == nil {
		t.Fatal("expected the error of removing old.md")
	}
}
