# Milestone 1 review

**1a complete.** The CLI baseline was captured on Ubuntu. **1b complete on Ubuntu.** The developer confirmed the Ubuntu manual checks passed. Native macOS verification is deferred and does not block Linux development.

The CLI reference is revision `79d661d`. Keep these behaviours visible during the entry point move in milestone 2. Milestone 7 intentionally changes them.

## Migration notes

`video concat` takes exactly one directory. The scan is non-recursive and follows the lexical order from Go's `os.ReadDir`, so part 10 precedes part 2. Hidden files and directories are skipped. AVI, MP4, M4V, MKV and WMV match case-insensitively. The list contains single-quoted basenames without apostrophe escaping.

| Flag | Default in the input directory | Existing destination |
| --- | --- | --- |
| `--concatfile` | `concat.txt` | Truncated before FFmpeg runs and retained afterwards |
| `--output` | `output.mp4` | FFmpeg receives `-y` and writes directly to the destination |
| `--movieinfofile` | `empty-movie_info.json` | Rewritten after successful conversion |

**Rerun hazard** — An existing output MP4 also qualifies as a source. The scan includes it even when it has metadata. Never use a real movie directory for overwrite checks. There is no directory lock, backup or rollback. The scan discards the directory read error. Write and conversion failures can panic and leave files behind.

Every conversion requests libx264 at CRF 18 with the fast preset, yuv420p, AAC at 192 kb/s and faststart. FFmpeg selects streams automatically. The CLI does not probe the result. Metadata uses year 2009, length 180, empty title, director and plot, and one empty string in each of writer, genres and cast.

## Reproduce the CLI capture

Run from the repository root with the original entry point. Use a new directory each time. The two parts have different pictures and tones so the join is easy to review.

```sh
set -eu
mkdir -p build
work=$(mktemp -d "$PWD/build/baseline.XXXXXXXX")
go build -o "$work/ular" .
"$work/ular" help
"$work/ular" video --help
"$work/ular" video concat --help
for tone in 440 880; do
  color=blue
  if [ "$tone" = 880 ]; then color=green; fi
  ffmpeg -v error -f lavfi -i "color=$color:s=320x180:r=25:d=1" \
    -f lavfi -i "sine=frequency=$tone:duration=1" \
    -c:v mpeg4 -c:a pcm_s16le "$work/$tone.mkv"
done
printf 'old list\n' > "$work/concat.txt"
printf '{}\n' > "$work/empty-movie_info.json"
"$work/ular" video concat "$work"
cat "$work/concat.txt" "$work/empty-movie_info.json"
ffprobe -v error -show_entries format=format_name,duration:stream=codec_name,width,height,pix_fmt,nb_frames -of json "$work/output.mp4"
```

## Desktop acceptance procedure

Use a native session on each host. Record the OS, architecture, Go and Wails versions, Node 25, compiler and native WebView development packages. Record the resolved FFmpeg and FFprobe paths and versions and check FFmpeg's encoder list for both libx264 and aac.

1. Build the React and TypeScript frontend from a top-level frontend directory. Embed the result through a Go package next to the generated assets. Launch the binary away from the build directory to detect filesystem dependencies.
2. Compare the dependency report from a terminal with the same binary opened from Finder or the Ubuntu application launcher. Record missing tools separately for each launch method.
3. Select a file and a directory, dismiss both dialogs and drop two directories together. Confirm that Go receives both paths and the window displays the response.
4. Start a decode, cancel and restart. During work, decline closing once and verify work continues. Confirm closing and verify cleanup finishes before exit.
5. Build the root CLI without frontend assets or bindings. Verify the CLI dependency graph excludes Wails.

## Ubuntu results

Ubuntu 26.04.1 LTS, x86-64, Go 1.27.1 (CLI module minimum 1.25.5), GCC present. Both `/usr/bin/ffmpeg` and `/usr/bin/ffprobe` report 8.0.1-3ubuntu2. The encoder list includes libx264 and aac.

The offline root build and all three help commands succeeded before installing frontend packages. The capture above replaced both placeholder files and listed 440.mkv before 880.mkv. FFprobe reported an MP4-family container, duration 2.000000 seconds, 50 H.264 frames at 320×180 yuv420p and 88 AAC frames.

### Captured help in command order

