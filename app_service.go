package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// These wrappers keep Wails bindings stable while letting us use context-aware internals.

func (a *App) ListProfilesJSON() (string, error) {
	ps, err := a.ListProfilesCtx(a.ctx)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(ps)
	return string(b), err
}

func (a *App) ListWalletsJSON(profileName string) (string, error) {
	ws, err := a.ListWalletsCtx(a.ctx, profileName)
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(ws)
	return string(b), err
}

func (a *App) SaveProfile(name string, isTestnet bool) error {
	return a.SaveProfileCtx(a.ctx, name, isTestnet)
}

func (a *App) SaveWallet(profile, label string, isTestnet bool) (string, error) {
	return a.SaveWalletCtx(a.ctx, profile, label, isTestnet)
}

func (a *App) SaveContainer(profileName, filename, filehash string) (string, error) {
	return a.SaveContainerCtx(a.ctx, profileName, filename, filehash)
}

func (a *App) SaveInscription(profileName string, containerID int) (string, error) {
	return a.SaveInscriptionCtx(a.ctx, profileName, containerID)
}

func (a *App) SaveGroupInscription(profileName string, containerIDs []int) (string, error) {
	return a.SaveGroupInscriptionCtx(a.ctx, profileName, containerIDs)
}

func (a *App) FundInscription(inscriptionID int) (string, error) {
	return a.FundInscriptionCtx(a.ctx, inscriptionID)
}

func (a *App) SpendInscription(inscriptionID int) (string, error) {
	return a.SpendInscriptionCtx(a.ctx, inscriptionID)
}

func (a *App) SplitWallet(profileName, fromLabel string) (SplitResult, error) {
	return a.SplitWalletCtx(a.ctx, profileName, fromLabel)
}

// ExportProfileInscriptionsCSV returns CSV for the given profile.
func (a *App) ExportProfileInscriptionsCSV(profileName string) (string, error) {
	return a.ExportProfileInscriptionsCSVCtx(a.ctx, profileName)
}

// SaveProfileInscriptionsCSV opens a Save File dialog and writes the CSV to disk.
// Returns the saved file path (empty if user canceled).
func (a *App) SaveProfileInscriptionsCSV(profileName string) (string, error) {
	csv, err := a.ExportProfileInscriptionsCSVCtx(a.ctx, profileName)
	if err != nil {
		return "", err
	}

	defaultName := fmt.Sprintf("%s-inscriptions.csv", profileName)
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Save Inscriptions CSV",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{{
			DisplayName: "CSV files",
			Pattern:     "*.csv",
		}},
	})
	if err != nil {
		return "", err
	}
	if path == "" { // user canceled
		return "", nil
	}
	if err := os.WriteFile(path, []byte(csv), 0o644); err != nil {
		return "", err
	}
	return path, nil
}
