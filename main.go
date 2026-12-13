package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stdout)
		return nil
	}

	switch args[0] {
	case "init":
		return initCommand(args[1:], stdout)
	case "build":
		return buildCommand(args[1:], stdout)
	case "serve":
		return serveCommand(args[1:], stdout)
	case "version":
		fmt.Fprintf(stdout, "Go-Modder v%s - %s\n", appVersion, appReleaseStage)
		return nil
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		printUsage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Go-Modder creates portable mod project templates.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  go run . init <name> [options]")
	fmt.Fprintln(w, "  go run . build [options]")
	fmt.Fprintln(w, "  go run . serve [options]")
	fmt.Fprintln(w, "  go run . version")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Init options:")
	fmt.Fprintln(w, "  --game <name>          Target game")
	fmt.Fprintln(w, "  --author <name>        Mod author")
	fmt.Fprintln(w, "  --version <version>    Initial version (default 1.0.0)")
	fmt.Fprintln(w, "  --description <text>   Short mod description")
	fmt.Fprintln(w, "  --workspace <2d|3d>    Workspace type (default 2d)")
	fmt.Fprintln(w, "  --output <directory>   Output directory (default ./<mod-name>)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Build options:")
	fmt.Fprintln(w, "  --dir <directory>      Mod project directory (default .)")
	fmt.Fprintln(w, "  --output <zip-file>    Output archive (default <mod-id>-<version>.zip)")
}
