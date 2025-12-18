package presentation

import (
	"fmt"
	"strings"

	"dock-log/domain"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Theme defines color scheme for the application
type Theme struct {
	Name          string
	TitleColor    string
	SelectedColor string
	ItemColor     string
	HelpColor     string
	ErrorColor    string
	SuccessColor  string
	HeaderColor   string
	WarningColor  string
	SectionColor  string
}

// Predefined themes
var (
	DefaultTheme = Theme{
		Name:          "Default",
		TitleColor:    "205",
		SelectedColor: "212",
		ItemColor:     "",
		HelpColor:     "240",
		ErrorColor:    "196",
		SuccessColor:  "46",
		HeaderColor:   "39",
		WarningColor:  "226",
		SectionColor:  "39",
	}

	DarkTheme = Theme{
		Name:          "Dark",
		TitleColor:    "15",
		SelectedColor: "11",
		ItemColor:     "7",
		HelpColor:     "8",
		ErrorColor:    "9",
		SuccessColor:  "10",
		HeaderColor:   "12",
		WarningColor:  "3",
		SectionColor:  "6",
	}

	LightTheme = Theme{
		Name:          "Light",
		TitleColor:    "0",
		SelectedColor: "4",
		ItemColor:     "8",
		HelpColor:     "7",
		ErrorColor:    "1",
		SuccessColor:  "2",
		HeaderColor:   "6",
		WarningColor:  "3",
		SectionColor:  "5",
	}

	ColorfulTheme = Theme{
		Name:          "Colorful",
		TitleColor:    "201",
		SelectedColor: "213",
		ItemColor:     "",
		HelpColor:     "243",
		ErrorColor:    "197",
		SuccessColor:  "48",
		HeaderColor:   "45",
		WarningColor:  "227",
		SectionColor:  "39",
	}

	OceanTheme = Theme{
		Name:          "Ocean",
		TitleColor:    "32",
		SelectedColor: "45",
		ItemColor:     "37",
		HelpColor:     "240",
		ErrorColor:    "196",
		SuccessColor:  "46",
		HeaderColor:   "39",
		WarningColor:  "226",
		SectionColor:  "33",
	}

	FireTheme = Theme{
		Name:          "Fire",
		TitleColor:    "202",
		SelectedColor: "208",
		ItemColor:     "214",
		HelpColor:     "240",
		ErrorColor:    "196",
		SuccessColor:  "46",
		HeaderColor:   "166",
		WarningColor:  "226",
		SectionColor:  "202",
	}

	AllThemes = []Theme{DefaultTheme, DarkTheme, LightTheme, ColorfulTheme, OceanTheme, FireTheme}
)

// GetStyles returns style functions for a given theme
func GetStyles(theme Theme) (titleStyle, itemStyle, selectedStyle, helpStyle, errorStyle, successStyle, headerStyle, sectionHeaderStyle, warningStyle lipgloss.Style) {
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color(theme.TitleColor)).
		Padding(1, 2)

	itemStyle = lipgloss.NewStyle().PaddingLeft(2)
	if theme.ItemColor != "" {
		itemStyle = itemStyle.Foreground(lipgloss.Color(theme.ItemColor))
	}

	selectedStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(theme.SelectedColor)).
		Bold(true).
		PaddingLeft(2)

	helpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(theme.HelpColor)).
		PaddingTop(1)

	errorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(theme.ErrorColor)).
		Bold(true)

	successStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(theme.SuccessColor)).
		Bold(true)

	headerStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color(theme.HeaderColor)).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(theme.HeaderColor)).
		Padding(0, 1)

	sectionHeaderStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color(theme.SectionColor)).
		PaddingTop(1).
		PaddingBottom(0)

	warningStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(theme.WarningColor)).
		Bold(true)

	return
}

// ListItem represents an item in a list view
type ListItem struct {
	ID      string
	Name    string
	Status  string
	Extra   string
	Details string
}

// MainMenuModel handles the main menu selection
type MainMenuModel struct {
	choices  []string
	cursor   int
	selected string
	theme    Theme
}

