package root

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/adrg/xdg"
	"github.com/skatkov/devtui/internal/ui"
	base64encoder "github.com/skatkov/devtui/tui/base64-encoder"
	cron "github.com/skatkov/devtui/tui/cron"
	"github.com/skatkov/devtui/tui/csv2md"
	"github.com/skatkov/devtui/tui/iban"
	"github.com/skatkov/devtui/tui/json2toon"
	"github.com/skatkov/devtui/tui/numbers"
	urlextractor "github.com/skatkov/devtui/tui/url-extractor"
	uuiddecode "github.com/skatkov/devtui/tui/uuid-decode"
	uuidgenerate "github.com/skatkov/devtui/tui/uuid-generate"
)

const listHeight = 15

type listModel struct {
	list   list.Model
	err    string
	common *ui.CommonModel
	items  []MenuOption
}

var (
	itemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	paginationStyle   = lipgloss.NewStyle().PaddingLeft(4)
	helpStyle         = lipgloss.NewStyle().Padding(1, 0, 1, 2)
)

type MenuOption struct {
	id         string
	docSlug    string
	title      string
	keys       []ui.KeyBinding
	model      func() tea.Model
	usageCount int
}

// ToolInfo describes a registered TUI tool for documentation generation.
type ToolInfo struct {
	Name        string
	Title       string
	KeyBindings []ui.KeyBinding
}

// Catalog returns every registered TUI tool sorted alphabetically by title.
func Catalog() []ToolInfo {
	options := getMenuOptions(&ui.CommonModel{})
	tools := make([]ToolInfo, len(options))
	for i, opt := range options {
		tools[i] = ToolInfo{
			Name:        cmp.Or(opt.docSlug, opt.id),
			Title:       opt.title,
			KeyBindings: opt.keys,
		}
	}
	slices.SortFunc(tools, func(a, b ToolInfo) int {
		return cmp.Compare(a.Title, b.Title)
	})
	return tools
}

func (i MenuOption) FilterValue() string { return i.title }
func (i MenuOption) Title() string       { return i.title }

type itemDelegate struct{}

func (d itemDelegate) Height() int                             { return 1 }
func (d itemDelegate) Spacing() int                            { return 0 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(MenuOption)
	if !ok {
		return
	}

	str := fmt.Sprintf("%s %s", "•", i.title)

	fn := itemStyle.Render
	if index == m.Index() {
		fn = func(s ...string) string {
			return selectedItemStyle.Render("> " + strings.Join(s, " "))
		}
	}

	// The list renders into a strings.Builder, which never fails.
	_, _ = fmt.Fprint(w, fn(str))
}

func pagerOption(common *ui.CommonModel, id string) MenuOption {
	cfg := simplePagers[id]
	return MenuOption{
		id:    id,
		title: cfg.Title,
		keys:  cfg.Keys,
		model: func() tea.Model { return ui.NewSimplePager(common, cfg) },
	}
}

func getMenuOptions(common *ui.CommonModel) []MenuOption {
	return []MenuOption{
		{
			id:    "base64-encoder",
			title: base64encoder.Title,
			keys: []ui.KeyBinding{
				{Key: "c", Description: "copy base64"},
				{Key: "e", Description: "edit text"},
				{Key: "v", Description: "paste text to encode"},
				{Key: "q/ctrl+c", Description: "quit"},
			},
			model: func() tea.Model { return base64encoder.NewBase64Model(common) },
		},
		pagerOption(common, "base64-decoder"),
		{
			id:      "uuiddecode",
			docSlug: "uuid-decode",
			title:   uuiddecode.Title,
			model:   func() tea.Model { return uuiddecode.NewUUIDDecodeModel(common) },
		},
		{
			id:    "numbers",
			title: numbers.Title,
			model: func() tea.Model { return numbers.NewNumberModel(common) },
		},
		{
			id:      "uuidgenerate",
			docSlug: "uuid-generate",
			title:   uuidgenerate.Title,
			model:   func() tea.Model { return uuidgenerate.NewUUIDGenerateModel(common) },
		},
		{
			id:    "iban",
			title: iban.Title,
			model: func() tea.Model { return iban.NewIBANGenerateModel(common) },
		},
		{
			id:    "cron",
			title: cron.Title,
			model: func() tea.Model { return cron.NewCronModel(common) },
		},
		pagerOption(common, "json"),
		pagerOption(common, "yaml"),
		pagerOption(common, "markdown"),
		pagerOption(common, "jsonstruct"),
		pagerOption(common, "yamlstruct"),
		pagerOption(common, "csv2json"),
		pagerOption(common, "toml2json"),
		pagerOption(common, "json2toml"),
		{
			id:    "json2toon",
			title: json2toon.Title,
			keys: []ui.KeyBinding{
				{Key: "c", Description: "copy TOON"},
				{Key: "e", Description: "edit JSON"},
				{Key: "v", Description: "paste JSON to convert"},
				{Key: "i", Description: "toggle indent"},
				{Key: "l", Description: "toggle length marker"},
				{Key: "q/ctrl+c", Description: "quit"},
			},
			model: func() tea.Model { return json2toon.NewJsonToonModel(common) },
		},
		pagerOption(common, "toml"),
		pagerOption(common, "html"),
		pagerOption(common, "xml"),
		pagerOption(common, "css"),
		pagerOption(common, "graphql-query"),
		{
			id:    "csv2md",
			title: csv2md.Title,
			keys: []ui.KeyBinding{
				{Key: "c", Description: "copy markdown"},
				{Key: "e", Description: "edit"},
				{Key: "v", Description: "paste to convert"},
				{Key: "a", Description: "toggle column alignment"},
				{Key: "q/ctrl+c", Description: "quit"},
			},
			model: func() tea.Model { return csv2md.NewCSV2MDModel(common) },
		},
		{
			id:    "tsv2md",
			title: "TSV to Markdown Table Converter",
			keys: []ui.KeyBinding{
				{Key: "c", Description: "copy markdown"},
				{Key: "e", Description: "edit"},
				{Key: "v", Description: "paste to convert"},
				{Key: "a", Description: "toggle column alignment"},
				{Key: "q/ctrl+c", Description: "quit"},
			},
			model: func() tea.Model {
				return csv2md.NewDelimitedModel(common, "TSV to Markdown Table Converter", '\t', "tsv")
			},
		},
		{
			id:    "url-extractor",
			title: urlextractor.Title,
			keys: []ui.KeyBinding{
				{Key: "c", Description: "copy URLs"},
				{Key: "e", Description: "edit text"},
				{Key: "v", Description: "paste text to extract"},
				{Key: "s", Description: "toggle mode (strict/relaxed)"},
				{Key: "q/ctrl+c", Description: "quit"},
			},
			model: func() tea.Model { return urlextractor.NewURLExtractorModel(common) },
		},
		pagerOption(common, "jsonrepair"),
	}
}

