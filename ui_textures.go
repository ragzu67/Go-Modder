package main

import (
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func importTextureHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 9<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Image must be smaller than 8 MB")
		return
	}
	id := r.FormValue("id")
	if !safeProjectID.MatchString(id) {
		writeJSONError(w, http.StatusBadRequest, "Invalid project")
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Choose a PNG, JPG, or WebP image")
		return
	}
	defer file.Close()

	extension := strings.ToLower(filepath.Ext(header.Filename))
	switch extension {
	case ".png", ".jpg", ".jpeg", ".webp":
	default:
		writeJSONError(w, http.StatusBadRequest, "Only PNG, JPG, and WebP images are supported")
		return
	}
	projectDir := filepath.Join("mods", id)
	manifest, err := readProjectManifest(projectDir)
	if err != nil || manifest.ID != id || manifest.Workspace != "2d" {
		writeJSONError(w, http.StatusNotFound, "2D project not found")
		return
	}
	baseName := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	name := slugify(strings.TrimSuffix(baseName, filepath.Ext(baseName)))
	if name == "" {
		name = "texture"
	}
	filename := name + extension
	texturePath := filepath.Join(projectDir, "workspace", "2d", "textures", filename)
	if err := os.MkdirAll(filepath.Dir(texturePath), 0o755); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not save image")
		return
	}
	out, err := os.OpenFile(texturePath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not save image")
		return
	}
	written, copyErr := io.Copy(out, io.LimitReader(file, 8<<20+1))
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(texturePath)
		writeJSONError(w, http.StatusInternalServerError, "Could not save image")
		return
	}
	if written > 8<<20 {
		_ = os.Remove(texturePath)
		writeJSONError(w, http.StatusBadRequest, "Image must be smaller than 8 MB")
		return
	}
	writeJSONResponse(w, http.StatusCreated, map[string]string{"filename": filename, "url": "/api/texture/file?id=" + id + "&name=" + filename})
}

func textureFileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	id, filename := r.URL.Query().Get("id"), r.URL.Query().Get("name")
	if !safeProjectID.MatchString(id) || !safeTextureName.MatchString(filename) {
		http.NotFound(w, r)
		return
	}
	projectDir := filepath.Join("mods", id)
	manifest, err := readProjectManifest(projectDir)
	if err != nil || manifest.ID != id || manifest.Workspace != "2d" {
		http.NotFound(w, r)
		return
	}
	texturePath := filepath.Join(projectDir, "workspace", "2d", "textures", filename)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", mime.TypeByExtension(filepath.Ext(filename)))
	http.ServeFile(w, r, texturePath)
}
