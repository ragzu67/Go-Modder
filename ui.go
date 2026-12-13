package main

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
)

//go:embed icon.svg
var appIcon []byte

//go:embed web/*
var webFiles embed.FS

func serveCommand(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	addr := flags.String("addr", "127.0.0.1:8080", "Local address")
	if err := flags.Parse(args); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Go-Modder UI running at http://%s\n", *addr)
	server := &http.Server{
		Addr:    *addr,
		Handler: newUIHandler(),
	}
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("start UI server: %w", err)
	}
	return nil
}

func newUIHandler() http.Handler {
	mux := http.NewServeMux()
	web, err := fs.Sub(webFiles, "web")
	if err != nil {
		panic(err)
	}
	mux.HandleFunc("/icon.svg", iconHandler)
	mux.Handle("/", http.FileServer(http.FS(web)))
	mux.HandleFunc("/api/create", createProjectHandler)
	mux.HandleFunc("/api/build", buildProjectHandler)
	mux.HandleFunc("/api/model/save", saveModelHandler)
	mux.HandleFunc("/api/texture/import", importTextureHandler)
	mux.HandleFunc("/api/texture/file", textureFileHandler)
	mux.HandleFunc("/api/script/run", runScriptHandler)
	mux.HandleFunc("/api/assistant/status", assistantStatusHandler)
	mux.HandleFunc("/api/assistant", assistantHandler)
	mux.HandleFunc("/api/blender/import", importBlenderModelHandler)
	return mux
}

func iconHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(appIcon)
}