func NewMainMenuModel(theme Theme) MainMenuModel {
	return MainMenuModel{
		choices: []string{"Containers", "Images", "Volumes", "Settings", "Exit"},
		theme:   theme,
	}
}

func (m MainMenuModel) Init() tea.Cmd {
	return nil
}

func (m MainMenuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", " ":
			m.selected = m.choices[m.cursor]
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m MainMenuModel) View() string {
	titleStyle, itemStyle, selectedStyle, helpStyle, _, _, _, _, _ := GetStyles(m.theme)

	s := strings.Builder{}
	s.WriteString(titleStyle.Render("Dock-Log - Docker CLI Manager"))
	s.WriteString("\n\n")

	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
			s.WriteString(selectedStyle.Render(fmt.Sprintf("%s %s", cursor, choice)))
		} else {
			s.WriteString(itemStyle.Render(fmt.Sprintf("%s %s", cursor, choice)))
		}
		s.WriteString("\n")
	}

	s.WriteString("\n")
	s.WriteString(helpStyle.Render("↑/↓: Navigate | Enter: Select | q: Quit"))

	return s.String()
}

// SettingsModel handles theme selection
type SettingsModel struct {
	themes   []Theme
	cursor   int
	selected Theme
	quitting bool
	theme    Theme
}

func NewSettingsModel(currentTheme Theme) SettingsModel {
	return SettingsModel{
		themes: AllThemes,
		theme:  currentTheme,
	}
}

func (m SettingsModel) Init() tea.Cmd {
	return nil
}

func (m SettingsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.themes)-1 {
				m.cursor++
			}
		case "enter", " ":
			m.selected = m.themes[m.cursor]
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m SettingsModel) View() string {
	titleStyle, itemStyle, selectedStyle, helpStyle, _, _, _, _, _ := GetStyles(m.theme)

	s := strings.Builder{}
	s.WriteString(titleStyle.Render("⚙️  Settings - Color Theme"))
	s.WriteString("\n\n")

	s.WriteString(itemStyle.Render("Select a color theme:"))
	s.WriteString("\n\n")

	for i, theme := range m.themes {
		cursor := " "
		style := itemStyle
		isCurrent := theme.Name == m.theme.Name

		if m.cursor == i {
			cursor = ">"
			style = selectedStyle
		}

		themeName := theme.Name
		if isCurrent {
			themeName += " (Current)"
		}

		s.WriteString(style.Render(fmt.Sprintf("%s %s", cursor, themeName)))
		s.WriteString("\n")
	}

	s.WriteString("\n")
	s.WriteString(helpStyle.Render("↑/↓: Navigate | Enter: Select | q/ESC: Back"))

	return s.String()
}

// ListModel handles listing of containers/images/volumes
type ListModel struct {
	items    []ListItem
	cursor   int
	title    string
	selected int
	quitting bool
	theme    Theme
}

func NewListModel(title string, items []ListItem, theme Theme) ListModel {
	return ListModel{
		items:  items,
		title:  title,
		cursor: 0,
		theme:  theme,
	}
}

func (m ListModel) Init() tea.Cmd {
	return nil
}

func (m ListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "enter", " ":
			if len(m.items) > 0 {
				m.selected = m.cursor
				return m, tea.Quit
			}
		case "esc":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m ListModel) View() string {
	if m.quitting {
		return ""
	}

	titleStyle, itemStyle, selectedStyle, helpStyle, _, _, _, _, _ := GetStyles(m.theme)

	s := strings.Builder{}
	s.WriteString(titleStyle.Render(fmt.Sprintf("📋 %s", m.title)))
	s.WriteString("\n\n")

	if len(m.items) == 0 {
		s.WriteString(itemStyle.Render("No items found."))
		s.WriteString("\n\n")
		s.WriteString(helpStyle.Render("Press 'q' or ESC to go back"))
		return s.String()
	}

	for i, item := range m.items {
		cursor := " "
		style := itemStyle
		if m.cursor == i {
			cursor = ">"
			style = selectedStyle
		}

		line := fmt.Sprintf("%s [%s] %s", cursor, item.Status, item.Name)
		if item.Extra != "" {
			line += fmt.Sprintf(" - %s", item.Extra)
		}

		s.WriteString(style.Render(line))
		s.WriteString("\n")
	}

	s.WriteString("\n")
	s.WriteString(helpStyle.Render("↑/↓: Navigate | Enter: Select | q/ESC: Back"))

	return s.String()
}

