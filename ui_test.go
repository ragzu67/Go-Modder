package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUICreateAndBuild(t *testing.T) {
	root := t.TempDir()
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(originalDir)
	})

	handler := newUIHandler()
	icon := httptest.NewRecorder()
	handler.ServeHTTP(icon, httptest.NewRequest(http.MethodGet, "/icon.svg", nil))
	if icon.Code != http.StatusOK || icon.Header().Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("icon request failed: %d %s", icon.Code, icon.Header().Get("Content-Type"))
	}
	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Code != http.StatusOK ||
		!bytes.Contains(page.Body.Bytes(), []byte("Go-Modder Studio")) ||
		!bytes.Contains(page.Body.Bytes(), []byte("v1.0.1 - Early Access")) ||
		!bytes.Contains(page.Body.Bytes(), []byte(`id="undo-model"`)) ||
		!bytes.Contains(page.Body.Bytes(), []byte(`id="sound-effects"`)) {
		t.Fatalf("unexpected UI response: %d", page.Code)
	}

	createBody := `{"name":"UI Mod","game":"Example","author":"Tester","version":"1.0.0","description":"Test","workspace":"2d"}`
	createRequest := httptest.NewRequest(http.MethodPost, "/api/create", strings.NewReader(createBody))
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, createRequest)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("create failed: %d %s", createResponse.Code, createResponse.Body.String())
	}
	var createdProject map[string]string
	if err := json.Unmarshal(createResponse.Body.Bytes(), &createdProject); err != nil {
		t.Fatal(err)
	}
	if createdProject["name"] != "UI Mod" || createdProject["game"] != "Example" {
		t.Fatalf("project details were not preserved: %+v", createdProject)
	}

	buildRequest := httptest.NewRequest(http.MethodPost, "/api/build", strings.NewReader(`{"directory":"mods/ui-mod"}`))
	buildResponse := httptest.NewRecorder()
	handler.ServeHTTP(buildResponse, buildRequest)
	if buildResponse.Code != http.StatusOK {
		t.Fatalf("build failed: %d %s", buildResponse.Code, buildResponse.Body.String())
	}
	if buildResponse.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("unexpected content type: %s", buildResponse.Header().Get("Content-Type"))
	}

	modelBody := `{"id":"ui-mod","parts":[{"type":"square","x":2,"y":3,"color":"#77e6b2","scale":2,"rotation":45,"hardness":80,"anchored":true}]}`
	modelRequest := httptest.NewRequest(http.MethodPost, "/api/model/save", strings.NewReader(modelBody))
	modelResponse := httptest.NewRecorder()
	handler.ServeHTTP(modelResponse, modelRequest)
	if modelResponse.Code != http.StatusOK {
		t.Fatalf("model save failed: %d %s", modelResponse.Code, modelResponse.Body.String())
	}
	savedModel, err := os.ReadFile(filepath.Join(root, "mods", "ui-mod", "workspace", "2d", "model.json"))
	if err != nil {
		t.Fatalf("saved model not found: %v", err)
	}
	var savedProject modelProject
	if err := json.Unmarshal(savedModel, &savedProject); err != nil {
		t.Fatal(err)
	}
	if len(savedProject.Parts) != 1 || savedProject.Parts[0].Scale != 2 || savedProject.Parts[0].Hardness != 80 || !savedProject.Parts[0].Anchored {
		t.Fatalf("saved model has unexpected content: %s", savedModel)
	}
}

func TestUIBlenderModelImport(t *testing.T) {
	root := t.TempDir()
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(originalDir)
	})

	handler := newUIHandler()
	createBody := `{"name":"Blender Mod","game":"Example","workspace":"3d"}`
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, httptest.NewRequest(http.MethodPost, "/api/create", strings.NewReader(createBody)))
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("project create failed: %d %s", createResponse.Code, createResponse.Body.String())
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("id", "blender-mod"); err != nil {
		t.Fatal(err)
	}
	modelFile, err := writer.CreateFormFile("model", "My Blender Model.obj")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := modelFile.Write([]byte("o test-model\n")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/blender/import", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("model import failed: %d %s", response.Code, response.Body.String())
	}
	importedModel, err := os.ReadFile(filepath.Join(root, "mods", "blender-mod", "workspace", "3d", "models", "my-blender-model.obj"))
	if err != nil {
		t.Fatalf("imported model not found: %v", err)
	}
	if string(importedModel) != "o test-model\n" {
		t.Fatalf("unexpected model content: %q", importedModel)
	}
}