func newListModel(common *ui.CommonModel) *listModel {
	menuOptions := getMenuOptions(common)

	// Load usage stats
	stats, err := loadUsageStats()
	if err != nil {
		// Just log the error and continue with zero counts
		fmt.Fprintf(os.Stderr, "Failed to load usage stats: %v\n", err)
	}

	// Apply usage counts to the items
	for i := range menuOptions {
		menuOptions[i].usageCount = stats[menuOptions[i].id]
	}

	sortByUsage(menuOptions)

	// Convert to list.Item interface for bubbles/list
	listItems := make([]list.Item, len(menuOptions))
	for i, item := range menuOptions {
		listItems[i] = item
	}

	delegate := itemDelegate{}
	l := list.New(listItems, delegate, 20, listHeight)
	l.Title = ui.AppTitle
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.Styles.Title = l.Styles.Title.MarginTop(1)

	l.Styles.PaginationStyle = paginationStyle
	l.Styles.HelpStyle = helpStyle

	return &listModel{
		list:   l,
		common: common,
		items:  menuOptions,
	}
}

func (m listModel) Init() tea.Cmd {
	return nil
}

func (m *listModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.common.Width = msg.Width
		m.common.Height = msg.Height
		m.list.SetSize(msg.Width, msg.Height)
		return m, nil

	case tea.KeyPressMsg:
		// The list quits on q and ctrl+c itself, and takes q as text while the filter is typed.
		switch keypress := msg.String(); keypress {
		case "enter":
			m.common.LastSelectedItem = m.list.Index()
			i, ok := m.list.SelectedItem().(MenuOption)
			if ok {
				// Find the selected item in our items slice and increment usage
				for idx := range m.items {
					if m.items[idx].id == i.id {
						m.items[idx].usageCount++
						break
					}
				}

				// Save updated usage stats
				if err := saveUsageStats(m.items); err != nil {
					m.err = fmt.Sprintf("Failed to save usage stats: %v", err)
				}
				newScreen := i.model()
				// The new screen only sees the window size on the next resize, so send it now.
				size := tea.WindowSizeMsg{Width: m.common.Width, Height: m.common.Height}
				return newScreen, tea.Batch(newScreen.Init(), func() tea.Msg { return size })
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m listModel) View() tea.View {
	if m.err != "" {
		return ui.AltScreenView(lipgloss.NewStyle().Padding(2).Render(m.err))
	}
	return ui.AltScreenView(m.list.View())
}

// sortByUsage sorts the most used tools first and keeps the menu order among
// tools used equally often.
func sortByUsage(options []MenuOption) {
	slices.SortStableFunc(options, func(a, b MenuOption) int {
		return cmp.Compare(b.usageCount, a.usageCount)
	})
}

func (m *listModel) RefreshOrder() {
	sortByUsage(m.items)

	// Convert MenuOptions to list.Items
	items := make([]list.Item, len(m.items))
	for i, opt := range m.items {
		items[i] = opt
	}

	// Update the list with the new sorted items
	m.list.SetItems(items)
}

// Update saveUsageStats to use xdg.
func saveUsageStats(items []MenuOption) error {
	// Get the proper config path using xdg
	configPath := filepath.Join(xdg.ConfigHome, "devtui")

	if err := os.MkdirAll(configPath, 0o750); err != nil {
		return err
	}

	statsFile := filepath.Join(configPath, "usage_stats.json")

	// Create a map of title -> count for serialization
	stats := make(map[string]int)
	for _, item := range items {
		stats[item.id] = item.usageCount
	}

	data, err := json.Marshal(stats)
	if err != nil {
		return err
	}

	return os.WriteFile(statsFile, data, 0o600)
}

// Update loadUsageStats to use xdg.
func loadUsageStats() (map[string]int, error) {
	statsFile := filepath.Join(xdg.ConfigHome, "devtui", "usage_stats.json")

	data, err := os.ReadFile(statsFile)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]int), nil
		}
		return nil, err
	}

	var stats map[string]int
	if err := json.Unmarshal(data, &stats); err != nil {
		return nil, err
	}

	return stats, nil
}
