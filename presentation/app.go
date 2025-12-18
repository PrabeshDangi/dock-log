package presentation

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dock-log/application"
	"dock-log/domain"

	tea "github.com/charmbracelet/bubbletea"
)

// App manages the presentation layer and user interaction
type App struct {
	containerService *application.ContainerService
	imageService     *application.ImageService
	volumeService    *application.VolumeService
	ctx              context.Context
	theme            Theme
}

// NewApp creates a new application instance
func NewApp(
	containerService *application.ContainerService,
	imageService *application.ImageService,
	volumeService *application.VolumeService,
) *App {
	app := &App{
		containerService: containerService,
		imageService:     imageService,
		volumeService:    volumeService,
		ctx:              context.Background(),
		theme:            DefaultTheme,
	}

	// Load saved theme preference
	if savedTheme, err := loadTheme(); err == nil {
		app.theme = savedTheme
	}

	return app
}

func (a *App) Run() error {
	for {
		menu := NewMainMenuModel(a.theme)
		p := tea.NewProgram(menu)
		finalModel, err := p.Run()
		if err != nil {
			return err
		}

		menu = finalModel.(MainMenuModel)
		if menu.selected == "" || menu.selected == "Exit" {
			return nil
		}

		switch menu.selected {
		case "Containers":
			if err := a.handleContainers(); err != nil {
				return err
			}
		case "Images":
			if err := a.handleImages(); err != nil {
				return err
			}
		case "Volumes":
			if err := a.handleVolumes(); err != nil {
				return err
			}
		case "Settings":
			if err := a.handleSettings(); err != nil {
				return err
			}
		}
	}
}

func (a *App) handleSettings() error {
	settings := NewSettingsModel(a.theme)
	p := tea.NewProgram(settings)
	finalModel, err := p.Run()
	if err != nil {
		return err
	}

	settingsModel := finalModel.(SettingsModel)
	if !settingsModel.quitting && settingsModel.selected.Name != "" {
		a.theme = settingsModel.selected
		// Save theme preference
		if err := saveTheme(settingsModel.selected); err != nil {
			// Log error but don't show to user - theme change still works
			_ = err
		}
		a.showMessage(fmt.Sprintf("Theme changed to: %s", settingsModel.selected.Name), true, false)
	}

	return nil
}

func (a *App) handleContainers() error {
	containers, err := a.containerService.ListContainers(a.ctx, true)
	if err != nil {
		a.showMessage(fmt.Sprintf("Error listing containers: %v", err), false, true)
		return nil
	}

	groups := make(map[string][]ListItem)
	running := make([]ListItem, 0)
	paused := make([]ListItem, 0)
	stopped := make([]ListItem, 0)
	other := make([]ListItem, 0)

	for _, c := range containers {
		status := c.Status
		normalizedStatus := ""
		groupName := ""

		if strings.Contains(status, "Up") {
			normalizedStatus = "Running"
			groupName = " Running Containers"
		} else if strings.Contains(status, "Exited") {
			normalizedStatus = "Stopped"
			groupName = " Stopped Containers"
		} else if strings.Contains(status, "Paused") {
			normalizedStatus = "Paused"
			groupName = "⏸  Paused Containers"
		} else {
			fields := strings.Fields(status)
			if len(fields) > 0 {
				normalizedStatus = fields[0]
			} else {
				normalizedStatus = status
			}
			groupName = " Other Containers"
		}

		imageName := c.Image
		if len(imageName) > 30 {
			imageName = imageName[:30] + "..."
		}

		item := ListItem{
			ID:      c.ID,
			Name:    c.Name,
			Status:  normalizedStatus,
			Extra:   imageName,
			Details: fmt.Sprintf("ID: %s\nImage: %s\nStatus: %s", c.ID, c.Image, c.Status),
		}

		switch groupName {
		case " Running Containers":
			running = append(running, item)
		case "  Paused Containers":
			paused = append(paused, item)
		case "Stopped Containers":
			stopped = append(stopped, item)
		default:
			other = append(other, item)
		}
	}

	// Add groups in order (only if they have items)
	if len(running) > 0 {
		groups[" Running Containers"] = running
	}
	if len(paused) > 0 {
		groups["  Paused Containers"] = paused
	}
	if len(stopped) > 0 {
		groups[" Stopped Containers"] = stopped
	}
	if len(other) > 0 {
		groups[" Other Containers"] = other
	}

	allItems := make([]ListItem, 0)
	for _, groupItems := range groups {
		allItems = append(allItems, groupItems...)
	}

	listModel := NewGroupedListModel("Containers", groups, a.theme)
	p := tea.NewProgram(listModel)
	finalModel, err := p.Run()
	if err != nil {
		return err
	}

	groupedModel := finalModel.(GroupedListModel)
	if groupedModel.quitting || groupedModel.selected < 0 || groupedModel.selected >= len(allItems) {
		return nil
	}

	selectedItem := allItems[groupedModel.selected]
	var selectedContainer domain.Container
	for _, c := range containers {
		if c.ID == selectedItem.ID {
			selectedContainer = c
			break
		}
	}

	return a.handleContainerActions(selectedContainer)
}

