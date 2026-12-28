// Package runtime provides the subset of the Wails v2 runtime API that Kurlo
// uses, implemented on top of Wails v3. Keeping the v2 function and type
// signatures lets the rest of the Go code stay unchanged after the upgrade.
package runtime

import (
	"context"
	"errors"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// FileFilter mirrors the Wails v2 file filter type.
type FileFilter = application.FileFilter

// OpenDialogOptions mirrors the Wails v2 open dialog options.
type OpenDialogOptions struct {
	DefaultDirectory                string
	DefaultFilename                 string
	Title                           string
	Filters                         []FileFilter
	ShowHiddenFiles                 bool
	CanCreateDirectories            bool
	ResolvesAliases                 bool
	TreatsFilePackagesAsDirectories bool
}

// SaveDialogOptions mirrors the Wails v2 save dialog options.
type SaveDialogOptions struct {
	DefaultDirectory                string
	DefaultFilename                 string
	Title                           string
	Filters                         []FileFilter
	ShowHiddenFiles                 bool
	CanCreateDirectories            bool
	HideExtension                   bool
	TreatsFilePackagesAsDirectories bool
}

// MessageDialogType mirrors the Wails v2 message dialog types.
type MessageDialogType int

// Message dialog types matching the Wails v2 constants.
const (
	InfoDialog MessageDialogType = iota
	QuestionDialog
	WarningDialog
	ErrorDialog
)

// MessageDialogOptions mirrors the Wails v2 message dialog options.
type MessageDialogOptions struct {
	Type          MessageDialogType
	Title         string
	Message       string
	Buttons       []string
	DefaultButton int
	CancelButton  int
}

// currentWindow returns the active window, falling back to the first window
// when called from a goroutine without an active window.
func currentWindow() application.Window {
	app := application.Get()
	if app == nil {
		return nil
	}
	if window := app.Window.Current(); window != nil {
		return window
	}
	if windows := app.Window.GetAll(); len(windows) > 0 {
		return windows[0]
	}
	return nil
}

// EventsEmit emits a custom event to the frontend.
func EventsEmit(_ context.Context, name string, data ...any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data...)
	}
}

// Quit quits the application.
func Quit(_ context.Context) {
	if app := application.Get(); app != nil {
		app.Quit()
	}
}

// WindowShow shows the window.
func WindowShow(_ context.Context) {
	if window := currentWindow(); window != nil {
		window.Show()
	}
}

// WindowSetBackgroundColour sets the window background colour.
func WindowSetBackgroundColour(_ context.Context, r, g, b, a uint8) {
	if window := currentWindow(); window != nil {
		window.SetBackgroundColour(application.NewRGBA(r, g, b, a))
	}
}

// WindowIsMinimised reports whether the window is minimised.
func WindowIsMinimised(_ context.Context) bool {
	if window := currentWindow(); window != nil {
		return window.IsMinimised()
	}
	return false
}

// ClipboardSetText writes text to the clipboard.
func ClipboardSetText(_ context.Context, text string) error {
	app := application.Get()
	if app == nil || !app.Clipboard.SetText(text) {
		return errors.New("clipboard unavailable")
	}
	return nil
}

// ClipboardGetText reads text from the clipboard.
func ClipboardGetText(_ context.Context) (string, error) {
	app := application.Get()
	if app == nil {
		return "", errors.New("clipboard unavailable")
	}
	text, ok := app.Clipboard.Text()
	if !ok {
		return "", errors.New("clipboard unavailable")
	}
	return text, nil
}

// BrowserOpenURL opens a URL in the default browser.
func BrowserOpenURL(_ context.Context, target string) {
	if app := application.Get(); app != nil {
		_ = app.Browser.OpenURL(target)
	}
}

// OpenFileDialog prompts for a single file.
func OpenFileDialog(_ context.Context, options OpenDialogOptions) (string, error) {
	return promptForPath(options, false)
}

// OpenDirectoryDialog prompts for a directory.
func OpenDirectoryDialog(_ context.Context, options OpenDialogOptions) (string, error) {
	return promptForPath(options, true)
}

func promptForPath(options OpenDialogOptions, directory bool) (string, error) {
	app := application.Get()
	if app == nil {
		return "", nil
	}
	dialog := app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		CanChooseDirectories:            directory,
		CanChooseFiles:                  !directory,
		CanCreateDirectories:            options.CanCreateDirectories,
		ShowHiddenFiles:                 options.ShowHiddenFiles,
		ResolvesAliases:                 options.ResolvesAliases,
		TreatsFilePackagesAsDirectories: options.TreatsFilePackagesAsDirectories,
		Filters:                         options.Filters,
		Title:                           options.Title,
		Directory:                       options.DefaultDirectory,
		Window:                          currentWindow(),
	})
	return dialog.PromptForSingleSelection()
}

// SaveFileDialog prompts for a save location.
func SaveFileDialog(_ context.Context, options SaveDialogOptions) (string, error) {
	app := application.Get()
	if app == nil {
		return "", nil
	}
	dialog := app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		CanCreateDirectories:            options.CanCreateDirectories,
		ShowHiddenFiles:                 options.ShowHiddenFiles,
		HideExtension:                   options.HideExtension,
		TreatsFilePackagesAsDirectories: options.TreatsFilePackagesAsDirectories,
		Title:                           options.Title,
		Directory:                       options.DefaultDirectory,
		Filename:                        options.DefaultFilename,
		Filters:                         options.Filters,
		Window:                          currentWindow(),
	})
	return dialog.PromptForSingleSelection()
}

// MessageDialog shows a message dialog. Wails v3 dialogs are callback based,
// so the selected button label is not returned.
func MessageDialog(_ context.Context, options MessageDialogOptions) (string, error) {
	app := application.Get()
	if app == nil {
		return "", nil
	}
	var dialog *application.MessageDialog
	switch options.Type {
	case QuestionDialog:
		dialog = app.Dialog.Question()
	case WarningDialog:
		dialog = app.Dialog.Warning()
	case ErrorDialog:
		dialog = app.Dialog.Error()
	default:
		dialog = app.Dialog.Info()
	}
	dialog.SetTitle(options.Title).SetMessage(options.Message)
	for _, label := range options.Buttons {
		dialog.AddButton(label)
	}
	dialog.Show()
	return "", nil
}
