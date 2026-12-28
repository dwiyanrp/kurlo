package api

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// ServiceStartup adapts the Wails v2 OnStartup callback to the Wails v3
// service lifecycle. Wails excludes ServiceStartup from frontend bindings.
func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	a.Startup(ctx)
	return nil
}

// ServiceShutdown adapts the Wails v2 OnShutdown callback to the Wails v3
// service lifecycle.
func (a *App) ServiceShutdown() error {
	a.Shutdown(context.Background())
	return nil
}