func (a *App) handleContainerActions(container domain.Container) error {
	for {
		actionMenu := NewActionMenuModel(container.Name, a.theme)
		p := tea.NewProgram(actionMenu)
		finalModel, err := p.Run()
		if err != nil {
			return err
		}

		actionMenu = finalModel.(ActionMenuModel)
		if actionMenu.quitting {
			return nil
		}

		selectedAction := actionMenu.choices[actionMenu.cursor]
		if selectedAction == "Back" {
			return nil
		}

		switch selectedAction {
		case "View Logs":
			if err := a.viewContainerLogs(container.ID); err != nil {
				a.showMessage(fmt.Sprintf("Error viewing logs: %v", err), false, true)
			}
		case "Stop":
			if err := a.containerService.StopContainer(a.ctx, container.ID); err != nil {
				a.showMessage(fmt.Sprintf("Error stopping container: %v", err), false, true)
			} else {
				a.showMessage(fmt.Sprintf("Container '%s' stopped successfully", container.Name), true, false)
				time.Sleep(1 * time.Second)
				return nil
			}
		case "Pause":
			if err := a.containerService.PauseContainer(a.ctx, container.ID); err != nil {
				a.showMessage(fmt.Sprintf("Error pausing container: %v", err), false, true)
			} else {
				a.showMessage(fmt.Sprintf("Container '%s' paused successfully", container.Name), true, false)
				time.Sleep(1 * time.Second)
				return nil
			}
		case "Unpause":
			if err := a.containerService.UnpauseContainer(a.ctx, container.ID); err != nil {
				a.showMessage(fmt.Sprintf("Error unpausing container: %v", err), false, true)
			} else {
				a.showMessage(fmt.Sprintf("Container '%s' unpaused successfully", container.Name), true, false)
				time.Sleep(1 * time.Second)
				return nil
			}
		case "Restart":
			if err := a.containerService.RestartContainer(a.ctx, container.ID); err != nil {
				a.showMessage(fmt.Sprintf("Error restarting container: %v", err), false, true)
			} else {
				a.showMessage(fmt.Sprintf("Container '%s' restarted successfully", container.Name), true, false)
				time.Sleep(1 * time.Second)
				return nil
			}
		case "Delete":
			confirmed := a.confirmAction(
				fmt.Sprintf("Are you sure you want to delete container '%s'?\nThis action cannot be undone.", container.Name),
			)
			if confirmed {
				if err := a.containerService.RemoveContainer(a.ctx, container.ID, false); err != nil {
					a.showMessage(fmt.Sprintf("Error deleting container: %v", err), false, true)
				} else {
					a.showMessage(fmt.Sprintf("Container '%s' deleted successfully", container.Name), true, false)
					time.Sleep(1 * time.Second)
					return nil
				}
			}
		}
	}
}

