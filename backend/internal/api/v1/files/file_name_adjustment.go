package files

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"unicode"
)

const maxFileNameBytes = 255

const nameReplacementCharacter = '_'

const forbiddenNameCharacters = `<>:"|?*/\`

var windowsReservedNameStems = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

func adjustItemName(rawName string) (string, error) {
	trimmedName := strings.TrimSpace(rawName)
	if trimmedName == "" || trimmedName == "." || trimmedName == ".." {
		return "", invalidFileNameError(rawName)
	}
	adjustedName := suffixWindowsReservedStem(replaceTrailingDotsAndSpaces(replaceForbiddenCharacters(trimmedName)))
	if len(adjustedName) > maxFileNameBytes {
		return "", invalidFileNameError(rawName)
	}
	return adjustedName, nil
}

func replaceForbiddenCharacters(name string) string {
	return strings.Map(func(character rune) rune {
		if unicode.IsControl(character) || strings.ContainsRune(forbiddenNameCharacters, character) {
			return nameReplacementCharacter
		}
		return character
	}, name)
}

func replaceTrailingDotsAndSpaces(name string) string {
	keptName := strings.TrimRight(name, ". ")
	replacedCount := len(name) - len(keptName)
	return keptName + strings.Repeat(string(nameReplacementCharacter), replacedCount)
}

func suffixWindowsReservedStem(name string) string {
	extension := filepath.Ext(name)
	stem := strings.TrimSuffix(name, extension)
	if !windowsReservedNameStems[strings.ToUpper(stem)] {
		return name
	}
	return stem + string(nameReplacementCharacter) + extension
}

func invalidFileNameError(rawName string) *FileOperationError {
	return newFileOperationError(http.StatusBadRequest, "ERROR_FILE_NAME_INVALID", fmt.Errorf("invalid file name %q", rawName))
}
