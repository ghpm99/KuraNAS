package files

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdjustItemNameReplacesWhatTheServerCannotStore(t *testing.T) {
	adjustments := map[string]string{
		`relatório..pdf`:       `relatório..pdf`,
		`reunião: pauta?.txt`:  `reunião_ pauta_.txt`,
		`a<b>c"d|e*f.txt`:      `a_b_c_d_e_f.txt`,
		"linha\tcom\ncontrole": "linha_com_controle",
		"nulo\x00aqui":         "nulo_aqui",
		`barra/e\contra.txt`:   `barra_e_contra.txt`,
		`termina com ponto.`:   `termina com ponto_`,
		`termina com pontos..`: `termina com pontos__`,
		`CON`:                  `CON_`,
		`nul.txt`:              `nul_.txt`,
		`COM1.log`:             `COM1_.log`,
		`console.txt`:          `console.txt`,
		`  espaços.txt  `:      `espaços.txt`,
	}
	for rawName, expectedName := range adjustments {
		adjustedName, err := adjustItemName(rawName)
		if err != nil || adjustedName != expectedName {
			t.Fatalf("adjustItemName(%q) = %q, %v; want %q", rawName, adjustedName, err, expectedName)
		}
	}
}

func TestAdjustItemNameRefusesWhatCannotBeAdjusted(t *testing.T) {
	for _, rawName := range []string{"", "   ", ".", "..", strings.Repeat("a", maxFileNameBytes+1)} {
		_, err := adjustItemName(rawName)
		var operationErr *FileOperationError
		if !errors.As(err, &operationErr) || operationErr.StatusCode != http.StatusBadRequest || operationErr.MessageKey != "ERROR_FILE_NAME_INVALID" {
			t.Fatalf("adjustItemName(%q) must be refused with 400, got %v", rawName, err)
		}
	}
}

func TestInitUploadAnswersTheAdjustedFileName(t *testing.T) {
	environment := newUploadTestEnvironment(t, nil)

	recorder := postInitUpload(newUploadRouter(environment.service), `{"file_name":"ata: março?.txt","size":3}`)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d %s", recorder.Code, recorder.Body.String())
	}
	if response := decodeInitResponse(t, recorder); response.FileName != "ata_ março_.txt" || response.UploadID == "" {
		t.Fatalf("expected the adjusted name and a session, got %+v", response)
	}
}

func TestInitUploadAnswersTheFileNameEvenWhenNothingWasAdjusted(t *testing.T) {
	environment := newUploadTestEnvironment(t, nil)

	response := decodeInitResponse(t, postInitUpload(newUploadRouter(environment.service), `{"file_name":"normal.txt","size":3}`))

	if response.FileName != "normal.txt" {
		t.Fatalf("expected file_name normal.txt, got %+v", response)
	}
}

func TestInitUploadAdjustsRelativePathFolders(t *testing.T) {
	environment := newUploadTestEnvironment(t, nil)

	initResult, err := environment.service.InitUpload(UploadInitRequest{FileName: "f.txt", Size: 1, RelativePath: "projeto: v2/CON"})

	if err != nil || initResult.UploadID == "" {
		t.Fatalf("InitUpload failed: %+v %v", initResult, err)
	}
	session, readErr := loadUploadSession(initResult.UploadID)
	if readErr != nil || session.RelativePath != "projeto_ v2/CON_" {
		t.Fatalf("expected adjusted relative folders, got %q (%v)", session.RelativePath, readErr)
	}
}

func TestMultipartUploadStoresAndReportsTheAdjustedName(t *testing.T) {
	service, entryPoint := newUploadTestService(t, nil)

	result, err := uploadSingle(t, service, "nota: final?.txt", "conteudo", UploadOptions{})

	if err != nil || len(result.Files) != 1 {
		t.Fatalf("unexpected result %+v %v", result, err)
	}
	if result.Files[0].Name != "nota_ final_.txt" || result.Files[0].Status != UploadStatusUploaded {
		t.Fatalf("expected the adjusted name reported, got %+v", result.Files[0])
	}
	requireFileContent(t, filepath.Join(entryPoint, "nota_ final_.txt"), "conteudo")
}

func TestMultipartUploadAdjustsRelativePathFolders(t *testing.T) {
	service, entryPoint := newUploadTestService(t, nil)
	headers := buildMultipartFileHeaders(t, "files", map[string]string{"f.txt": "x"})

	_, err := service.UploadFilesWithOptions(0, headers, UploadOptions{RelativePaths: []string{"fotos: 2026/f.txt"}})

	if err != nil {
		t.Fatalf("UploadFilesWithOptions: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(entryPoint, "fotos_ 2026", "f.txt")); statErr != nil {
		t.Fatalf("expected the adjusted folder to be created: %v", statErr)
	}
}