func (a *App) handleImages() error {
	images, err := a.imageService.ListImages(a.ctx)
	if err != nil {
		a.showMessage(fmt.Sprintf("Error listing images: %v", err), false, true)
		return nil
	}

	containers, err := a.containerService.ListContainers(a.ctx, true)
	if err != nil {
		//If no containers, show all images as unused
		containers = []domain.Container{}
	}

	usedImages := make(map[string]bool)
	for _, c := range containers {
		// Add the image name/tag used by container
		usedImages[c.Image] = true
		// Also check by image ID (first 12 chars)
		if len(c.Image) >= 12 {
			usedImages[c.Image[:12]] = true
		}
	}

	// Group images by used/unused
	used := make([]ListItem, 0)
	unused := make([]ListItem, 0)

	for _, img := range images {
		var tags string
		if len(img.RepoTags) > 0 && img.RepoTags[0] != "<none>:<none>" {
			tags = img.RepoTags[0]
			if len(tags) > 40 {
				tags = tags[:40] + "..."
			}
		} else {
			tags = "<none>"
		}

		size := fmt.Sprintf("%.2f MB", float64(img.Size)/(1024*1024))

		item := ListItem{
			ID:      img.ID,
			Name:    tags,
			Status:  "Image",
			Extra:   size,
			Details: fmt.Sprintf("ID: %s\nSize: %s\nTags: %v", img.ID, size, img.RepoTags),
		}

		// Check if image is used
		isUsed := false
		// Check by image ID
		if usedImages[img.ID] {
			isUsed = true
		}
		// Check by repo tags
		if !isUsed {
			for _, tag := range img.RepoTags {
				if usedImages[tag] {
					isUsed = true
					break
				}
			}
		}

		if isUsed {
			used = append(used, item)
		} else {
			unused = append(unused, item)
		}
	}

	// Create groups
	groups := make(map[string][]ListItem)
	if len(used) > 0 {
		groups[" Used Images"] = used
	}
	if len(unused) > 0 {
		groups[" Unused Images"] = unused
	}

	// Create flat list for reference
	allItems := make([]ListItem, 0)
	for _, groupItems := range groups {
		allItems = append(allItems, groupItems...)
	}

	listModel := NewGroupedListModel("Images", groups, a.theme)
	p := tea.NewProgram(listModel)
	finalModel, err := p.Run()
	if err != nil {
		return err
	}

	groupedModel := finalModel.(GroupedListModel)
	if groupedModel.quitting || groupedModel.selected < 0 || groupedModel.selected >= len(allItems) {
		return nil
	}

	selectedItem := allItems[groupedModel.selected]
	var selectedImage domain.Image
	for _, img := range images {
		if img.ID == selectedItem.ID {
			selectedImage = img
			break
		}
	}

	return a.handleImageActions(selectedImage)
}

func (a *App) handleImageActions(image domain.Image) error {
	for {
		actionMenu := NewImageActionMenuModel(image, a.theme)
		p := tea.NewProgram(actionMenu)
		finalModel, err := p.Run()
		if err != nil {
			return err
		}

		actionMenu = finalModel.(ImageActionMenuModel)
		if actionMenu.quitting {
			return nil
		}

		selectedAction := actionMenu.choices[actionMenu.cursor]
		if selectedAction == "Back" {
			return nil
		}

		switch selectedAction {
		case "View Details":
			a.showImageDetails(image)
		case "Delete":
			confirmed := a.confirmAction(
				fmt.Sprintf("Are you sure you want to delete image '%s'?\nThis action cannot be undone.", getImageDisplayName(image)),
			)
			if confirmed {
				// TODO: Implement image deletion when repository method is added
				a.showMessage("Image deletion not yet implemented", false, true)
				time.Sleep(1 * time.Second)
			}
		}
	}
}

func getImageDisplayName(image domain.Image) string {
	if len(image.RepoTags) > 0 && image.RepoTags[0] != "<none>:<none>" {
		return image.RepoTags[0]
	}
	return image.ID
}

func (a *App) showImageDetails(image domain.Image) {
	size := fmt.Sprintf("%.2f MB", float64(image.Size)/(1024*1024))
	tags := strings.Join(image.RepoTags, ", ")
	if tags == "" {
		tags = "<none>"
	}

	details := fmt.Sprintf("Image Details\n\nID: %s\nTags: %s\nSize: %s", image.ID, tags, size)
	a.showMessage(details, true, false)
	time.Sleep(2 * time.Second)
}

func (a *App) handleVolumes() error {
	volumes, err := a.volumeService.ListVolumes(a.ctx)
	if err != nil {
		a.showMessage(fmt.Sprintf("Error listing volumes: %v", err), false, true)
		return nil
	}

	usedVolumes, err := a.containerService.GetUsedVolumes(a.ctx)
	if err != nil {
		// If we can't get used volumes, show all as unused
		usedVolumes = make(map[string]bool)
	}

	used := make([]ListItem, 0)
	unused := make([]ListItem, 0)

	for _, vol := range volumes {
		item := ListItem{
			ID:      vol.Name,
			Name:    vol.Name,
			Status:  "Volume",
			Extra:   vol.Driver,
			Details: fmt.Sprintf("Name: %s\nDriver: %s\nMountpoint: %s", vol.Name, vol.Driver, vol.Mountpoint),
		}

		if usedVolumes[vol.Name] {
			used = append(used, item)
		} else {
			unused = append(unused, item)
		}
	}

	groups := make(map[string][]ListItem)
	if len(used) > 0 {
		groups[" Used Volumes"] = used
	}
	if len(unused) > 0 {
		groups[" Unused Volumes"] = unused
	}

	allItems := make([]ListItem, 0)
	for _, groupItems := range groups {
		allItems = append(allItems, groupItems...)
	}

	listModel := NewGroupedListModel("Volumes", groups, a.theme)
	p := tea.NewProgram(listModel)
	finalModel, err := p.Run()
	if err != nil {
		return err
	}

	groupedModel := finalModel.(GroupedListModel)
	if groupedModel.quitting || groupedModel.selected < 0 || groupedModel.selected >= len(allItems) {
		return nil
	}

	selectedItem := allItems[groupedModel.selected]
	var selectedVolume domain.Volume
	for _, vol := range volumes {
		if vol.Name == selectedItem.ID {
			selectedVolume = vol
			break
		}
	}

	return a.handleVolumeActions(selectedVolume)
}

