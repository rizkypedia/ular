# Ular desktop development

The root Go module requires Go 1.26 or later. Use Node 25 and the versions locked in `frontend/package-lock.json`. Ubuntu requires GTK 4 and WebKitGTK 6 development libraries. See the [verified environment](baseline-ular-gui.md#ubuntu-native-verification). Both FFmpeg with libx264 and AAC support and FFprobe must be available to the launched application.

## Local build

From the repository root, switch Node versions first. Install the locked dependencies on a fresh checkout with registry access approved. Skip installation when the dependencies are already present.

```sh
node -v
nvm use 25
node -v
(cd frontend && npm ci)
make -f Makefile.dist build-desktop
./dist/ular-desktop
```

If Node 25 is missing, install it with `nvm install 25` after approving the download. Confirm `node -v` reports v25 before running `npm ci`.

The desktop target runs strict TypeScript checking and builds the React bundle before Go embeds it. The `desktop` tag enables the entry point and embedded assets. The release target also sets the Wails `production` tag. Use `make -f Makefile.dist dev-desktop` to build the bundle and run with Wails development features. Rebuild after frontend edits. Ordinary `go build ./cmd/cli` and CLI Make targets do not require a frontend build.

## Native prerequisites and checks

On Ubuntu, use a C compiler, pkg-config, GTK 4 and WebKitGTK 6 development libraries. Verify the environment with `pkg-config --modversion gtk4 webkitgtk-6.0 glib-2.0 libsoup-3.0`. The verified Ubuntu 26.04 amd64 host reported GTK 4.22.4, WebKitGTK 2.52.6, GLib 2.88.0 and libsoup 3.6.6. It used Go 1.27.1, Wails 3.1.0, Node 25.9.0, npm 11.12.1 and FFmpeg and FFprobe 8.0.1.

On macOS, build on the target Mac with the native compiler and SDK. The Darwin arm64 desktop cross-build on Linux checks compilation only. Native WebView, picker, launcher and filesystem checks still require a Mac.

If Go reports missing embedded files, run `make -f Makefile.dist desktop-frontend` first. Use the included TypeScript bindings on the first build. If the desktop reports missing tools, check the launcher’s environment and the [media tool prerequisites](cli-migration.md#troubleshooting).

After building the frontend, run these checks from the root. The release targets must remain separate from deployment.

```sh
go build ./...
go vet ./...
go test ./...
go vet -tags desktop,production ./...
go test -tags desktop,production ./...
```

## Bindings and lifecycle

Generated TypeScript bindings are included for the first build. After changing the bound Go service, regenerate them with Wails 3.1.0 from the root with the frontend bundle present. Use `make -f Makefile.dist desktop-bindings` when `wails3` is on PATH. If the ignored feasibility generator exists locally, the following commands use it.

```sh
make -f Makefile.dist desktop-bindings WAILS3=experiments/desktop/bin/wails3
make -f Makefile.dist build-desktop
```

- `Select` and the native drop handler share Go path normalization. Drops emit `selection` or `selection-error`.
- `Preview` accepts `concat` or `convert`. Go keeps one draft. `Revise` accepts the current ID and edits by zero-based job index. Supply the complete ordered input list for each edited job and a filename or null for automatic naming. A new inspection invalidates the previous ID.
- Review each proposal’s validation error, warnings and overwrite flag. Call `Enqueue` with the preview ID, the included zero-based job indices in ascending order and only the approved movie paths. Excluding a job leaves its siblings’ inspected plans intact. Successful submission consumes the draft. The queue holds the original inspection and the runner checks file identity under the directory lock.
- Subscribe to `queue-changed` before the first `Snapshot`. A job ID identifies a change and an empty ID signals a batch transition. Refresh on reconnect. Nullable progress estimates mean unknown.
- Show `StartupError` before enabling processing. Acknowledge it with a window close. For `confirm-close`, call `ResolveClose` with the user’s choice and close the window only when it returns true. The binding waits for worker cleanup on confirmation.

## Desktop workflow

1. Choose **Concatenate** or **Convert** and drop videos or folders on the selection area. The native pickers also accept multiple selections. Choose files and directories separately. Ular keeps one unqueued selection and asks before replacing it.
2. In **Concatenate**, drag parts within their movie or use the arrow controls. Edit output filenames in either operation. Select **Review changes** to check the revised inputs and names. Editing clears prior overwrite approvals.
3. For an existing destination, rename the output or approve replacement. Multiple conflicts offer **Replace all** and **Exclude conflicts**. The Include controls select whole jobs. Excluding a job never drops individual parts from a movie. Compatible MP4s skip encoding and can still create missing metadata.
4. Choose **Add to queue**. On **Batch jobs**, review and reorder waiting jobs, then select **Start batch**. During processing, **Add to running batch** appends validated work automatically. Remove and re-add a pending job to change its inputs or output.
5. **Cancel current job** advances after cleanup. **Cancel entire batch** stops remaining work. Session history retains each attempt. Retry one failure or all outstanding failures. An idle queue still requires **Start batch** after a retry.
