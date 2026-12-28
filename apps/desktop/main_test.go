package main

import (
	"embed"
	"os"
	"slices"
	"testing"

	"github.com/stormhop/kurlo/apps/desktop/internal/api"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// TestMain installs a global application instance because Wails v3's built-in
// menu roles resolve labels and click handlers through the global app.
func TestMain(m *testing.M) {
	application.New(application.Options{Name: "Kurlo"})
	os.Exit(m.Run())
}

func TestBuildAppOptionsEnablesSingleInstanceLock(t *testing.T) {
	app := api.NewApp()
	opts := buildAppOptions(app, embed.FS{})

	if opts.SingleInstance == nil {
		t.Fatalf("expected single instance lock to be configured")
	}
	if got := opts.SingleInstance.UniqueID; got != kurloSingleInstanceID {
		t.Fatalf("expected single instance id %q, got %q", kurloSingleInstanceID, got)
	}
	if opts.SingleInstance.OnSecondInstanceLaunch == nil {
		t.Fatalf("expected second instance launch callback to be configured")
	}
}

func TestSingleInstanceLockShowsExistingWindowOnSecondLaunch(t *testing.T) {
	calls := 0
	lock := newSingleInstanceLock(func() {
		calls++
	})

	lock.OnSecondInstanceLaunch(application.SecondInstanceData{
		Args:       []string{"--activate"},
		WorkingDir: t.TempDir(),
	})

	if calls != 1 {
		t.Fatalf("expected existing window to be shown once, got %d calls", calls)
	}
}

func TestBuildWindowsOptionsUsesResolvedTheme(t *testing.T) {
	if got := buildWindowsOptions("dark").Theme; got != application.Dark {
		t.Fatalf("expected dark Windows titlebar theme, got %v", got)
	}
	if got := buildWindowsOptions("light").Theme; got != application.Light {
		t.Fatalf("expected light Windows titlebar theme, got %v", got)
	}
	if buildWindowsOptions("dark").CustomTheme.DarkModeActive == nil {
		t.Fatalf("expected Windows custom titlebar colors to be configured")
	}
}

func TestOnlyMacOSHidesTheWindowOnClose(t *testing.T) {
	if !hideWindowOnClose("darwin") {
		t.Fatalf("expected macOS to keep the app alive in the Dock when the window closes")
	}
	for _, goos := range []string{"linux", "windows"} {
		if hideWindowOnClose(goos) {
			t.Fatalf("expected closing the window on %s to quit, not hide into an unreachable process", goos)
		}
	}
}

func TestLinuxAndWindowsDrawTheirOwnTitleBar(t *testing.T) {
	for _, goos := range []string{"linux", "windows"} {
		if !framelessWindow(goos) {
			t.Fatalf("expected %s to use the app's own title bar", goos)
		}
	}
	if framelessWindow("darwin") {
		t.Fatalf("expected macOS to keep its native traffic lights")
	}
}

func menuItems(menu *application.Menu) []*application.MenuItem {
	if menu == nil {
		return nil
	}
	var items []*application.MenuItem
	for i := 0; ; i++ {
		item := menu.ItemAt(i)
		if item == nil {
			return items
		}
		items = append(items, item)
	}
}

func TestLinuxHasNoMenuBar(t *testing.T) {
	if got := buildMenuFor(api.NewApp(), "linux"); got != nil {
		t.Fatalf("expected no GTK menu bar on Linux, got %d items", len(menuItems(got)))
	}
}

func TestMacMenuKeepsZoom(t *testing.T) {
	var labels []string
	for _, item := range menuItems(buildMenuFor(api.NewApp(), "darwin")) {
		if item.GetSubmenu() == nil {
			continue
		}
		for _, sub := range menuItems(item.GetSubmenu()) {
			labels = append(labels, sub.Label())
		}
	}
	for _, want := range []string{"Zoom In", "Zoom Out", "Actual Size"} {
		if !slices.Contains(labels, want) {
			t.Fatalf("macOS menu lost %q: %v", want, labels)
		}
	}
}

func TestNonMacMenuOffersNoWayToHideTheWindow(t *testing.T) {
	for _, goos := range []string{"windows"} {
		var labels []string
		var walk func(items []*application.MenuItem)
		walk = func(items []*application.MenuItem) {
			for _, item := range items {
				labels = append(labels, item.Label())
				if sub := item.GetSubmenu(); sub != nil {
					walk(menuItems(sub))
				}
			}
		}
		walk(menuItems(buildMenuFor(api.NewApp(), goos)))

		for _, label := range labels {
			if label == "Hide Window" || label == "Show Window" {
				t.Fatalf("%s menu still offers %q: %v", goos, label, labels)
			}
		}
		if !slices.Contains(labels, "Quit") {
			t.Fatalf("%s menu lost Quit: %v", goos, labels)
		}
	}
}
