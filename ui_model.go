package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

type modelPart struct {
	Type     string  `json:"type"`
	X        int     `json:"x"`
	Y        int     `json:"y"`
	Color    string  `json:"color"`
	Rotation int     `json:"rotation,omitempty"`
	Scale    float64 `json:"scale"`
	Hardness int     `json:"hardness"`
	Anchored bool    `json:"anchored"`
	Shadow   bool    `json:"shadow,omitempty"`
	Image    string  `json:"image,omitempty"`
}

type modelAnimation struct {
	Rotate bool `json:"rotate"`
	Flames bool `json:"flames"`
}

type modelProject struct {
	Parts     []modelPart    `json:"parts"`
	Animation modelAnimation `json:"animation"`
}

type assistantMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

var safeProjectID = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var safeTextureName = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*\.(png|jpg|jpeg|webp)$`)
var safeHexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
var safeScriptCall = regexp.MustCompile(`^(rotate_all|flame|color_part|shadow_part)\s*\((.*)\)$`)

func validModelPart(kind, color string) bool {
	partTypes := map[string]bool{
		"square": true, "circle": true, "triangle": true, "connector": true, "flame": true,
	}
	return partTypes[kind] && safeHexColor.MatchString(color)
}

func saveModelHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var request struct {
		ID        string         `json:"id"`
		Parts     []modelPart    `json:"parts"`
		Animation modelAnimation `json:"animation"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid model data")
		return
	}
	if !safeProjectID.MatchString(request.ID) || len(request.Parts) > 300 {
		writeJSONError(w, http.StatusBadRequest, "Invalid project or too many model parts")
		return
	}
	for i := range request.Parts {
		part := &request.Parts[i]
		if part.Scale == 0 {
			part.Scale = 1
		}
		if part.Hardness == 0 {
			part.Hardness = 50
		}
		if part.X < 0 || part.X > 29 || part.Y < 0 || part.Y > 19 ||
			part.Rotation < -360 || part.Rotation > 360 ||
			part.Scale < 0.25 || part.Scale > 4 ||
			part.Hardness < 1 || part.Hardness > 100 ||
			!validModelPart(part.Type, part.Color) ||
			(part.Image != "" && !safeTextureName.MatchString(part.Image)) {
			writeJSONError(w, http.StatusBadRequest, "Invalid model part")
			return
		}
	}
	projectDir := filepath.Join("mods", request.ID)
	manifest, err := readProjectManifest(projectDir)
	if err != nil || manifest.ID != request.ID || manifest.Workspace != "2d" {
		writeJSONError(w, http.StatusNotFound, "2D project not found")
		return
	}
	modelPath := filepath.Join(projectDir, "workspace", "2d", "model.json")
	if err := os.MkdirAll(filepath.Dir(modelPath), 0o755); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not save model")
		return
	}
	project := modelProject{
		Parts:     request.Parts,
		Animation: request.Animation,
	}
	if err := writeModelProject(modelPath, project); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not save model")
		return
	}
	writeJSONResponse(w, http.StatusOK, map[string]string{"saved": modelPath})
}
