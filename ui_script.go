package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func runScriptHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var request struct {
		ID       string `json:"id"`
		Language string `json:"language"`
		Code     string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid script request")
		return
	}
	if !safeProjectID.MatchString(request.ID) || (request.Language != "lua" && request.Language != "python") {
		writeJSONError(w, http.StatusBadRequest, "Choose a valid 2D project and Lua or Python")
		return
	}
	projectDir := filepath.Join("mods", request.ID)
	manifest, err := readProjectManifest(projectDir)
	if err != nil || manifest.ID != request.ID || manifest.Workspace != "2d" {
		writeJSONError(w, http.StatusNotFound, "2D project not found")
		return
	}
	project, err := readModelProject(filepath.Join(projectDir, "workspace", "2d", "model.json"))
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not read model")
		return
	}
	if err := runSafeScript(request.Code, &project); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	scriptDir := filepath.Join(projectDir, "workspace", "2d", "scripts")
	if err := os.MkdirAll(scriptDir, 0o755); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not save script")
		return
	}
	extension := ".lua"
	if request.Language == "python" {
		extension = ".py"
	}
	if err := os.WriteFile(filepath.Join(scriptDir, "main"+extension), []byte(request.Code), 0o644); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not save script")
		return
	}
	if err := writeModelProject(filepath.Join(projectDir, "workspace", "2d", "model.json"), project); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Could not save model changes")
		return
	}
	writeJSONResponse(w, http.StatusOK, project)
}

func readModelProject(path string) (modelProject, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return modelProject{Parts: []modelPart{}}, nil
	}
	if err != nil {
		return modelProject{}, err
	}
	var project modelProject
	if err := json.Unmarshal(data, &project); err != nil {
		return modelProject{}, err
	}
	if project.Parts == nil {
		project.Parts = []modelPart{}
	}
	return project, nil
}

func writeModelProject(path string, project modelProject) error {
	data, err := json.MarshalIndent(project, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func runSafeScript(code string, project *modelProject) error {
	lines := strings.Split(code, "\n")
	if len(lines) > 200 {
		return fmt.Errorf("script is limited to 200 lines")
	}
	for lineNumber, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "--") {
			continue
		}
		match := safeScriptCall.FindStringSubmatch(line)
		if match == nil {
			return fmt.Errorf("line %d: only rotate_all, flame, color_part, and shadow_part commands are allowed", lineNumber+1)
		}
		args := strings.Split(match[2], ",")
		for i := range args {
			args[i] = strings.TrimSpace(args[i])
		}
		switch match[1] {
		case "rotate_all":
			if len(args) != 1 {
				return fmt.Errorf("line %d: rotate_all expects one angle", lineNumber+1)
			}
			degrees, err := strconv.Atoi(args[0])
			if err != nil || degrees < -360 || degrees > 360 {
				return fmt.Errorf("line %d: rotation must be between -360 and 360 degrees", lineNumber+1)
			}
			for i := range project.Parts {
				project.Parts[i].Rotation = (project.Parts[i].Rotation + degrees) % 360
			}
			project.Animation.Rotate = degrees != 0
		case "flame":
			if len(args) != 2 || len(project.Parts) >= 300 {
				return fmt.Errorf("line %d: flame expects an x and y grid position", lineNumber+1)
			}
			x, xErr := strconv.Atoi(args[0])
			y, yErr := strconv.Atoi(args[1])
			if xErr != nil || yErr != nil || x < 0 || x > 29 || y < 0 || y > 19 {
				return fmt.Errorf("line %d: flame position must be within the model grid", lineNumber+1)
			}
			project.Parts = append(project.Parts, modelPart{Type: "flame", X: x, Y: y, Color: "#ff762e", Scale: 1, Hardness: 50})
			project.Animation.Flames = true
		case "color_part":
			if len(args) != 2 {
				return fmt.Errorf("line %d: color_part expects an index and hex color", lineNumber+1)
			}
			index, err := strconv.Atoi(args[0])
			color := strings.Trim(args[1], `"'`)
			if err != nil || index < 0 || index >= len(project.Parts) || !safeHexColor.MatchString(color) {
				return fmt.Errorf("line %d: invalid part index or color", lineNumber+1)
			}
			project.Parts[index].Color = strings.ToLower(color)
		case "shadow_part":
			if len(args) != 2 {
				return fmt.Errorf("line %d: shadow_part expects an index and true/false", lineNumber+1)
			}
			index, err := strconv.Atoi(args[0])
			shadow, boolErr := strconv.ParseBool(strings.ToLower(args[1]))
			if err != nil || boolErr != nil || index < 0 || index >= len(project.Parts) {
				return fmt.Errorf("line %d: invalid part index or shadow value", lineNumber+1)
			}
			project.Parts[index].Shadow = shadow
		}
	}
	return nil
}
