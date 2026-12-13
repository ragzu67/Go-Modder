package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitAndBuild(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "my-mod")
	var stdout, stderr bytes.Buffer

	err := run([]string{
		"init", "My Mod",
		"--game", "Example Game",
		"--author", "Test Author",
		"--version", "2.1.0",
		"--description", "A test mod",
		"--workspace", "3d",
		"--output", project,
	}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("init failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(project, "mod.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest ModManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.ID != "my-mod" || manifest.Name != "My Mod" {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
	if manifest.Workspace != "3d" {
		t.Fatalf("unexpected workspace: %q", manifest.Workspace)
	}
	if _, err := os.Stat(filepath.Join(project, "workspace", "3d", "models")); err != nil {
		t.Fatalf("3D workspace was not created: %v", err)
	}

	archive := filepath.Join(root, "my-mod.zip")
	stdout.Reset()
	if err := run([]string{"build", "--dir", project, "--output", archive}, &stdout, &stderr); err != nil {
		t.Fatalf("build failed: %v", err)
	}
	if _, err := os.Stat(archive); err != nil {
		t.Fatalf("archive was not created: %v", err)
	}
	if !strings.Contains(stdout.String(), "Built") {
		t.Fatalf("unexpected output: %s", stdout.String())
	}
}

func TestInitRequiresGame(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"init", "Test Mod"}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "--game") {
		t.Fatalf("expected missing game error, got %v", err)
	}
}

func TestVersionCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"version"}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.TrimSpace(stdout.String()), "Go-Modder v1.0.1 - Early Access"; got != want {
		t.Fatalf("version output = %q, want %q", got, want)
	}
}
