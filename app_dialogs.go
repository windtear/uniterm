package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// OpenFileDialogFiltered is like OpenFileDialog but restricts the picker to
// a single extension filter (e.g. for importing a specific file format).
func (a *App) OpenFileDialogFiltered(title, filterDisplayName, filterPattern string, startDir ...string) (string, error) {
	return a.app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:     title,
		Directory: resolveDialogDir(firstArg(startDir)),
		Filters: []application.FileFilter{
			{DisplayName: filterDisplayName, Pattern: filterPattern},
		},
	}).PromptForSingleSelection()
}

// OpenMultipleFilesDialog / OpenDirectoryDialog accept a candidate list of
// start directories (e.g. [last-used dir, local pane cwd]); the first existing
// one wins, home is the final fallback.
func (a *App) OpenMultipleFilesDialog(startDir ...string) ([]string, error) {
	return a.openFileDialog("Select Files", startDir...).
		PromptForMultipleSelection()
}

func (a *App) OpenDirectoryDialog(startDir ...string) (string, error) {
	return a.openFileDialog("Select Directory", startDir...).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
}

func (a *App) SaveFileDialog(defaultName string, startDir ...string) (string, error) {
	return a.app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:     "Save File",
		Filename:  defaultName,
		Directory: resolveDialogDir(firstArg(startDir)),
	}).PromptForSingleSelection()
}

// SaveFileDialogFiltered is like SaveFileDialog but restricts the picker to
// a single extension filter (e.g. for exporting a specific file format).
func (a *App) SaveFileDialogFiltered(title, defaultName, filterDisplayName, filterPattern string, startDir ...string) (string, error) {
	return a.app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:     title,
		Filename:  defaultName,
		Directory: resolveDialogDir(firstArg(startDir)),
		Filters: []application.FileFilter{
			{DisplayName: filterDisplayName, Pattern: filterPattern},
		},
	}).PromptForSingleSelection()
}