// ActionMenuModel handles container action selection
type ActionMenuModel struct {
	choices   []string
	cursor    int
	container string
	quitting  bool
	theme     Theme
}

func NewActionMenuModel(containerName string, theme Theme) ActionMenuModel {
	return ActionMenuModel{
		choices: []string{
			"View Logs",
			"Stop",
			"Pause",
			"Unpause",
			"Restart",
			"Delete",
			"Back",
		},
		container: containerName,
		theme:     theme,
	}
}

func (m ActionMenuModel) Init() tea.Cmd {
	return nil
}

func (m ActionMenuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", " ":
			return m, tea.Quit
		case "esc":
			m.quitting = true
			m.cursor = len(m.choices) - 1 // Select "Back"
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m ActionMenuModel) View() string {
	if m.quitting && m.cursor == len(m.choices)-1 {
		return ""
	}

	titleStyle, itemStyle, selectedStyle, helpStyle, errorStyle, _, _, _, _ := GetStyles(m.theme)

	s := strings.Builder{}
	s.WriteString(titleStyle.Render(fmt.Sprintf("⚙️  Container: %s", m.container)))
	s.WriteString("\n\n")

	for i, choice := range m.choices {
		cursor := " "
		style := itemStyle
		if m.cursor == i {
			cursor = ">"
			style = selectedStyle
		}

		// Highlight dangerous operations
		if choice == "Delete" {
			style = errorStyle.Copy().Bold(true)
		}

		s.WriteString(style.Render(fmt.Sprintf("%s %s", cursor, choice)))
		s.WriteString("\n")
	}

	s.WriteString("\n")
	s.WriteString(helpStyle.Render("↑/↓: Navigate | Enter: Select | q/ESC: Back"))

	return s.String()
}

// ConfirmationModel handles confirmation dialogs
type ConfirmationModel struct {
	message string
	yes     bool
	theme   Theme
}

func NewConfirmationModel(message string, theme Theme) ConfirmationModel {
	return ConfirmationModel{
		message: message,
		yes:     false,
		theme:   theme,
	}
}

func (m ConfirmationModel) Init() tea.Cmd {
	return nil
}

func (m ConfirmationModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "n", "N":
			m.yes = false
			return m, tea.Quit
		case "y", "Y", "enter":
			m.yes = true
			return m, tea.Quit
		case "left", "h":
			m.yes = true
		case "right", "l":
			m.yes = false
		}
	}
	return m, nil
}

func (m ConfirmationModel) View() string {
	_, itemStyle, selectedStyle, helpStyle, _, _, _, _, warningStyle := GetStyles(m.theme)

	s := strings.Builder{}
	s.WriteString("\n")
	s.WriteString(warningStyle.Render("⚠️  WARNING"))
	s.WriteString("\n\n")
	s.WriteString(itemStyle.Render(m.message))
	s.WriteString("\n\n")

	yesText := "Yes"
	noText := "No"
	if m.yes {
		yesText = selectedStyle.Render("> Yes")
		noText = itemStyle.Render("No")
	} else {
		yesText = itemStyle.Render("Yes")
		noText = selectedStyle.Render("> No")
	}

	s.WriteString(fmt.Sprintf("%s    %s", yesText, noText))
	s.WriteString("\n\n")
	s.WriteString(helpStyle.Render("y/←: Yes | n/→/q: No"))

	return s.String()
}

// MessageModel displays a simple message
type MessageModel struct {
	message string
	success bool
	error   bool
	theme   Theme
}

func NewMessageModel(message string, success, isError bool, theme Theme) MessageModel {
	return MessageModel{
		message: message,
		success: success,
		error:   isError,
		theme:   theme,
	}
}

