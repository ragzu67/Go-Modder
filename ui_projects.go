package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func createProjectHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var request struct {
		Name        string `json:"name"`
		Game        string `json:"game"`
		Author      string `json:"author"`
		Version     string `json:"version"`
		Description string `json:"description"`
		Workspace   string `json:"workspace"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid request")
		return
	}
	id := slugify(request.Name)
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "Mod name is required")
		return
	}
	if strings.TrimSpace(request.Game) == "" {
		writeJSONError(w, http.StatusBadRequest, "Game is required")
		return
	}
	if request.Workspace != "2d" && request.Workspace != "3d" {
		writeJSONError(w, http.StatusBadRequest, "Workspace must be 2d or 3d")
		return
	}
	if strings.TrimSpace(request.Version) == "" {
		request.Version = "1.0.0"
	}

	projectDir := filepath.Join("mods", id)
	args := []string{
		request.Name,
		"--game", request.Game,
		"--author", request.Author,
		"--version", request.Version,
		"--description", request.Description,
		"--workspace", request.Workspace,
		"--output", projectDir,
	}
	var output bytes.Buffer
	if err := initCommand(args, &output); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSONResponse(w, http.StatusCreated, map[string]string{
		"name":      request.Name,
		"game":      request.Game,
		"id":        id,
		"directory": projectDir,
		"workspace": request.Workspace,
	})
}

func buildProjectHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var request struct {
		Directory string `json:"directory"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid request")
		return
	}
	projectDir := filepath.Clean(request.Directory)
	relative, err := filepath.Rel("mods", projectDir)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) || filepath.IsAbs(relative) {
		writeJSONError(w, http.StatusBadRequest, "Invalid mod directory")
		return
	}
	if _, err := os.Stat(filepath.Join(projectDir, "mod.json")); err != nil {
		writeJSONError(w, http.StatusNotFound, "Mod project not found")
		return
	}

	archive, err := os.CreateTemp("", "go-modder-*.zip")
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not create archive")
		return
	}
	archivePath := archive.Name()
	if err := archive.Close(); err != nil {
		_ = os.Remove(archivePath)
		writeJSONError(w, http.StatusInternalServerError, "Could not create archive")
		return
	}
	defer os.Remove(archivePath)

	var output bytes.Buffer
	if err := buildCommand([]string{"--dir", projectDir, "--output", archivePath}, &output); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	data, err := os.ReadFile(archivePath)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not read archive")
		return
	}
	manifest, err := readProjectManifest(projectDir)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not parse manifest")
		return
	}
	filename := fmt.Sprintf("%s-%s.zip", manifest.ID, manifest.Version)
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func readProjectManifest(projectDir string) (ModManifest, error) {
	data, err := os.ReadFile(filepath.Join(projectDir, "mod.json"))
	if err != nil {
		return ModManifest{}, err
	}
	var manifest ModManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return ModManifest{}, err
	}
	return manifest, nil
}