func TestUIScriptSandboxAndTextureImport(t *testing.T) {
	root := t.TempDir()
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(originalDir)
	})

	handler := newUIHandler()
	createBody := `{"name":"Art Mod","game":"Example","workspace":"2d"}`
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, httptest.NewRequest(http.MethodPost, "/api/create", strings.NewReader(createBody)))
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("project create failed: %d %s", createResponse.Code, createResponse.Body.String())
	}

	var upload bytes.Buffer
	writer := multipart.NewWriter(&upload)
	_ = writer.WriteField("id", "art-mod")
	texture, err := writer.CreateFormFile("image", "Tiny Texture.PNG")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = texture.Write([]byte("test image"))
	_ = writer.Close()
	textureRequest := httptest.NewRequest(http.MethodPost, "/api/texture/import", &upload)
	textureRequest.Header.Set("Content-Type", writer.FormDataContentType())
	textureResponse := httptest.NewRecorder()
	handler.ServeHTTP(textureResponse, textureRequest)
	if textureResponse.Code != http.StatusCreated {
		t.Fatalf("texture import failed: %d %s", textureResponse.Code, textureResponse.Body.String())
	}
	if _, err := os.Stat(filepath.Join(root, "mods", "art-mod", "workspace", "2d", "textures", "tiny-texture.png")); err != nil {
		t.Fatalf("texture was not saved: %v", err)
	}

	modelBody := `{"id":"art-mod","parts":[{"type":"square","x":1,"y":1,"color":"#77e6b2","image":"tiny-texture.png"}]}`
	modelResponse := httptest.NewRecorder()
	handler.ServeHTTP(modelResponse, httptest.NewRequest(http.MethodPost, "/api/model/save", strings.NewReader(modelBody)))
	if modelResponse.Code != http.StatusOK {
		t.Fatalf("model save failed: %d %s", modelResponse.Code, modelResponse.Body.String())
	}

	scriptBody := `{"id":"art-mod","language":"python","code":"rotate_all(90)\ncolor_part(0, \"#00ff88\")\nshadow_part(0, True)\nflame(8, 8)"}`
	scriptResponse := httptest.NewRecorder()
	handler.ServeHTTP(scriptResponse, httptest.NewRequest(http.MethodPost, "/api/script/run", strings.NewReader(scriptBody)))
	if scriptResponse.Code != http.StatusOK {
		t.Fatalf("script failed: %d %s", scriptResponse.Code, scriptResponse.Body.String())
	}
	var project modelProject
	if err := json.Unmarshal(scriptResponse.Body.Bytes(), &project); err != nil {
		t.Fatal(err)
	}
	if len(project.Parts) != 2 || !project.Animation.Rotate || project.Parts[0].Color != "#00ff88" || !project.Parts[0].Shadow {
		t.Fatalf("script did not update model as expected: %+v", project)
	}

	luaBody := `{"id":"art-mod","language":"lua","code":"rotate_all(-45)"}`
	luaResponse := httptest.NewRecorder()
	handler.ServeHTTP(luaResponse, httptest.NewRequest(http.MethodPost, "/api/script/run", strings.NewReader(luaBody)))
	if luaResponse.Code != http.StatusOK {
		t.Fatalf("Lua script failed: %d %s", luaResponse.Code, luaResponse.Body.String())
	}
	if _, err := os.Stat(filepath.Join(root, "mods", "art-mod", "workspace", "2d", "scripts", "main.lua")); err != nil {
		t.Fatalf("Lua script was not saved: %v", err)
	}

	unsafeScript := `{"id":"art-mod","language":"python","code":"open(\"file.txt\", \"w\")"}`
	unsafeResponse := httptest.NewRecorder()
	handler.ServeHTTP(unsafeResponse, httptest.NewRequest(http.MethodPost, "/api/script/run", strings.NewReader(unsafeScript)))
	if unsafeResponse.Code != http.StatusBadRequest {
		t.Fatalf("expected unsupported code to be rejected, got %d", unsafeResponse.Code)
	}
}

func TestAssistantHandlerUsesConfiguredProvider(t *testing.T) {
	t.Setenv("GO_MODDER_AI_API_KEY", "")
	handler := newUIHandler()
	unconfigured := httptest.NewRecorder()
	handler.ServeHTTP(unconfigured, httptest.NewRequest(http.MethodPost, "/api/assistant", strings.NewReader(`{"messages":[{"role":"user","content":"Hi"}]}`)))
	if unconfigured.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected an unconfigured assistant response, got %d", unconfigured.Code)
	}

	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected provider path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-secret" {
			t.Errorf("provider authorization header missing")
		}
		var payload struct {
			Model    string             `json:"model"`
			Messages []assistantMessage `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("invalid provider request: %v", err)
		}
		if payload.Model != "test-model" || len(payload.Messages) != 2 || payload.Messages[1].Content != "Help me mod a game" {
			t.Errorf("unexpected provider payload: %+v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"Try adding a sprite."}}]}`))
	}))
	defer provider.Close()

	t.Setenv("GO_MODDER_AI_API_KEY", "test-secret")
	t.Setenv("GO_MODDER_AI_MODEL", "test-model")
	t.Setenv("GO_MODDER_AI_BASE_URL", provider.URL+"/v1")
	requestBody := `{"messages":[{"role":"user","content":"Help me mod a game"}]}`
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/assistant", strings.NewReader(requestBody)))
	if response.Code != http.StatusOK {
		t.Fatalf("assistant request failed: %d %s", response.Code, response.Body.String())
	}
	var reply map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if reply["reply"] != "Try adding a sprite." {
		t.Fatalf("unexpected assistant reply: %+v", reply)
	}
}
