package updater

import (
	"fmt"
	"nas-go/api/pkg/applog"
	"os"
	"path/filepath"
)

const (
	stagedDirSuffix   = ".new"
	previousDirSuffix = ".previous"
	scriptsDirName    = "scripts"
	venvDirName       = ".venv"
)

var updatableAssetDirs = []string{"dist", "icons", "translations", scriptsDirName, "downloads"}

type assetSwap struct {
	installDir   string
	dirName      string
	hadPrevious  bool
	isNewInPlace bool
	hasMovedVenv bool
}

func (swap assetSwap) installedPath() string {
	return filepath.Join(swap.installDir, swap.dirName)
}

func (swap assetSwap) stagedPath() string {
	return swap.installedPath() + stagedDirSuffix
}

func (swap assetSwap) previousPath() string {
	return swap.installedPath() + previousDirSuffix
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func binaryFileName() string {
	if runtimeGOOS == "windows" {
		return "kuranas.exe"
	}
	return "kuranas"
}

// applyFullUpdate installs the extracted package into the installation
// directory in two phases. First every asset directory is staged next to the
// installed one; then the staged directories and finally the binary are swapped
// in. Any failure rolls every completed step back, so the previous version keeps
// working. The installed scripts/.venv is carried over to the new scripts dir.
func applyFullUpdate(extractedDir string) error {
	installDir, err := getInstallDir()
	if err != nil {
		return err
	}

	newBinaryPath := filepath.Join(extractedDir, binaryFileName())
	if !pathExists(newBinaryPath) {
		return fmt.Errorf("new binary not found in extracted files: %s", binaryFileName())
	}

	stagedDirNames, err := stageAssetDirs(extractedDir, installDir)
	if err != nil {
		return err
	}

	completedSwaps, err := swapStagedDirs(installDir, stagedDirNames)
	if err != nil {
		return err
	}

	if err := applyBinaryUpdate(extractedDir, installDir); err != nil {
		rollbackBinary(installDir)
		rollbackSwaps(completedSwaps)
		removeStagedDirs(installDir, stagedDirNames)
		return err
	}

	discardPreviousDirs(completedSwaps)
	return nil
}

func stageAssetDirs(extractedDir, installDir string) ([]string, error) {
	stagedDirNames := []string{}
	for _, dirName := range updatableAssetDirs {
		sourceDir := filepath.Join(extractedDir, dirName)
		if !pathExists(sourceDir) {
			continue
		}

		stagedPath := filepath.Join(installDir, dirName) + stagedDirSuffix
		stagedDirNames = append(stagedDirNames, dirName)
		if err := osRemoveAllFunc(stagedPath); err != nil {
			removeStagedDirs(installDir, stagedDirNames)
			return nil, fmt.Errorf("failed to clear stale staging of %s: %w", dirName, err)
		}
		if err := copyDir(sourceDir, stagedPath); err != nil {
			removeStagedDirs(installDir, stagedDirNames)
			return nil, fmt.Errorf("failed to stage new %s: %w", dirName, err)
		}
	}
	return stagedDirNames, nil
}

func removeStagedDirs(installDir string, dirNames []string) {
	for _, dirName := range dirNames {
		stagedPath := filepath.Join(installDir, dirName) + stagedDirSuffix
		if err := osRemoveAllFunc(stagedPath); err != nil {
			applog.ErrorWithStack("failed to remove staged update directory", err, "path", stagedPath)
		}
	}
}

func swapStagedDirs(installDir string, dirNames []string) ([]assetSwap, error) {
	completedSwaps := []assetSwap{}
	for _, dirName := range dirNames {
		swap, err := swapAssetDir(installDir, dirName)
		if err != nil {
			rollbackSwaps(completedSwaps)
			removeStagedDirs(installDir, dirNames)
			return nil, err
		}
		completedSwaps = append(completedSwaps, swap)
	}
	return completedSwaps, nil
}

func swapAssetDir(installDir, dirName string) (assetSwap, error) {
	swap := assetSwap{installDir: installDir, dirName: dirName}

	if err := osRemoveAllFunc(swap.previousPath()); err != nil {
		return swap, fmt.Errorf("failed to clear stale previous %s: %w", dirName, err)
	}

	if pathExists(swap.installedPath()) {
		if err := osRenameFunc(swap.installedPath(), swap.previousPath()); err != nil {
			return swap, fmt.Errorf("failed to set aside current %s: %w", dirName, err)
		}
		swap.hadPrevious = true
	}

	if err := carryScriptsVenv(&swap); err != nil {
		rollbackSwap(swap)
		return swap, err
	}

	if err := osRenameFunc(swap.stagedPath(), swap.installedPath()); err != nil {
		rollbackSwap(swap)
		return swap, fmt.Errorf("failed to install new %s: %w", dirName, err)
	}
	swap.isNewInPlace = true
	return swap, nil
}

func carryScriptsVenv(swap *assetSwap) error {
	if swap.dirName != scriptsDirName || !swap.hadPrevious {
		return nil
	}

	previousVenv := filepath.Join(swap.previousPath(), venvDirName)
	if !pathExists(previousVenv) {
		return nil
	}

	if err := osRenameFunc(previousVenv, filepath.Join(swap.stagedPath(), venvDirName)); err != nil {
		return fmt.Errorf("failed to carry over scripts %s: %w", venvDirName, err)
	}
	swap.hasMovedVenv = true
	return nil
}

func rollbackSwaps(completedSwaps []assetSwap) {
	for index := len(completedSwaps) - 1; index >= 0; index-- {
		rollbackSwap(completedSwaps[index])
	}
}

func rollbackSwap(swap assetSwap) {
	if swap.hasMovedVenv {
		restoreScriptsVenv(swap)
	}
	if swap.isNewInPlace {
		if err := osRemoveAllFunc(swap.installedPath()); err != nil {
			applog.ErrorWithStack("rollback: failed to remove new directory", err, "path", swap.installedPath())
		}
	}
	if swap.hadPrevious {
		if err := osRenameFunc(swap.previousPath(), swap.installedPath()); err != nil {
			applog.ErrorWithStack("rollback: failed to restore previous directory", err, "path", swap.installedPath())
		}
	}
}

func restoreScriptsVenv(swap assetSwap) {
	venvInInstalled := filepath.Join(swap.installedPath(), venvDirName)
	venvInStaged := filepath.Join(swap.stagedPath(), venvDirName)
	currentVenv := venvInStaged
	if pathExists(venvInInstalled) {
		currentVenv = venvInInstalled
	}

	previousVenv := filepath.Join(swap.previousPath(), venvDirName)
	if err := osRenameFunc(currentVenv, previousVenv); err != nil {
		applog.ErrorWithStack("rollback: failed to restore scripts .venv", err, "path", previousVenv)
	}
}

func discardPreviousDirs(completedSwaps []assetSwap) {
	for _, swap := range completedSwaps {
		if !swap.hadPrevious {
			continue
		}
		if err := osRemoveAllFunc(swap.previousPath()); err != nil {
			applog.ErrorWithStack("failed to remove previous directory after update", err, "path", swap.previousPath())
		}
	}
}

func applyBinaryUpdate(extractedDir, installDir string) error {
	binaryName := binaryFileName()

	newBinaryPath := filepath.Join(extractedDir, binaryName)
	if !pathExists(newBinaryPath) {
		return fmt.Errorf("new binary not found in extracted files: %s", binaryName)
	}

	currentPath := filepath.Join(installDir, binaryName)
	oldPath := currentPath + ".old"

	os.Remove(oldPath)

	if err := osRenameFunc(currentPath, oldPath); err != nil {
		return fmt.Errorf("failed to rename current binary: %w", err)
	}

	if err := copyFile(newBinaryPath, currentPath); err != nil {
		osRenameFunc(oldPath, currentPath)
		return fmt.Errorf("failed to copy new binary: %w", err)
	}

	if runtimeGOOS != "windows" {
		if err := osChmodFunc(currentPath, 0755); err != nil {
			return fmt.Errorf("failed to set executable permissions: %w", err)
		}
	}

	return nil
}

func rollbackBinary(installDir string) {
	currentPath := filepath.Join(installDir, binaryFileName())
	oldPath := currentPath + ".old"
	if !pathExists(oldPath) {
		return
	}

	os.Remove(currentPath)
	if err := osRenameFunc(oldPath, currentPath); err != nil {
		applog.ErrorWithStack("rollback: failed to restore previous binary", err, "path", currentPath)
	}
}
