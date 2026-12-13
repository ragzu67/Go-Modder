package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func buildCommand(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	dir := flags.String("dir", ".", "Mod project directory")
	output := flags.String("output", "", "Output archive")
	if err := flags.Parse(args); err != nil {
		return err
	}

	manifestPath := filepath.Join(*dir, "mod.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("read manifest: %w", err)
	}
	var manifest ModManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("parse manifest: %w", err)
	}
	if strings.TrimSpace(manifest.ID) == "" || strings.TrimSpace(manifest.Name) == "" {
		return errors.New("manifest must contain id and name")
	}

	archivePath := strings.TrimSpace(*output)
	if archivePath == "" {
		archivePath = fmt.Sprintf("%s-%s.zip", manifest.ID, manifest.Version)
	}
	archivePath = filepath.Clean(archivePath)
	if err := os.MkdirAll(filepath.Dir(archivePath), 0o755); err != nil {
		return fmt.Errorf("create archive directory: %w", err)
	}

	archive, err := os.Create(archivePath)
	if err != nil {
		return fmt.Errorf("create archive: %w", err)
	}
	zipWriter := zip.NewWriter(archive)
	cleanup := func(err error) error {
		_ = zipWriter.Close()
		_ = archive.Close()
		_ = os.Remove(archivePath)
		return err
	}

	err = filepath.Walk(*dir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			name := info.Name()
			if path != filepath.Clean(*dir) && strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		fullArchivePath, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		fullOutputPath, err := filepath.Abs(archivePath)
		if err != nil {
			return err
		}
		if fullArchivePath == fullOutputPath {
			return nil
		}

		relative, err := filepath.Rel(*dir, path)
		if err != nil {
			return err
		}
		if strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return nil
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(relative)
		header.Method = zip.Deflate
		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(writer, file)
		closeErr := file.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if err != nil {
		return cleanup(fmt.Errorf("archive project: %w", err))
	}
	if err := zipWriter.Close(); err != nil {
		_ = archive.Close()
		_ = os.Remove(archivePath)
		return fmt.Errorf("finish archive: %w", err)
	}
	if err := archive.Close(); err != nil {
		_ = os.Remove(archivePath)
		return fmt.Errorf("close archive: %w", err)
	}

	fmt.Fprintf(stdout, "Built %s\n", archivePath)
	return nil
}
