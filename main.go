package main

import (
	"embed"
	"os"
	goroutine "runtime"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Create an instance of the app structure
	app := NewApp()

	// Initialize the application Menu
	AppMenu := menu.NewMenu()
	if goroutine.GOOS == "darwin" {
		AppMenu.Append(menu.AppMenu())
	}
	// Initialize File Menu
	FileMenu := AppMenu.AddSubmenu("File")
	// Initialize Settings Menu
	SettingMenu := AppMenu.AddSubmenu("Settings")
	// Initiate Help Menu
	HelpMenu := AppMenu.AddSubmenu("Help")

	// FileMenu
	FileMenu.AddText("Open", keys.CmdOrCtrl("o"), func(_ *menu.CallbackData) {
		println(`Open Something`)
		filePath, err := runtime.OpenFileDialog(app.ctx, runtime.OpenDialogOptions{Filters: []runtime.FileFilter{
			{Pattern: "*.txt"},
			{Pattern: "*.md"},
		}})
		if err != nil {
			println("Error opening file dialog:", err.Error())
		} else if filePath != "" {
			println("File selected:", filePath)

			// Read the File
			content, err := os.ReadFile(filePath)
			if err != nil {
				println("Error reading file:", err.Error())
			} else {
				println("File content:")
				// Read line by line

				// maintain line breaks
				contentWithLineBreaks := strings.ReplaceAll(string(content), "\n", "<br />")
				runtime.EventsEmit(app.ctx, "fileContent", contentWithLineBreaks)
			}
		} else {
			println("No file selected")
		}
	})

	FileMenu.AddSeparator()

	FileMenu.AddCheckbox("Top", false, keys.CmdOrCtrl("t"), func(menu *menu.CallbackData) {
		// Toggle always on top
		println("Toggle Always on Top")
		if menu.MenuItem.Checked {
			runtime.WindowSetAlwaysOnTop(app.ctx, true)
		} else {
			runtime.WindowSetAlwaysOnTop(app.ctx, false)
		}

	})

	FileMenu.AddSeparator()
	FileMenu.AddText("Quit", keys.CmdOrCtrl("q"), func(_ *menu.CallbackData) {
		// Quit the application
		runtime.Quit(app.ctx)

	})

	// Settings Menu
	appearance := SettingMenu.AddSubmenu("Appearance")
	appearance.AddRadio("System", true, keys.CmdOrCtrl("s"), func(menu *menu.CallbackData) {
		// Handle appearance radio selection here
		println("System appearance selected")
		runtime.WindowSetSystemDefaultTheme(app.ctx)
	})
	appearance.AddRadio("Light", false, keys.CmdOrCtrl("l"), func(menu *menu.CallbackData) {
		// Handle appearance radio selection here
		println("Light appearance selected")
		runtime.WindowSetLightTheme(app.ctx)

	})
	appearance.AddRadio("Dark", false, keys.CmdOrCtrl("d"), func(menu *menu.CallbackData) {
		// Handle appearance radio selection here
		println("Dark appearance selected")
		runtime.WindowSetDarkTheme(app.ctx)
	})

	// Help Menu
	HelpMenu.AddText("About", keys.CmdOrCtrl("h"), func(_ *menu.CallbackData) {
		runtime.BrowserOpenURL(app.ctx, "https://wails.io/docs/introduction")
	})
	HelpMenu.AddText("Reload", keys.CmdOrCtrl("r"), func(_ *menu.CallbackData) {
		runtime.WindowReload(app.ctx)
	})

	if goroutine.GOOS == "darwin" {
		AppMenu.Append(menu.EditMenu()) // On macOS platform, EditMenu should be appended to enable Cmd+C, Cmd+V, Cmd+Z... shortcuts
	}

	// Create application with options
	err := wails.Run(&options.App{
		Title:  "Task Manager",
		Width:  1024,
		Height: 768,
		Menu:   AppMenu,

		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