func (m MessageModel) Init() tea.Cmd {
	return tea.Quit
}

func (m MessageModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, tea.Quit
}

func (m MessageModel) View() string {
	_, itemStyle, _, _, errorStyle, successStyle, _, _, _ := GetStyles(m.theme)

	style := itemStyle
	if m.success {
		style = successStyle
	} else if m.error {
		style = errorStyle
	}
	return style.Render(m.message) + "\n"
}

// GroupedListItem represents an item in a grouped list (can be a section header or actual item)
type GroupedListItem struct {
	IsHeader   bool
	HeaderText string
	Item       ListItem
	ItemIndex  int // Index in the original items array
}

// GroupedListModel handles listing with grouped sections
type GroupedListModel struct {
	groups        map[string][]ListItem // Group name -> items
	flatItems     []GroupedListItem     // Flat list including headers
	cursor        int
	title         string
	selected      int
	quitting      bool
	originalItems []ListItem // Keep reference to original items for selection
	theme         Theme
}

func NewGroupedListModel(title string, groups map[string][]ListItem, theme Theme) GroupedListModel {
	flatItems := make([]GroupedListItem, 0)
	originalItems := make([]ListItem, 0)

	// Build flat list with headers and items
	for groupName, items := range groups {
		if len(items) > 0 {
			// Add header
			flatItems = append(flatItems, GroupedListItem{
				IsHeader:   true,
				HeaderText: groupName,
			})

			// Add items
			for _, item := range items {
				originalItems = append(originalItems, item)
				flatItems = append(flatItems, GroupedListItem{
					IsHeader:  false,
					Item:      item,
					ItemIndex: len(originalItems) - 1,
				})
			}
		}
	}

	// Find first non-header item for initial cursor position
	initialCursor := 0
	for i, item := range flatItems {
		if !item.IsHeader {
			initialCursor = i
			break
		}
	}

	return GroupedListModel{
		groups:        groups,
		flatItems:     flatItems,
		title:         title,
		cursor:        initialCursor,
		originalItems: originalItems,
		theme:         theme,
	}
}

func (m GroupedListModel) Init() tea.Cmd {
	return nil
}

func (m GroupedListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				// Skip headers when moving up
				for m.cursor > 0 && m.flatItems[m.cursor].IsHeader {
					m.cursor--
				}
			}
		case "down", "j":
			if m.cursor < len(m.flatItems)-1 {
				m.cursor++
				// Skip headers when moving down
				for m.cursor < len(m.flatItems)-1 && m.flatItems[m.cursor].IsHeader {
					m.cursor++
				}
			}
		case "enter", " ":
			if len(m.flatItems) > 0 && !m.flatItems[m.cursor].IsHeader {
				m.selected = m.flatItems[m.cursor].ItemIndex
				return m, tea.Quit
			}
		case "esc":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m GroupedListModel) View() string {
	if m.quitting {
		return ""
	}

	titleStyle, itemStyle, selectedStyle, helpStyle, _, _, _, sectionHeaderStyle, _ := GetStyles(m.theme)

	s := strings.Builder{}
	s.WriteString(titleStyle.Render(fmt.Sprintf("📋 %s", m.title)))
	s.WriteString("\n\n")

	if len(m.flatItems) == 0 {
		s.WriteString(itemStyle.Render("No items found."))
		s.WriteString("\n\n")
		s.WriteString(helpStyle.Render("Press 'q' or ESC to go back"))
		return s.String()
	}

	for i, flatItem := range m.flatItems {
		if flatItem.IsHeader {
			// Render section header
			s.WriteString(sectionHeaderStyle.Render(fmt.Sprintf("━━━ %s ━━━", flatItem.HeaderText)))
			s.WriteString("\n")
		} else {
			// Render item
			cursor := " "
			style := itemStyle
			if m.cursor == i {
				cursor = ">"
				style = selectedStyle
			}

			line := fmt.Sprintf("%s [%s] %s", cursor, flatItem.Item.Status, flatItem.Item.Name)
			if flatItem.Item.Extra != "" {
				line += fmt.Sprintf(" - %s", flatItem.Item.Extra)
			}

			s.WriteString(style.Render(line))
			s.WriteString("\n")
		}
	}

	s.WriteString("\n")
	s.WriteString(helpStyle.Render("↑/↓: Navigate | Enter: Select | q/ESC: Back"))

	return s.String()
}

