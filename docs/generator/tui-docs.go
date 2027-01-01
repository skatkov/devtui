package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/skatkov/devtui/internal/ui"
	"github.com/skatkov/devtui/tui/root"
)

type TUIModule struct {
	Name        string
	Title       string
	Description string
	KeyBindings []ui.KeyBinding
}

func modulesFromCatalog(tools []root.ToolInfo) []TUIModule {
	modules := make([]TUIModule, len(tools))
	for i, tool := range tools {
		modules[i] = TUIModule{
			Name:        tool.Name,
			Title:       tool.Title,
			Description: generateDescriptionFromTitle(tool.Title),
			KeyBindings: tool.KeyBindings,
		}
	}
	return modules
}

func generateDescriptionFromTitle(title string) string {
	title = strings.ToLower(title)

	if strings.Contains(title, "formatter") {
		return "A text formatting tool that prettifies and standardizes code or data format."
	}
	if strings.Contains(title, "converter") {
		return "A data conversion tool that transforms content between different formats."
	}
	if strings.Contains(title, "encoder") {
		return "An encoding tool that transforms text into encoded format."
	}
	if strings.Contains(title, "decoder") {
		return "A decoding tool that transforms encoded content back to readable format."
	}
	if strings.Contains(title, "generator") {
		return "A utility tool that generates new content based on specified parameters."
	}
	if strings.Contains(title, "parser") {
		return "A parsing tool that analyzes and interprets structured content."
	}
	if strings.Contains(title, "renderer") {
		return "A rendering tool that displays content in a formatted view."
	}

	return "An interactive TUI tool for text processing and manipulation."
}

func generateTUIDocumentation(modules []TUIModule, sitePath string) error {
	if err := os.MkdirAll(sitePath, 0o755); err != nil {
		return err
	}

	if err := generateIndexFile(sitePath); err != nil {
		return err
	}

	current := map[string]bool{"index.md": true}
	for _, module := range modules {
		if err := generateModuleFile(sitePath, module); err != nil {
			return err
		}
		current[module.Name+".md"] = true
	}

	return removeStaleModuleFiles(sitePath, current)
}

// removeStaleModuleFiles deletes generated pages for TUI modules that no longer exist,
// so renamed modules don't leave duplicate pages behind.
func removeStaleModuleFiles(sitePath string, current map[string]bool) error {
	entries, err := os.ReadDir(sitePath)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".md") || current[name] {
			continue
		}
		if err := os.Remove(filepath.Join(sitePath, name)); err != nil {
			return err
		}
		fmt.Printf("Removed stale TUI page %s\n", name)
	}
	return nil
}

func generateIndexFile(sitePath string) error {
	content := `---
title: TUI
nav_order: 4
description: "DevTUI's interactive terminal tools: JSON, YAML, TOML, CSV and Markdown formatters, converters and viewers in one keyboard-driven menu."
---

# TUI (Terminal User Interface)

## Getting Started

To access the TUI interface, simply run:

` + "```bash\ndevtui\n```" + `

This will open the main menu where you can select any of the available tools using arrow keys and Enter.

## Common Key Bindings

Most TUI tools share these common key bindings:

- **q/Ctrl+C** - Quit and return to main menu
- **?** - Toggle help view
- **c** - Copy output to clipboard
- **v** - Paste content from clipboard
- **e** - Edit content in external editor
- **↑/k** - Navigate up
- **↓/j** - Navigate down
`

	return os.WriteFile(filepath.Join(sitePath, "index.md"), []byte(content), 0o644)
}

func generateModuleFile(sitePath string, module TUIModule) error {
	var builder strings.Builder

	description := fmt.Sprintf("%s in your terminal with DevTUI. %s Usage and key bindings.", module.Title, module.Description)

	fmt.Fprintf(&builder, `---
title: %s
parent: TUI
description: %q
---

# %s

## Usage

1. Run `+"`devtui`"+` to open the main menu
2. Select "`+module.Title+`" from the list
3. Use the key bindings below to interact with the tool
4. Press `+"`q`"+` or `+"`Ctrl+C`"+` to return to the main menu

## Key Bindings

`, module.Title, description, module.Title)

	if len(module.KeyBindings) > 0 {
		builder.WriteString("| Key | Action |\n|-----|--------|\n")
		for _, binding := range module.KeyBindings {
			fmt.Fprintf(&builder, "| `%s` | %s |\n", binding.Key, binding.Description)
		}
	} else {
		builder.WriteString("Standard key bindings apply (see main TUI documentation).\n")
	}

	builder.WriteString("\n\n")

	filename := module.Name + ".md"
	return os.WriteFile(filepath.Join(sitePath, filename), []byte(builder.String()), 0o644)
}

// GenerateTUIDocumentation writes a page per registered TUI tool into sitePath.
func GenerateTUIDocumentation(sitePath string) error {
	modules := modulesFromCatalog(root.Catalog())
	if err := generateTUIDocumentation(modules, sitePath); err != nil {
		return fmt.Errorf("failed to generate TUI documentation: %w", err)
	}

	fmt.Printf("Generated documentation for %d TUI modules\n", len(modules))
	return nil
}