func (a *App) handleVolumeActions(volume domain.Volume) error {
	for {
		actionMenu := NewVolumeActionMenuModel(volume, a.theme)
		p := tea.NewProgram(actionMenu)
		finalModel, err := p.Run()
		if err != nil {
			return err
		}

		actionMenu = finalModel.(VolumeActionMenuModel)
		if actionMenu.quitting {
			return nil
		}

		selectedAction := actionMenu.choices[actionMenu.cursor]
		if selectedAction == "Back" {
			return nil
		}

		switch selectedAction {
		case "View Details":
			a.showVolumeDetails(volume)
		case "Delete":
			confirmed := a.confirmAction(
				fmt.Sprintf("Are you sure you want to delete volume '%s'?\nThis action cannot be undone.", volume.Name),
			)
			if confirmed {
				// TODO: Implement volume deletion when repository method is added
				a.showMessage("Volume deletion not yet implemented", false, true)
				time.Sleep(1 * time.Second)
			}
		}
	}
}

func (a *App) showVolumeDetails(volume domain.Volume) {
	details := fmt.Sprintf("Volume Details\n\nName: %s\nDriver: %s\nMountpoint: %s\nCreated: %s", volume.Name, volume.Driver, volume.Mountpoint, volume.CreatedAt)
	a.showMessage(details, true, false)
	time.Sleep(2 * time.Second)
}

func (a *App) viewContainerLogs(containerID string) error {
	logs, err := a.containerService.GetContainerLogs(a.ctx, containerID, "100")
	if err != nil {
		return err
	}

	fmt.Print("\033[2J\033[H")
	fmt.Println(" Container Logs (last 100 lines)")
	fmt.Println(strings.Repeat("─", 80))
	fmt.Println()

	os.Stdout.Write(logs)

	fmt.Println()
	fmt.Println(strings.Repeat("─", 80))
	fmt.Println("Press Enter to continue...")
	fmt.Scanln()

	return nil
}

func (a *App) confirmAction(message string) bool {
	confirm := NewConfirmationModel(message, a.theme)
	p := tea.NewProgram(confirm)
	if _, err := p.Run(); err != nil {
		return false
	}
	return confirm.yes
}

func (a *App) showMessage(message string, success, isError bool) {
	msg := NewMessageModel(message, success, isError, a.theme)
	p := tea.NewProgram(msg)
	p.Run()
	time.Sleep(1 * time.Second)
}

// getConfigPath returns the path to the config file
func getConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		// Fallback to current directory if UserConfigDir is not available
		return "dock-log-config.json", nil
	}

	// Create dock-log directory if it doesn't exist
	dockLogDir := filepath.Join(configDir, "dock-log")
	if err := os.MkdirAll(dockLogDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	return filepath.Join(dockLogDir, "config.json"), nil
}

// ThemeConfig represents the configuration structure
type ThemeConfig struct {
	ThemeName string `json:"theme_name"`
}

// saveTheme saves the theme preference to the config file
func saveTheme(theme Theme) error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	config := ThemeConfig{
		ThemeName: theme.Name,
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// loadTheme loads the theme preference from the config file
func loadTheme() (Theme, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return DefaultTheme, err
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Config file doesn't exist yet, return default theme
			return DefaultTheme, nil
		}
		return DefaultTheme, fmt.Errorf("failed to read config file: %w", err)
	}

	var config ThemeConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return DefaultTheme, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Find the theme by name
	for _, theme := range AllThemes {
		if theme.Name == config.ThemeName {
			return theme, nil
		}
	}

	// Theme not found, return default
	return DefaultTheme, nil
}