// ImageActionMenuModel handles image action selection
type ImageActionMenuModel struct {
	choices  []string
	cursor   int
	image    domain.Image
	quitting bool
	theme    Theme
}

func NewImageActionMenuModel(image domain.Image, theme Theme) ImageActionMenuModel {
	return ImageActionMenuModel{
		choices: []string{
			"View Details",
			"Delete",
			"Back",
		},
		image: image,
		theme: theme,
	}
}

func (m ImageActionMenuModel) Init() tea.Cmd {
	return nil
}

func (m ImageActionMenuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", " ":
			return m, tea.Quit
		case "esc":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m ImageActionMenuModel) View() string {
	if m.quitting && m.cursor == len(m.choices)-1 {
		return ""
	}

	titleStyle, itemStyle, selectedStyle, helpStyle, errorStyle, _, _, _, _ := GetStyles(m.theme)

	s := strings.Builder{}
	imageName := getImageDisplayNameHelper(m.image)
	s.WriteString(titleStyle.Render(fmt.Sprintf("🖼️  Image: %s", imageName)))
	s.WriteString("\n\n")

	for i, choice := range m.choices {
		cursor := " "
		style := itemStyle
		if m.cursor == i {
			cursor = ">"
			style = selectedStyle
		}

		// Highlight dangerous operations
		if choice == "Delete" {
			style = errorStyle.Copy().Bold(true)
		}

		s.WriteString(style.Render(fmt.Sprintf("%s %s", cursor, choice)))
		s.WriteString("\n")
	}

	s.WriteString("\n")
	s.WriteString(helpStyle.Render("↑/↓: Navigate | Enter: Select | q/ESC: Back"))

	return s.String()
}

func getImageDisplayNameHelper(image domain.Image) string {
	if len(image.RepoTags) > 0 && image.RepoTags[0] != "<none>:<none>" {
		return image.RepoTags[0]
	}
	return image.ID
}

// VolumeActionMenuModel handles volume action selection
type VolumeActionMenuModel struct {
	choices  []string
	cursor   int
	volume   domain.Volume
	quitting bool
	theme    Theme
}

func NewVolumeActionMenuModel(volume domain.Volume, theme Theme) VolumeActionMenuModel {
	return VolumeActionMenuModel{
		choices: []string{
			"View Details",
			"Delete",
			"Back",
		},
		volume: volume,
		theme:  theme,
	}
}

func (m VolumeActionMenuModel) Init() tea.Cmd {
	return nil
}

func (m VolumeActionMenuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", " ":
			return m, tea.Quit
		case "esc":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m VolumeActionMenuModel) View() string {
	if m.quitting && m.cursor == len(m.choices)-1 {
		return ""
	}

	titleStyle, itemStyle, selectedStyle, helpStyle, errorStyle, _, _, _, _ := GetStyles(m.theme)

	s := strings.Builder{}
	s.WriteString(titleStyle.Render(fmt.Sprintf("💾 Volume: %s", m.volume.Name)))
	s.WriteString("\n\n")

	for i, choice := range m.choices {
		cursor := " "
		style := itemStyle
		if m.cursor == i {
			cursor = ">"
			style = selectedStyle
		}

		// Highlight dangerous operations
		if choice == "Delete" {
			style = errorStyle.Copy().Bold(true)
		}

		s.WriteString(style.Render(fmt.Sprintf("%s %s", cursor, choice)))
		s.WriteString("\n")
	}

	s.WriteString("\n")
	s.WriteString(helpStyle.Render("↑/↓: Navigate | Enter: Select | q/ESC: Back"))

	return s.String()
}
