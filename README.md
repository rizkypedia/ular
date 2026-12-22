# Ular

Ular joins split movies and converts individual videos to H.264 MP4 with AAC audio when present. The command-line tool and desktop app process files locally and save movies and JSON metadata beside the originals.

**Why Ular?** This project started as my first attempt at building a command-line tool with Cobra, a Go library for creating CLIs. I named it *Ular*, the Indonesian word for “snake,” as a nod to Cobra. The name stuck when I added the desktop app.

| What you want to do | CLI | Desktop |
| --- | --- | --- |
| Join parts of one movie | `ular video concat ./Movie` | **Concatenate** |
| Convert independent videos | `ular video convert ./Videos` | **Convert** |
| Process several movie folders | `ular video concat ./Movies --batch` | **Concatenate** → **Batch jobs** |

Supported inputs are AVI, WMV, M4V, MP4, MKV, RMVB, MPEG and ASF. Extensions are case-insensitive.

## Platform support

| Platform | CLI | Desktop |
| --- | --- | --- |
| Ubuntu 26.04 (amd64) | ✅ Verified | ✅ Verified |
| Other Linux distributions | 🟡 Untested | 🟡 Untested |
| macOS 27.3 (Apple silicon, arm64) | ✅ Verified | ✅ Verified |
| Windows | ⚪ Unsupported | ⚪ Unsupported |

Other Linux distributions may work with the dependencies listed below.

## Prerequisites

Both apps need **FFmpeg and FFprobe** on the application's `PATH`. FFmpeg must include the `libx264` and `aac` encoders. You also need read access to the inputs and enough space and write access in each source folder to stage the output.

| Component | CLI | Desktop |
| --- | --- | --- |
| Run a compiled binary | FFmpeg and FFprobe | FFmpeg, FFprobe and the native WebView runtime |
| Build from source | Go 1.26 or newer | Go 1.26 or newer, Make, Node.js 25, npm and the native development tools below |

The CLI runs without GTK or WebKit. Ular Desktop uses the following native libraries.

- **Ubuntu Desktop** — Ular Desktop requires GTK 4 and WebKitGTK 6.0 at runtime. To build it from source, install `build-essential`, `pkg-config`, `libgtk-4-dev` and `libwebkitgtk-6.0-dev`.
- **macOS** — Ular Desktop uses the built-in WebKit framework (`WKWebView`). No GTK or separate WebKit installation is required. To build from source, install the Xcode Command Line Tools with `xcode-select --install`.

For either app, install the `ffmpeg` package on Ubuntu or run `brew install ffmpeg` on macOS if you use Homebrew.

Check the media tools before processing. The last command should list both encoders.

```sh
ffmpeg -version
ffprobe -version
ffmpeg -hide_banner -encoders | grep -E '^[[:space:]]*[^[:space:]]+[[:space:]]+(libx264|aac)[[:space:]]'
```

## Installation

Run the following commands from the repository root, where `go.mod` and `Makefile.dist` are located. Install either app or both. The first build may download dependencies.

### Install the CLI

Build for the current machine and install the executable as `ular` for your user account.

```sh
go version
mkdir -p "$HOME/.local/bin"
go build -o "$HOME/.local/bin/ular" ./cmd/cli
export PATH="$HOME/.local/bin:$PATH"
ular help
```

To keep the command available in new terminals, add the `export PATH` line to your shell profile, such as `~/.zshrc` or `~/.bashrc`. To try the CLI without installing it, use `go run ./cmd/cli help` and substitute `go run ./cmd/cli` for `ular` in the examples below.

### Install the desktop app

Build on the machine where you plan to run the app. If you use NVM, run `nvm install 25` once if needed, then select Node 25. Check that `node -v` prints `v25.x.x` before installing the frontend dependencies.

```sh
nvm use 25
node -v
(cd frontend && npm ci)
make -f Makefile.dist build-desktop
./dist/ular-desktop
```

If Node 25 is already active without NVM, skip `nvm use 25`. The build embeds the frontend in the executable. You can run it directly from `dist` or install it alongside the CLI.

```sh
mkdir -p "$HOME/.local/bin"
install -m 755 dist/ular-desktop "$HOME/.local/bin/ular-desktop"
"$HOME/.local/bin/ular-desktop"
```

If the app reports missing tools when opened from a launcher, check that the launcher's environment can find FFmpeg and FFprobe. Its search path may differ from your terminal's.

## Using the CLI

### Join movie parts

Put at least two compatible parts with the same extension in one folder. Ular sorts them naturally, so `part2.mkv` comes before `part10.mkv`.

```sh
ular video concat "./Night of the Living Dead"
```

This creates `Night of the Living Dead.mp4` and `Night of the Living Dead_info.json` in that folder. To choose the filenames and keep the ordered parts list, use filename-only values.

```sh
ular video concat ./Movie --output Feature.mp4 \
  --movieinfofile Feature_info.json --concatfile parts.txt
```

For several movies, pass specific folders or use `--batch` with one parent folder.

