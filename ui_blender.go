package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func importBlenderModelHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 26<<20)
	if err := r.ParseMultipartForm(25 << 20); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Upload must be smaller than 25 MB")
		return
	}
	id := r.FormValue("id")
	if !safeProjectID.MatchString(id) {
		writeJSONError(w, http.StatusBadRequest, "Invalid project")
		return
	}
	file, header, err := r.FormFile("model")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Choose an OBJ or GLB model file")
		return
	}
	defer file.Close()

	extension := strings.ToLower(filepath.Ext(header.Filename))
	if extension != ".obj" && extension != ".glb" {
		writeJSONError(w, http.StatusBadRequest, "Only .obj and .glb model files are supported")
		return
	}
	projectDir := filepath.Join("mods", id)
	manifest, err := readProjectManifest(projectDir)
	if err != nil || manifest.ID != id || manifest.Workspace != "3d" {
		writeJSONError(w, http.StatusNotFound, "3D project not found")
		return
	}
	baseName := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	name := slugify(strings.TrimSuffix(baseName, filepath.Ext(baseName)))
	if name == "" {
		name = "blender-model"
	}
	filename := name + extension
	modelPath := filepath.Join(projectDir, "workspace", "3d", "models", filename)
	if err := os.MkdirAll(filepath.Dir(modelPath), 0o755); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not save model")
		return
	}
	out, err := os.OpenFile(modelPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not save model")
		return
	}
	written, copyErr := io.Copy(out, io.LimitReader(file, 25<<20+1))
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(modelPath)
		writeJSONError(w, http.StatusInternalServerError, "Could not save model")
		return
	}
	if written > 25<<20 {
		_ = os.Remove(modelPath)
		writeJSONError(w, http.StatusBadRequest, "Model file is larger than 25 MB")
		return
	}
	writeJSONResponse(w, http.StatusCreated, map[string]string{"filename": filename, "path": modelPath})
}
