package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func initCommand(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	name := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		name = args[0]
		args = args[1:]
	}

	game := flags.String("game", "", "Target game")
	author := flags.String("author", "", "Mod author")
	version := flags.String("version", "1.0.0", "Initial version")
	description := flags.String("description", "", "Short mod description")
	workspace := flags.String("workspace", "2d", "Workspace type")
	output := flags.String("output", "", "Output directory")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if name == "" {
		name = strings.TrimSpace(flags.Arg(0))
	}
	if name == "" {
		return errors.New("mod name is required")
	}
	if strings.TrimSpace(*game) == "" {
		return errors.New("--game is required")
	}
	workspaceType := strings.ToLower(strings.TrimSpace(*workspace))
	if workspaceType != "2d" && workspaceType != "3d" {
		return errors.New("--workspace must be either 2d or 3d")
	}

	id := slugify(name)
	if id == "" {
		return errors.New("mod name must contain letters or numbers")
	}
	dest := strings.TrimSpace(*output)
	if dest == "" {
		dest = id
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	manifest := ModManifest{
		ID:          id,
		Name:        name,
		Game:        *game,
		Author:      *author,
		Version:     *version,
		Description: *description,
		Workspace:   workspaceType,
	}
	if err := writeJSON(filepath.Join(dest, "mod.json"), manifest); err != nil {
		return err
	}

	files := map[string]string{
		"README.md": fmt.Sprintf("# %s\n\n%s\n\n- Game: %s\n- Author: %s\n- Version: %s\n- Workspace: %s\n\nPlace the files your mod adds or replaces in this project directory, then run:\n\n```\ngo run . build\n```\n", name, *description, *game, *author, *version, workspaceType),
	}
	if workspaceType == "2d" {
		files["workspace/2d/sprites/example.txt"] = "Add 2D sprites or textures here.\n"
		files["workspace/2d/tiles/example.txt"] = "Add 2D tiles here.\n"
	} else {
		files["workspace/3d/models/example.txt"] = "Add 3D models here.\n"
		files["workspace/3d/textures/example.txt"] = "Add 3D textures here.\n"
	}
	for path, content := range files {
		fullPath := filepath.Join(dest, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			return fmt.Errorf("create directory: %w", err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	fmt.Fprintf(stdout, "Created mod project %q at %s\n", name, dest)
	return nil
}