```sh
ular video concat ./Movies/First ./Movies/Second
ular video concat ./Movies --batch
```

Batch mode processes each immediate subfolder. It ignores videos in the parent and deeper subfolders. Custom movie and metadata names are limited to a single movie folder. With `--concatfile`, each folder gets its own list.

### Convert independent videos

```sh
ular video convert ./Clip.avi
ular video convert ./Interview.mkv --output Final.mp4
ular video convert ./Videos
```

The first command creates `Clip.mp4` and `Clip_info.json`. A directory conversion creates one job per video directly inside the folder. Only a single file accepts `--output`. Compatible MP4s skip encoding and receive missing metadata. An MP4 requiring conversion defaults to `<name>-converted.mp4`.

### Overwrites, errors and help

- **Existing files** — Add `--overwrite` to replace an eligible movie or named parts list. Ular preserves original inputs and existing metadata. During automatic concatenation scans, an MP4 is excluded only when it has matching `<stem>_info.json` metadata.
- **Exit codes** — The compiled CLI returns `0` for success, skips and warnings, `1` for errors, and `130` for Ctrl+C after cleanup. A failed job does not stop later jobs. Use the compiled CLI in scripts to receive these exit codes directly.
- **Help** — Run `ular help`, `ular video concat --help` or `ular video convert --help`. Help works without FFmpeg.

## Using the desktop app

1. **Choose a task.** Open **Concatenate** for split movies or **Convert** for independent videos.
2. **Select inputs.** Drop files or folders onto the selection area, or click **Select files** or **Select folders**. For several split movies, select one folder per movie.
3. **Review the output.** Drag parts into order or use the arrows. Edit output names and click **Review changes**. Resolve file errors, rename conflicting outputs, or approve replacements. **Replace all** and **Exclude conflicts** apply to multiple conflicts.
4. **Queue and start.** Click **Add to queue**, open **Batch jobs**, review the order and click **Start batch**. You can reorder or remove waiting jobs. **Add to running batch** appends validated jobs to an active batch.
5. **Monitor and recover.** Follow progress, elapsed time, ETA and speed. **Cancel current job** advances to the next job after cleanup. **Cancel entire batch** stops the remaining work. Use **Retry** or **Retry all failed jobs** to revalidate failures. If the queue is idle, click **Start batch** again.

Closing during processing asks for confirmation. Completed files stay on disk. Queue history lasts only for the current session.

## Duration checks in both apps

Ular compares the staged movie with the total input duration before saving it. The same rules apply to shorter and longer outputs.

| Difference | Outcome |
| --- | --- |
| Up to 1 second | Accept |
| Over 1 through 30 seconds | Accept with a warning |
| Over 30 through 120 seconds | Require approval |
| Over 120 seconds | Reject |

**Short video safeguard** — Any difference over one second that also exceeds 5% of the expected duration requires interactive approval. The 120-second limit always applies. If a duration is unavailable, Ular warns and skips the comparison. A failed FFprobe command or invalid stream still fails the job.

Use `--allow-duration-mismatch` on either CLI command or select **Allow duration mismatch up to 120 seconds** before queuing in Desktop. This approves eligible differences for that submission only. It never grants overwrite permission or carries over to retries.

Other jobs continue while an output awaits approval. Review it in **Batch jobs** or answer the CLI prompt after processing. Without a terminal, jobs needing interactive approval fail. Rejection discards the staged output and marks the job failed. After a temporary lock, permission or disk space error, retry approval in the same session. Closing Desktop asks before discarding unresolved outputs.

## Build targets and further reading

Use the distributed Makefile template directly or a local Makefile that includes it.

| Command | Result |
| --- | --- |
| `make -f Makefile.dist build-linux` | Linux amd64 CLI at `dist/ular-linux` |
| `make -f Makefile.dist build-mac` | macOS CLI at `dist/ular-mac`, defaulting to the build host architecture |
| `make -f Makefile.dist build-all` | Both CLI binaries |
| `make -f Makefile.dist desktop-frontend` | Strict TypeScript check and Vite bundle |
| `make -f Makefile.dist dev-desktop` | Rebuild assets and run the native desktop in development mode |
| `make -f Makefile.dist build-desktop` | Native Wails production binary at `dist/ular-desktop` |

For an Apple silicon CLI cross-build, pass `MAC_ARCH=arm64`. The CLI Make targets disable CGO and need no Node installation.

- [CLI examples and flags](docs/feature-ular-gui.md#cli-reference)
- [Migration from batch-concat.sh, processing rules and troubleshooting](docs/cli-migration.md)
- [Desktop development and bindings](docs/desktop-development.md)
- [Release results and outstanding platform checks](docs/implementation-plan-ular-gui.md#10-verify-delivery-and-document-migration)

To inspect the deployment command without making a transfer, use `make -n -f Makefile.dist deploy REMOTE=example.invalid REMOTE_DIR=/example/`. The deployment recipe builds the Linux CLI and targets a remote file named `ular`. Keep actual remote values in the ignored local Makefile and include a trailing slash in the destination directory. Desktop binaries are built locally.
