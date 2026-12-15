# Ular Desktop and CLI implementation plan

**Scope** — Implement the [approved specification](feature-ular-gui.md) for private local use on macOS and Ubuntu Desktop. The specification governs observable behaviour. Package names, interfaces and implementation techniques below are proposals. See the [milestone 1 review](baseline-ular-gui.md) for baseline findings and verification status.

## Session handoff — 2026-12-15

**Paused after milestone 5. Next up is [milestone 6](#6-own-queue-state-in-go), which has not started.** Resume in this working tree. Read `AGENTS.md`, the [approved specification](feature-ular-gui.md) and the milestone 5 review below before coding. Linux is the priority. Native macOS verification is deferred and does not block Linux work.

- **Working tree** — At handoff, branch `main` was at `79d661d`. Milestones 1a–5 are local and uncommitted. Check `git status --short` including untracked files. The deletions of the original Go files reflect the move into `cmd/cli` and the shared packages. A fresh clone of that commit alone will lack this work. The local Makefile, build artifacts and disposable fixtures are ignored.
- **Starting point** — Follow `jobs.Discover` → `jobs.Preview` → `jobs.Inspect` → `Inspection.Run` in `internal/jobs`. Obtain checked tools through `video.CheckTools`. The runner owns the directory lock, publication and cleanup. Wait for it to return before advancing. Preserve its terminal result if cancellation races publication.
- **Next scope** — Build the in-memory sequential queue in Go. Keep directory reservations separate from the on-disk execution lock. Preserve manual input order and approved names, and revalidate retries. Use the milestone 6 review below for verification. The developer requested a pause before starting this work.
- **Integration boundary** — `go run ./cmd/cli help` is the current entry point. The legacy concat command still writes directly to destinations. Use only disposable copies. Switch Cobra in milestone 7. The nested Wails module in `experiments/desktop` is a feasibility probe. Desktop integration starts in milestone 8.
- **Verification** — Offline Go vet and builds passed. Milestones 3–5 record manual walkthroughs, defaults and remaining limitations below. No automated tests were added. Follow the project rules for permission, testing and Git operations.

## Delivery sequence

Keep the existing CLI usable through the refactor. Check desktop feasibility early, then exercise the shared processing code through Cobra before connecting the full UI. Each milestone ends with a reviewable result. Record the checks performed, platform, failures and remaining work at each review. Use disposable movie copies for all destructive scenarios.

| Milestone | Depends on | Review result | Specification decisions |
| --- | --- | --- | --- |
| 1a. Baseline | Current checkout | Done. CLI behaviour and available host inventory recorded | 2, 52, 68–69 |
| 1b. Desktop feasibility | 1a | Done on Ubuntu, including direct application-menu launch. Native macOS deferred | 1–2, 50–52, 68–69 |
| 2. Separate entry points | 1a | Done. CLI builds independently on Ubuntu for Linux and macOS | 28–29, 52 |
| 3. Plan inputs and outputs | 2 | Done. Shared discovery, naming, protection and metadata rules | 3–4, 7–9, 14–17, 24–25, 30–35, 37–40, 57–62 |
| 4. Inspect media | 3 | Done. Verified copy, skip, encode and rejection decisions on Ubuntu | 9–13, 41–44, 61, 68–69 |
| 5. Execute one job safely | 3–4 | Done on Ubuntu. Verified single-job execution and recovery | 7–8, 11, 14, 18–19, 22, 34, 37–38, 45–48, 57–60 |
| 6. Run a queue | 5 | Sequential jobs with cancellation and retry | 5–6, 11, 21–23, 36, 53–56, 67 |
| 7. Deliver the CLI | 6 | Native batch and standalone conversion commands | 28–31, 36, 39–40, 59–60, 63–69 |
| 8. Connect Wails | 1b, 6–7 | Working desktop bridge on both systems | 1–2, 20, 22, 49–51, 68 |
| 9. Deliver the desktop workflow | 8 | Three usable pages and session queue | 3–8, 11, 16–17, 20–27, 32–33, 49, 53–58, 62 |
| 10. Verify and document | 7–9 | Release checklist and local build instructions | All |

## Architecture and ownership

Keep module `UlarCli`. Both entry points call the same Go services. The CLI and desktop run independently and coordinate through a directory lock. No server, persistent queue or database is needed.

| Location | Responsibility |
| --- | --- |
| `cmd/cli/` | Main package, Cobra commands, flag validation, terminal reporting, signals and exit status |
| `cmd/desktop/` | Main package, Wails lifecycle, dialogs, narrow Go bindings and progress events |
| `internal/models/` | Shared value types including the existing Movie JSON schema, job requests, plans and results |
| `internal/filesystem/` | Directory discovery, file identity, permissions, locks, free space, temporary files and safe publication |
| `internal/video/` | Dependency checks, FFprobe parsing, stream policy, FFmpeg execution, progress and movie metadata |
| `internal/jobs/` | Planning and execution orchestration, queue ownership, cancellation and result summaries |
| `frontend/src/components/` | React pages and reusable UI in `.tsx` |
| `frontend/src/util/` | TypeScript helpers for bindings, event handling and presentation in `.ts` |

Keep Cobra, Wails and React out of shared services. Let Go own job state and validation. Return structured errors with operation, path and cause. Keep normal warnings separate from failures. Replace utility panics and direct printing with returned values. Only the CLI entry point chooses a process exit status.

### Shared data flow

1. **Request** carries the operation, selection origin, directory or explicit files, order, optional names and overwrite choice. Preserve whether a flag was supplied explicitly.
2. **Preview** expands selections into jobs, computes proposed paths and identifies invalid inputs, warnings and conflicts. The desktop can revise the order or names before submitting a snapshot.
3. **Plan** captures the ordered sources, probe results, track mapping, output paths and intended action. Resolve overwrite choices against specific paths. Revalidate under the directory lock immediately before execution.
4. **Run** accepts a Go context and progress callback. Report job ID, filename, media time, elapsed time, speed, percentage and ETA. Stop subprocesses on cancellation and wait for them before cleanup.
5. **Result** records completed, skipped, failed or cancelled status, output paths, warnings and any failure. A successful movie with a metadata warning remains completed. Retries reuse the request and build a fresh plan.

## Milestones

### 1a. Establish the baseline (done)

- Record current help, flags and a representative conversion using disposable inputs. Inspect the result with FFprobe. Capture the old defaults and overwrite behaviour for migration notes.
- On both hosts, inventory Go, system FFmpeg and FFprobe, available encoders and desktop build prerequisites. Check Node.js 25 before any frontend package installation.

**Review** — The [baseline report](baseline-ular-gui.md) records CLI help, output inspection, overwrite hazards and the Ubuntu inventory. The macOS host was unavailable.

### 1b. Check desktop feasibility (done on Ubuntu)

- In an isolated project-local experiment, verify a compatible Wails v3 toolchain and Go module version. Check a minimal React/TypeScript window, Go round trip, file and directory selection, multiple directory drops, cancellation and close interception. Check dependency discovery when launched from the desktop as well as a shell.
- Verify how the top-level frontend build is packaged with `cmd/desktop`. Keep generated assets and bindings out of the CLI build. Record the working versions and native prerequisites before committing to a desktop build layout.

**Review** — Verify the minimum desktop workflow on Ubuntu Desktop. Native macOS checks are deferred and do not block Linux development.

### 2. Separate the applications without changing processing (done)

- Move root `main.go` and the Cobra files from `cmd/` into one `cmd/cli` main package. Remove the old self-import and keep the existing command hierarchy.
- Change CLI build paths in both `Makefile` and `Makefile.dist` from `.` to `./cmd/cli`. Preserve existing binary names, Linux amd64 cross-build and the real deployment configuration. Keep the distribution template free of private host settings.
- Move the existing utilities behind the proposed package boundaries incrementally. Keep existing behaviour through this move. Introduce the new processing path separately so the command can switch over as a unit in milestone 7.

**Review** — On Ubuntu, `go run ./cmd/cli help`, `go run ./cmd/cli video --help` and `go run ./cmd/cli video concat --help` matched the captured help exactly. The baseline and rebuilt Linux binaries produced byte-identical concat lists, JSON and MP4 files from fresh copies of the two MKV fixtures. FFprobe confirmed two seconds of H.264 and AAC. Existing overwrite hazards remain unchanged.

`go vet ./...` and `make build-all` passed offline without Node or Wails. The outputs were `dist/ular-linux` (Linux amd64) and `dist/ular-mac` (Darwin amd64, cross-compiled only). The CLI dependency graph excludes the desktop experiment.

This checkout had no local Makefile. The ignored Makefile includes `Makefile.dist`. Set `REMOTE` and `REMOTE_DIR` before the include for deployment, with a trailing slash on the directory. Both default to empty. Reviewed `make -n deploy` with placeholder values. No files were transferred.

### 3. Discover inputs and plan names (done)

- Replace the combined scan-and-write routine in `internal/filesystem/files.go` with separate discovery, validation and list-writing steps. Propagate directory read errors. Share one case-insensitive extension table across commands and desktop.
- Keep explicit selections distinct from automatic scans. Scan one level only. Expand CLI batch parents into immediate child directories first. Ignore unrelated files, report unsupported video parts and keep invalid jobs visible in batch results.
- Exclude MP4s paired with metadata only during automatic concatenation discovery. Never exclude by output name alone. Require two or more parts, one directory and one extension. Apply natural ordering once and retain manual changes.
- For Convert, create one job per video. Compute all default names before resolving collisions. Apply the source-extension suffix to colliding stems, the converted suffix for incompatible MP4 sources and one final MP4 extension. Recheck all paths after user edits.
- Validate filenames and compare output, list and metadata destinations against every input and planned destination. Check file identity for aliases and existing links. Reject destructive conflicts even with overwrite permission. Surface unresolved collisions before execution.
- Preserve the Movie schema from `internal/models/movie.go`. Replace hardcoded defaults with empty lists, empty strings and zero year. Derive title from the final stem and duration from the finished or skipped movie. Use exclusive creation to preserve existing metadata.

**Review** — On Ubuntu, the disposable walkthrough verified natural and manual order, one-level batch expansion, ignored posters, empty and mixed directories, unsupported MOV parts, automatic versus explicit selection of paired MP4s, duplicate conversion stems, input and hard-link conflicts, conflicting edits and skipped MP4 naming. Directory listings, sizes and modification times were unchanged after preview. FFmpeg read the escaped list from a separate directory with spaces and an apostrophe in the source paths.

- Call `jobs.Discover` once per selection. Set `Files` for explicitly selected videos. Pass the combined jobs to `jobs.Preview` again after ordering, naming, overwrite or compatibility changes. Milestone 4 supplies the compatible MP4 skip decision. Preview does not verify codecs, reserve destinations or authorize execution.
- Working defaults use case-sensitive Linux names for future paths, file identity for existing paths and a list of common unsupported video extensions during automatic discovery. Unknown extensions are ignored in scans and rejected when explicitly selected. Case-insensitive volumes remain unverified.
- `video.CreateMovieInfo` uses completed minutes from FFprobe. A 183.168-second sample produced length 3. Two concurrent writers published one complete file and a subsequent call preserved edited metadata. Publication requires same-directory hard links. Unsupported filesystems return a metadata error for the caller to report as a warning.
- `go vet ./...`, `go build ./...` and both CLI build targets passed. The CLI retains the original processing path in `cmd/cli/legacy.go` until milestone 7. Its disposable conversion matched milestone 2 byte for byte. Remove that adapter when switching the command.

### 4. Select the processing strategy (done)

- Centralize executable and encoder discovery. Parse FFprobe JSON for container, stream order, codecs, resolution, pixel format, timing, audio properties, subtitles and duration. Distinguish probe failures from silent movies.
- Compare concatenation inputs before starting FFmpeg. Report the file, stream and conflicting property. Reject incompatible sets, including inconsistent audio layouts. Account for variable frame rates when comparing timing.
- Build an explicit stream map for every job. Preserve all audio tracks and compatible embedded subtitles. Warn about omitted subtitles and absent audio. Keep source timing and resolution except for minimal encoder adjustments.
- Select stream copy for mutually compatible target MP4 parts, skip for compatible standalone MP4s and encode other supported sources to H.264/AAC. Skips still run the missing-metadata step. Inspect MP4s even when metadata exists.
- Evaluate the current libx264 CRF 18, fast preset and AAC 192 kbps settings as a starting point for automatic encoding. Compare output quality, duration, stream count and size on representative media before finalizing settings. Keep tuning internal.

**Review** — On Ubuntu, `video.CheckTools` found both tools and required encoders. With an empty search path it reported both missing tools. `jobs.Inspect` probed files without encoding, selected a strategy per job and recomputed names for compatible skips. Execution and metadata publication remain milestone 5 work. The CLI continues to use its original path through milestone 6.

| Disposable fixture | Inspection and separate FFmpeg checks |
| --- | --- |
| Matching H.264/AAC MP4 pair | Copy. Joined output contained 574 video frames and AAC. Duration was 24.045 s versus 24.024 s summed input. Account for small muxing differences during verification. |
| Compatible MP4 with existing metadata, silent MP4, dual AAC MP4 | Skip. Silent input produced a warning. Preserve the existing path for missing metadata. |
| H.265 MP4, AVI, WMV, M4V, MKV, MPEG, ASF and RMVB | Encode. Short output checks confirmed H.264 with AAC where audio existed. The RMVB fixture used synthetic RealMedia RV20 without audio. Real-world variable-bitrate RMVB remains unverified. |
| Different widths, codecs, channel counts, missing audio and extra audio | Reject with file, stream and mismatch. A corrupt MP4 returned a probe error. |
| MKV with two audio tracks, SubRip, inconsistent subtitle sets | Both audio tracks survived encoding. SubRip converted to mov_text. A missing matching subtitle produced an omission warning. |
| Variable-rate MKV and odd-sized MKV | All 45 presentation timestamps matched after encoding. A 321×181 input was padded to 322×182. |

Concatenation compares stream order and indices, codecs, dimensions, pixel format, sample aspect ratio, field order, nominal frame rate, time base, sample rate, channel count and layout. Average frame rate may vary. Different codec profiles or extradata hashes preclude direct copy. The planner uses FFprobe stream metadata, so corruption later in a stream can still surface during execution. Text subtitles require matching indices, codecs and time bases across parts.

**Encoding comparison** — One 12.012-second 720p AVI excerpt with two streams occupied 3,295,658 bytes. All three libx264 fast, yuv420p and AAC 192 kb/s variants kept the duration and stream count. SSIM compares decoded video against the source. Higher values indicate closer similarity.

| CRF | Bytes | SSIM |
| --- | ---: | ---: |
| 18 | 5,198,205 | 0.996327 |
| 21 | 4,270,954 | 0.993758 |
| 23 | 3,782,106 | 0.991424 |

Use CRF 21 provisionally in the new strategy. It saved about 18% against CRF 18 on this clip. All outputs were larger than the source. Validate the trade-off on more material before release. Offline `go vet ./...`, `go build ./...` and `make build-all` passed.

### 5. Execute and recover safely (done on Ubuntu)

Use this order for both applications.

1. Acquire a nonblocking, process-shared lock on the source directory. Verify the proposed OS advisory locking mechanism on both hosts. Hold the lock through cleanup. A busy directory fails only the affected job.
2. Identify abandoned Ular temporary artifacts by ownership and unique job identity. Clean up only when inactivity is established. Recheck source identity, permissions, planned paths and overwrite approvals. If a target appeared or changed since approval, prevent unapproved replacement.
3. Compare estimated output and temporary space with available capacity. Warn on likely shortage. Actual write failures fail the job except for the metadata warning rule.
4. For concatenation, create an escaped FFmpeg list in final order. Retain only explicitly requested CLI lists. Protect existing named lists unless overwrite was authorized.
5. Replace `CombinedOutput` in the old `internal/video/transform.go` path with cancellable execution, machine-readable progress and bounded diagnostic capture. Pass arguments directly. Drain process output, wait for exit and propagate errors. Compute progress from media time and expected duration. Show unavailable estimates as unknown.
6. Write to a unique temporary MP4 beside the destination. Merge and encode in one operation where encoding is required. Check successful exit and probe the result before publication. Use atomic no-replace publication for new outputs and same-directory atomic replacement for approved overwrites. Verify filesystem support on both platforms.
7. Create missing metadata after publication or a compatible skip. Keep successful movies on metadata failure. Clean up temporary artifacts on every exit path, then release the lock. Never remove originals or previously valid outputs after a failed encode.

**Review** — On Ubuntu, call `video.CheckTools`, `jobs.Inspect` and then `Inspection.Run` with the job ID, context, checked tools and progress callback. The shared runner is ready for the queue. The production CLI still uses the legacy adapter until milestone 7. Do not rely on the new safeguards in that adapter.

| Disposable walkthrough | Result |
| --- | --- |
| MP4 copy, MKV concatenation and standalone conversion | Verified the staged MP4, retained the requested escaped list and preserved both audio tracks in the conversion. Repeated approved replacement succeeded. |
| Compatible MP4 skip | Created missing metadata and preserved existing metadata on a later skip. |
| Two runner processes and abrupt parent exit | The second process reported a busy directory while FFmpeg held the inherited lock. After the child exited the next run cleaned the abandoned workspace. The actual CLI and desktop integrations are pending. |
| Denied writes, newly appeared destination, changed approved destination | Refused the job. No unapproved replacement occurred. |
| Cancellation, failed process and truncated AVI | Original and previous output SHA-256 checksums matched before and after. No work directories remained after recovery. |
| Metadata path became a directory during encoding | Completed with a warning. FFprobe confirmed the published movie and both audio tracks. |

Each job stages its MP4, list and metadata in a private, randomly named directory under the source directory. Recovery under the directory lock checks the owner, permissions, marker and expected regular files. It leaves unfamiliar content alone. Publication uses hard links for exclusive creation and rename for approved replacement. Each path is published independently. The named list is published after verification and before the movie, so a last-moment movie publication failure can leave a retained list. The lock coordinates cooperating applications. An unrelated writer can still race the final identity check and rename.

Estimate one staged movie at 105% of input bytes for copy or 150% for encode, plus 1 MiB for list and metadata. Warn on likely shortage. Actual disk exhaustion was not exercised. FFmpeg diagnostics retain the last 32 KiB. Encoding uses `-xerror`. Stream copy permits FFmpeg to repair duplicate timestamps at boundaries. Both paths reject error-level diagnostics even on exit zero. Verification checks container, streams, codecs and positive duration. With known input duration, allow a 1% deviation bounded between 250 ms and 2 s.

Offline vet, native Go build, Darwin arm64 package cross-build and both CLI targets passed. The original CLI conversion still matched the baseline byte for byte. Native macOS filesystem verification remains deferred.

### 6. Own queue state in Go

- Use one sequential worker and a synchronized queue per application. Track pending, running and terminal states. Keep request snapshots separate from mutable progress. Release a directory reservation when its last pending or running job finishes.
- Reject duplicate directory submissions while allowing sibling file jobs from one Convert selection. Support append, remove and reorder for pending work. Revalidate retry requests, including conflicts, before appending them.
- Use separate batch and current-job cancellation contexts. Cancel current advances after cleanup. Cancel batch prevents the next job from starting. Handle cancellation racing with process completion without deleting a published movie.
- Continue after individual failures. Retain per-job results, warnings and a final summary in memory. Emit progress and state changes keyed by job ID.

**Review** — Run a batch with a failing middle job. Verify ordering, additions during execution, cancellation at job boundaries, retry of one or all failed jobs and an empty history after restart.

### 7. Switch Cobra to shared services

- Replace orchestration in `cmd/video_concat.go` at its new location. Add `video convert`. Validate arguments and flag combinations before processing. Use the approved [CLI reference](feature-ular-gui.md#cli-reference) as the flag matrix.
- Support one movie directory, several explicit directories or one parent with `--batch`. Reject an empty batch parent. Reject custom output and metadata names for batch jobs. Keep explicit concat lists per directory.
- Convert accepts one file or directory. Restrict `--output` to a file. Require `--overwrite` for eligible existing outputs and named lists. Preserve metadata and original input protections.
- Check dependencies only for processing commands. Replace the unconditional error exit in the current Cobra root with exit handling after cleanup. Return zero for successful skips and warnings, nonzero for failures and 130 for Ctrl+C.
- Compare native batch discovery with `batch-concat.sh`. Update references and retire the script once its replacement is verified. Document the change from stopping on the first failure to continuing with a final nonzero status.

**Review** — Run every example in the specification against disposable copies. Verify invalid flag combinations, missing dependencies, help without FFmpeg, per-job diagnostics and final exit codes.

### 8. Connect Wails to the shared queue

- Integrate the validated desktop build layout. Expose typed operations for preview, enqueue, start, snapshot, pending changes, cancellation and retry. Generate TypeScript bindings from the Go interface.
- Normalize picker and drop results in Go. Return structured validation and conflict details. Keep encoding off the UI thread. Subscribe to progress and refresh queue state from a snapshot when the UI reconnects.
- On startup, show missing executable or encoder names and quit after acknowledgement. On close during processing, request confirmation. A declined close keeps processing. A confirmed close waits for batch cancellation and cleanup.

**Review** — Exercise startup errors, selections, event delivery and both close choices on both hosts. Confirm the CLI still builds separately.

### 9. Implement the desktop workflow

Follow the [prototype](screenshots/Ular-frontend.png) with English text, system light and dark themes and turquoise accents. Omit Settings and Metadata.

- **Concatenate** — Show ordered parts grouped by directory, manual reordering, editable outputs and file-specific errors.
- **Convert** — Show independent files, suggested output names, skips and warnings. Let users edit individual names before submission.
- **Batch jobs** — Resolve conflicts before start, including apply-to-all choices. Require **Start batch** for an idle queue. Resolve new conflicts before appending to a running batch. Display filename, percentage, elapsed time, ETA and speed. Provide pending removal and reordering, both cancellation actions, individual retry, retry all failed jobs and a final summary.

**Review** — Complete the same representative batch through both interfaces. Compare stream properties, names, metadata and results. Check that the desktop stays responsive during probing and encoding.

### 10. Verify delivery and document migration

- Format changed Go code with `gofmt`. Run Go package checks, existing tests where available, frontend type checking and production builds. No new automated tests are included in this plan.
- Document local CLI, desktop and development targets, Node 25 setup, verified system prerequisites, changed defaults, the native batch replacement and dependency troubleshooting. Keep CLI cross-build settings separate from desktop native build settings.
- Review the deployment dry run and local artifacts. Do not deploy as part of verification.
- Record each check below on actual hosts. Mark unavailable checks as pending. Report failures with the input properties, command or UI action, expected result and observed result.

| Release check | macOS | Ubuntu Desktop |
| --- | --- | --- |
| Standalone CLI build, desktop build and launch outside a shell | Pending | Pending |
| Help, missing dependencies, invalid flags and exit status | Pending | Pending |
| All eight input extensions, natural order, manual order and stream copy | Pending | Pending |
| Silent, multi-track, subtitle and variable-frame-rate media | Pending | Pending |
| Existing outputs, protected metadata, alias paths and failed replacement | Pending | Pending |
| Low space, permissions, process interruption, safe cleanup and lock contention | Pending | Pending |
| Batch discovery, failed middle job, retry, cancellation and session reset | Pending | Pending |
| Selection, multiple directory drops, system themes and close confirmation | Pending | Pending |

## Implementation details to verify

These details are deliberately separate from the approved product behaviour.

- **Media policy** — Document exact stream compatibility comparisons, treatment of fractional minutes in the integer metadata field and the disk-space estimation formula when validating representative files.
- **Filesystem behaviour** — Check case-sensitive and case-insensitive volumes, link aliases, lock release after abrupt termination and publication without accidental overwrite. Verify cleanup against two running processes before enabling it.
- **Desktop packaging** — Confirm Wails version, generated bindings, native dependencies and asset embedding on both hosts. Keep the CLI build independent if desktop setup changes.
- **Recovery during migration** — Keep the CLI move separate from the processing switch. Preserve the existing batch script until native batch verification. If a milestone regresses an established workflow, isolate that change and restore the last verified build before continuing.