```text
A longer description that spans multiple lines and likely contains
examples and usage of using your application. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.

Usage:
  UlarCli [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
  video       Concatenate and transform videos

Flags:
  -h, --help[=true|false]     help for UlarCli
  -t, --toggle[=true|false]   Help message for toggle

Use "UlarCli [command] --help" for more information about a command.
Concatenate and transform videos

Usage:
  UlarCli video [command]

Available Commands:
  concat      Reads a direcory of splitted video files and concatenate them in a file

Flags:
  -h, --help[=true|false]   help for video

Use "UlarCli video [command] --help" for more information about a command.
Reads a direcory of splitted video files and concatenate them in a file

Usage:
  UlarCli video concat [DIR] [flags]

Flags:
      --concatfile string      Name of the concat file (default "concat.txt")
  -h, --help[=true|false]      help for concat
      --movieinfofile string   Name of the Movie Info File (default "empty-movie_info.json")
      --output string          Name of the outpit video file (default "output.mp4")
```

### Rerun result

Repeating the default command on the disposable directory appended `output.mp4` to the two MKV entries in the regenerated list. FFmpeg logged `moov atom not found` and a demuxing error. The CLI still exited 0. The MP4 SHA-256 happened to match the first run. Exit status alone missed the error.

## Isolated desktop experiment

The nested module at [experiments/desktop](../experiments/desktop) is disposable. It keeps the production module unchanged while evaluating Wails v3.1.0, which declares Go 1.26.0. The root CLI dependency graph contained no Wails packages. The Wails 3.1.0 generator detected one service and five methods. React imports the generated TypeScript module under `frontend/bindings` and uses @wailsio/runtime 3.1.0. Strict type checking, native Ubuntu build and macOS arm64 cross-compilation passed. The Ubuntu window loaded the embedded bundle, resolved the media tools, started decoding the local AVI and cancelled it through the generated bindings. Manual picker and drop verification preceded the binding change.

The generated module is included so the first frontend build works before Go embeds its output. After changing the Go service, regenerate from `experiments/desktop` with the frontend already built. The first command requires approved registry access if the generator is uncached. Skip it when the matching local binary exists.

```sh
GOBIN="$PWD/bin" go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
bin/wails3 generate bindings -ts -clean=false -noevents -noindex ./cmd/desktop
nvm use 25
(cd frontend && npm run build)
go build -o bin/probe ./cmd/desktop
```

The default shell used Node 20.18.0. Switching through NVM to 25.9.0 (npm 11.12.1) before installation worked. React 19.3.1, TypeScript 7.0.2 strict checking and Vite 8.4.4 built successfully. The frontend Go package embeds Vite's dist directory for import by cmd/desktop.

From the repository root on a host with native dependencies installed, run the following with registry access approved.

```sh
cd experiments/desktop
nvm use 25
(cd frontend && npm ci && npm run build)
go build -o bin/probe ./cmd/desktop
./bin/probe
```

### Ubuntu native verification

After installation of the development libraries, pkg-config found GTK 4.22.4, WebKitGTK 2.52.6, GLib, GObject and GIO Unix 2.88.0 and libsoup 3.6.6. The native build succeeded with Wails X11 deprecation warnings. No shell restart was necessary.

From the repository root, launch the built application with an optional file or directory argument to start decoding immediately.

```sh
experiments/desktop/bin/probe --decode "$PWD/build/desktop-samples/Sample.avi"
```

The example requires a local sample copy. Without arguments, select or drop files or directories and press **Start decode**. All selected paths appear in the window. Only the first selection is processed. A directory resolves to its first visible supported regular file in lexical order. The probe reads up to 30 seconds in real time, decodes video and optional audio to FFmpeg's null output and writes no media. It skips symbolic links during directory discovery. This experiment does not implement the production queue.

| Check | Ubuntu result |
| --- | --- |
| Native shell launch outside the experiment directory | Embedded React assets loaded. React invoked Go and displayed controls. |
| File input | A local copy of a 183.168-second 1280×720 MPEG-4/MP3 AVI completed the 30-second decode. |
| GIO desktop entry with a directory argument | Decode started. Both launches reported /usr/bin/ffmpeg and /usr/bin/ffprobe with libx264 and aac. GIO inherited the calling environment. |
| Direct Ubuntu application-menu launch | The developer launched Ular Feasibility via Super. The window showed Ready, `/usr/bin/ffmpeg`, `/usr/bin/ffprobe`, libx264 and AAC available, matching the shell. The temporary launcher was removed after verification. |
| Cancel and restart | Activated the window controls through AT-SPI. Go reported cancellation and started another decode. |
| Close while busy | Keep running preserved the job. Confirming a second close cancelled FFmpeg and the probe exited 0 after waiting for the child. |
| Native dialogs and drag and drop | Passed in developer manual verification, including the file and folder pickers and multiple-directory drop. |

The Ubuntu feasibility checks passed. macOS hardware was unavailable.

From the experiment directory, `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -tags purego -o bin/probe-mac ./cmd/desktop` succeeded on Ubuntu using Go 1.27.1. The Mach-O arm64 executable contained both the generated JavaScript filename and the React window heading. This verifies asset inclusion. Native macOS build prerequisites and execution still need a Mac.
