//go:build ssh_only
// +build ssh_only

package main

import "errors"

var errRecorderDisabled = errors.New("recorder disabled in SSH-only build")

func (a *App) RecorderStart(sessionID string, width int, height int, title string) (string, error) {
	return "", errRecorderDisabled
}

func (a *App) RecorderWriteData(filePath string, data string) error {
	return errRecorderDisabled
}

func (a *App) RecorderStop(filePath string) error {
	return errRecorderDisabled
}

func (a *App) RecorderIsRecording(filePath string) bool {
	return false
}

func (a *App) RecorderList() ([]struct{}, error) {
	return nil, errRecorderDisabled
}

func (a *App) RecorderDelete(filePath string) error {
	return errRecorderDisabled
}

func (a *App) RecorderGetContent(filePath string) (string, error) {
	return "", errRecorderDisabled
}

func (a *App) RecorderOpenDir() error {
	return errRecorderDisabled
}
