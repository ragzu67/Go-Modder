# Go-Modder Usage

**Go-Modder v1.0.1 - Early Access** (work in progress)

## Requirements

- Go 1.21 or newer

## Download the app

Download the archive for your operating system from the [Go-Modder v1.0.1 release](https://github.com/ragzu67/Go-Modder/releases/tag/v1.0.1), extract it, and run the included executable:

- Windows: run `go-modder.exe serve` in PowerShell or Command Prompt
- macOS/Linux: run `./go-modder serve` in a terminal

Then open `http://127.0.0.1:8080` in your browser. The app runs locally. To use its AI assistant, configure `GO_MODDER_AI_API_KEY` before starting it.

## Android companion APK

The Android app is a mobile client for Go-Modder running on your computer; it does not run the Go server on the phone.

1. On your computer, start Go-Modder so other devices on your trusted Wi-Fi can reach it: `go-modder serve --addr 0.0.0.0:8080`.
2. Find your computer's local network IP address and allow port `8080` through its firewall on your private network.
3. Install and open the APK. Enter `http://<computer-local-IP>:8080`; connect the phone and computer to the same Wi-Fi.

For example, use `http://192.168.1.10:8080`. Do not expose this development server to the public internet.

To get the APK, open the [Build Android APK workflow](https://github.com/ragzu67/Go-Modder/actions/workflows/android-apk.yml), run **Build Android APK**, then download the `go-modder-android-debug` artifact from the completed run and extract `app-debug.apk`. The debug APK is intended for testing, not Play Store distribution.

## Create a mod project

```bash
go run . init "My Mod" \
  --game "My Game" \
  --author "Your Name" \
  --description "Changes my game" \
  --workspace 2d
```

This creates a directory named `my-mod` containing:

- `mod.json`: the mod's ID, name, game, author, version, and description
- `README.md`: a description of the generated project
- `workspace/2d/`: starter folders for 2D sprites and tiles, or `workspace/3d/`: starter folders for 3D models and textures

The UI includes game choices for Spaceflight Simulator, Kerbal Space Program, and Minecraft, plus a custom game field. These choices label the project; game-specific formats and compatibility still depend on the target game's modding support.

### Init options

| Option | Description |
| --- | --- |
| `--game` | Target game name. Required. |
| `--author` | Name of the mod author. |
| `--version` | Mod version. Defaults to `1.0.0`. |
| `--description` | Short description of the mod. |
| `--workspace` | Workspace type: `2d` or `3d`. Defaults to `2d`. |
| `--output` | Output directory. Defaults to `./<mod-id>`. |

## Add mod files

Put the files or folders that make up the mod inside the generated project directory. Keep `mod.json` at the project root.

The structure can be adapted for the target game. For example:

```text
my-mod/
├── mod.json
├── README.md
└── workspace/
    └── 2d/
        ├── sprites/
        └── tiles/
```

## Build a ZIP package

Build the current project by running:

```bash
go run . build
```

The generated archive defaults to `<mod-id>-<version>.zip`.

To build a project from another directory:

```bash
go run . build --dir ./my-mod --output ./my-mod.zip
```

### Build options

| Option | Description |
| --- | --- |
| `--dir` | Mod project directory. Defaults to the current directory. |
| `--output` | ZIP archive path. Defaults to `<mod-id>-<version>.zip`. |

## Open the UI

Start the local browser interface:

```bash
go run . serve
```

Then open `http://127.0.0.1:8080`. The UI can create 2D or 3D projects and download built ZIP archives.

To use another address:

```bash
go run . serve --addr 127.0.0.1:3000
```

### Build a 2D model

Create a 2D workspace, choose a piece, then tap or click the grid to place it. Drag pieces to move them between snapped grid positions. Save the model or build the project ZIP; the model is stored as `workspace/2d/model.json`.

New 2D projects load an example crate made from editable pieces. Select a piece to move it, resize it, rotate it, change its color, hardness (1-100), shadow, or texture, and choose whether it is anchored in playtest. Use **Playtest model** for a simple gravity, floor, and part-collision preview; harder parts bounce more. The editor can also preview rotating models and animated flames. Textures are stored in `workspace/2d/textures/`.

Use **Undo** and **Redo** or Ctrl/Cmd+Z and Ctrl/Cmd+Y to travel through up to 100 model edits. Sound effects are enabled by default and can be muted from the editor; they are synthesized locally in the browser.

The app icon is served at `/icon.svg`.

### Write Lua or Python animation scripts

The editor can save a script as `workspace/2d/scripts/main.lua` or `main.py`. The runner is deliberately restricted to safe model commands; it does not run general-purpose Lua or Python and cannot access files, the network, or the rest of the computer.

Supported commands (one per line):

```python
rotate_all(90)
flame(8, 8)
color_part(0, "#ff762e")
shadow_part(0, True)
```

The same command syntax works in the Lua editor. `color_part` and `shadow_part` use a zero-based piece index. Scripts and their model changes are included in the project ZIP.

### Use models from Blender

For a 3D workspace, export a model from Blender as `.obj` or `.glb` and import it in Go-Modder Studio. Imported files are stored under `workspace/3d/models/` and included in the downloaded mod ZIP.

## Configure the AI assistant

The browser UI's assistant uses an OpenAI-compatible chat-completions API. Configure the key in the environment before starting Go-Modder; the key stays on the server and is not sent to the browser:

```bash
export GO_MODDER_AI_API_KEY="your-api-key"
go run . serve
```

Optional settings:

| Environment variable | Purpose | Default |
| --- | --- | --- |
| `GO_MODDER_AI_MODEL` | Model name sent to the provider | `gpt-4o-mini` |
| `GO_MODDER_AI_BASE_URL` | OpenAI-compatible API base URL | `https://api.openai.com/v1` |

Only chat messages are sent to the provider; project files are not included. The assistant answers questions and suggests code, but does not edit project files.
