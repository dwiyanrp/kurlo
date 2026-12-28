package main

import (
	"embed"
	"fmt"
	"os"
	"runtime"

	"github.com/stormhop/kurlo/apps/desktop/internal/api"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	var previousInstance int
	os.Args, previousInstance = api.TakeRelaunchWait(os.Args)
	if len(os.Args) >= 2 {
		switch os.Args[1] {
		case "--version", "-version", "version":
			fmt.Println(api.VersionLine())
			os.Exit(0)
		case "--diagnostics", "-diagnostics", "diagnostics":
			fmt.Print(api.DiagnosticsReport())
			os.Exit(0)
		}
	}
	if len(os.Args) >= 2 && os.Args[1] == "git-credential" {
		os.Exit(api.RunGitCredentialHelper(os.Args[2:]))
	}
	if len(os.Args) >= 2 && os.Args[1] == "run" {
		os.Exit(api.RunCLI(os.Args[2:]))
	}
	if len(os.Args) >= 2 && os.Args[1] == "load" {
		os.Exit(api.RunLoadCLI(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) >= 2 && os.Args[1] == "docs" {
		os.Exit(api.RunDocsCLI(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) >= 2 && os.Args[1] == "openapi" {
		os.Exit(api.RunOpenAPICLI(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) >= 2 && os.Args[1] == "mcp" {
		os.Exit(api.RunMCPServer(os.Args[2:]))
	}

	api.WaitForPreviousInstance(previousInstance)

	if path, err := api.InstallLogFile(); err != nil {
		fmt.Fprintf(os.Stderr, "kurlo: could not open the log file at %s: %v\n", path, err)
	}

	app := api.NewApp()
	if err := runDesktopApp(app, assets); err != nil {
		println("Error:", err.Error())
	}
}

const kurloSingleInstanceID = "dev.kurlo.app"

func hideWindowOnClose(goos string) bool {
	return goos == "darwin"
}

func framelessWindow(goos string) bool {
	return goos == "windows" || goos == "linux"
}

func runDesktopApp(app *api.App, frontendAssets embed.FS) error {
	wailsApp := application.New(buildAppOptions(app, frontendAssets))
	window := wailsApp.Window.NewWithOptions(buildWindowOptions())
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if app.BeforeClose(wailsApp.Context()) {
			e.Cancel()
			return
		}
		if hideWindowOnClose(runtime.GOOS) {
			e.Cancel()
			window.Hide()
		}
	})
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		payload := map[string]any{"files": e.Context().DroppedFiles()}
		if details := e.Context().DropTargetDetails(); details != nil {
			payload["x"] = details.X
			payload["y"] = details.Y
		}
		wailsApp.Event.Emit("wails:file-drop", payload)
	})
	wailsApp.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) {
		window.Show()
	})
	if menu := buildMenu(app); menu != nil {
		wailsApp.Menu.SetApplicationMenu(menu)
	}
	return wailsApp.Run()
}

func buildAppOptions(app *api.App, frontendAssets embed.FS) application.Options {
	return application.Options{
		Name:        "Kurlo",
		Description: "Cross-platform desktop API client",
		Services:    []application.Service{application.NewService(app)},
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(frontendAssets),
		},
		SingleInstance: newSingleInstanceLock(func() {
			app.Show()
		}),
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	}
}

func buildWindowOptions() application.WebviewWindowOptions {
	bgR, bgG, bgB, bgA := api.InitialWindowBackgroundRGBA()
	return application.WebviewWindowOptions{
		Name:             "main",
		Title:            "Kurlo",
		Width:            1280,
		Height:           820,
		MinWidth:         1120,
		MinHeight:        680,
		Frameless:        framelessWindow(runtime.GOOS),
		URL:              "/",
		EnableFileDrop:   true,
		BackgroundColour: application.NewRGBA(bgR, bgG, bgB, bgA),
		Mac: application.MacWindow{
			TitleBar: application.MacTitleBarHidden,
			Backdrop: application.MacBackdropTransparent,
		},
		Windows: buildWindowsOptions(api.InitialWindowResolvedTheme()),
	}
}

func newSingleInstanceLock(showExistingWindow func()) *application.SingleInstanceOptions {
	if showExistingWindow == nil {
		showExistingWindow = func() {}
	}
	return &application.SingleInstanceOptions{
		UniqueID: kurloSingleInstanceID,
		OnSecondInstanceLaunch: func(_ application.SecondInstanceData) {
			showExistingWindow()
		},
	}
}

func buildWindowsOptions(resolvedTheme string) application.WindowsWindow {
	theme := application.Dark
	if resolvedTheme == "light" {
		theme = application.Light
	}
	return application.WindowsWindow{
		Theme: theme,
		CustomTheme: application.ThemeSettings{
			DarkModeActive: &application.WindowTheme{
				TitleBarColour:  application.NewRGBPtr(12, 12, 14),
				TitleTextColour: application.NewRGBPtr(236, 236, 239),
				BorderColour:    application.NewRGBPtr(45, 45, 50),
			},
			DarkModeInactive: &application.WindowTheme{
				TitleBarColour:  application.NewRGBPtr(17, 17, 19),
				TitleTextColour: application.NewRGBPtr(133, 133, 142),
				BorderColour:    application.NewRGBPtr(34, 34, 38),
			},
			LightModeActive: &application.WindowTheme{
				TitleBarColour:  application.NewRGBPtr(247, 247, 248),
				TitleTextColour: application.NewRGBPtr(23, 23, 26),
				BorderColour:    application.NewRGBPtr(223, 223, 228),
			},
			LightModeInactive: &application.WindowTheme{
				TitleBarColour:  application.NewRGBPtr(241, 241, 243),
				TitleTextColour: application.NewRGBPtr(107, 107, 116),
				BorderColour:    application.NewRGBPtr(236, 236, 239),
			},
		},
	}
}

func addViewMenu(m *application.Menu, app *api.App) {
	view := m.AddSubmenu("View")
	view.Add("Actual Size").SetAccelerator("CmdOrCtrl+0").OnClick(func(*application.Context) { app.MenuZoom("reset") })
	view.Add("Zoom In").SetAccelerator("CmdOrCtrl+=").OnClick(func(*application.Context) { app.MenuZoom("in") })
	view.Add("Zoom Out").SetAccelerator("CmdOrCtrl+-").OnClick(func(*application.Context) { app.MenuZoom("out") })
}

func buildMenu(app *api.App) *application.Menu {
	return buildMenuFor(app, runtime.GOOS)
}

func addMacAppMenu(m *application.Menu) {
	appMenu := m.AddSubmenu("Kurlo")
	appMenu.AddRole(application.About)
	appMenu.AddSeparator()
	appMenu.AddRole(application.ServicesMenu)
	appMenu.AddSeparator()
	appMenu.AddRole(application.Hide)
	appMenu.AddRole(application.HideOthers)
	appMenu.AddRole(application.UnHide)
	appMenu.AddSeparator()
	appMenu.AddRole(application.Quit)
}

func buildMenuFor(app *api.App, goos string) *application.Menu {
	if goos == "darwin" {
		m := application.NewMenu()
		addMacAppMenu(m)
		m.AddRole(application.EditMenu)
		addViewMenu(m, app)
		m.AddRole(application.WindowMenu)
		return m
	}
	if goos == "linux" {
		return nil
	}

	appMenu := application.NewMenu()
	kurlo := appMenu.AddSubmenu("Kurlo")
	kurlo.Add("Quit").SetAccelerator("CmdOrCtrl+Q").OnClick(func(*application.Context) { app.Quit() })
	addViewMenu(appMenu, app)
	return appMenu
}
