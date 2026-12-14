# Ular Desktop and CLI specification

Ular joins split movies and converts independent videos to H.264 MP4. The desktop app and CLI share the same Go processing services. This document describes the agreed target behaviour for the first release. Numbers in parentheses refer to interview decisions.

## Applications and builds

Ular runs locally on macOS and Ubuntu Desktop for private use. Both machines support both applications. Build locally on each machine. Keep the existing Linux CLI build and `make deploy` workflow using rsync to `mediavault.local`. Installers, signing and remote job execution are outside this release. (1, 50–52)

Use one Go module with separate entry points. Keep Cobra and Wails concerns in their respective applications. Shared Go services own discovery, validation, conversion, metadata, locking, cleanup and batch execution. Return errors, warnings and progress to the caller so each interface can report results and cancel work. (28–29)

[Architecture diagram](screenshots/Ular-clu-and-ui.png)

Suggested layout

```text
cmd/
  cli/                 Cobra entry point and video commands
  desktop/             Wails v3 entry point and bindings
internal/
  video/               FFprobe, FFmpeg and job processing
  filesystem/          Discovery, file operations and locks
  models/              Shared data types, including Movie
frontend/
  src/components/      React UI (.tsx)
  src/util/            Reusable TypeScript helpers (.ts)
  package.json
go.mod
```

Use Node.js 25 before installing frontend packages. Update build targets, scripts and usage documentation for the separate entry points. Preserve the compiled CLI command names and existing flags subject to the rules below. The CLI must build independently of the desktop frontend.

### Dependency checks (2, 68–69)

Require system installations of FFmpeg and FFprobe. Verify both executables and FFmpeg's `libx264` and AAC encoders, even for jobs that could use stream copy. Report missing capabilities by name. Do not bundle or automatically install dependencies.

- Desktop checks at startup. Show an error dialog and quit after acknowledgement if a check fails.
- CLI checks before video processing. Help and usage remain available without these dependencies.

## Input and job creation

Users can select or drag and drop files and directories, including multiple directories. Scan only direct files in each movie directory. Ignore nested directories. Users organize the movie parts themselves. The CLI's explicit `--batch` discovery step is described below. (3, 5, 15, 31)

| Operation | Unit of work | Default output in the source directory |
| --- | --- | --- |
| Concatenate | One ordered set of parts per movie directory | Directory name plus `.mp4` |
| Convert | One independent job per video, including each video in a selected directory | Original filename stem plus `.mp4` |

### Concatenate (4, 9–10, 16–17, 25, 57–58, 62)

1. Accept `.avi`, `.wmv`, `.m4v`, `.mp4`, `.mkv`, `.rmvb`, `.mpeg` and `.asf` in both operations. Compare extensions case-insensitively. Ignore unrelated files such as posters, external subtitles and text documents during discovery.
2. During automatic concatenation scans, exclude an MP4 only when a matching `<stem>_info.json` exists. A matching output name alone never excludes a file. Honour explicitly selected MP4 parts even if they have metadata.
3. Require at least two parts from the same directory. Reject empty sets. For a single video, suggest Convert. Reject selections spanning directories. Selecting several directories creates separate jobs.
4. Fail the affected job if any video part is unsupported, unreadable, invalid or has a different extension. Identify offending files and explain the expected format. Never silently omit a bad part.
5. Probe all parts for compatible video and audio streams, including codecs, resolution, frame rate, timing and audio track layout. Report specific mismatches and abort the job without normalizing parts. A mix of silent parts and parts with audio fails validation.
6. Sort naturally by default, so part 2 precedes part 10. Allow manual drag-and-drop reordering in the GUI before queuing. Use the resulting order for the merge.

### Convert (13, 31–33, 37, 61)

Inspect each selected video independently with FFprobe, even when metadata exists. Skip an already compatible MP4, inform the user and create missing metadata. An MP4 requiring conversion defaults to `<stem>-converted.mp4` to protect its source.

## Automatic media processing (12–13, 41–44)

Choose settings from actual stream properties. The user has no encoding controls. Output H.264 video in MP4 with AAC audio when audio exists.

| Input | Concatenate | Convert |
| --- | --- | --- |
| Compatible H.264 MP4 with compatible AAC tracks or no audio | Merge compatible parts by stream copy without re-encoding | Skip video processing |
| Other supported input | Merge mutually compatible parts and encode directly to the target in one operation | Encode each movie separately |

- Preserve source resolution except for minimal encoder adjustments. Preserve original timing and frame rate, including variable frame rates.
- Preserve all audio tracks. For silent videos, keep the output silent and issue a non-blocking warning.
- Preserve compatible embedded subtitles. Warn when omitting unsupported subtitle formats.
- Stream copying requires compatible streams across the parts and compatibility with the output container. Apply the same track preservation rules to both processing paths.

## Naming and file protection (7–8, 14, 24, 30, 32–35, 39, 57–60)

Prefill each GUI output name and allow individual edits. Handle the `.mp4` extension automatically without duplicating it. Highlight invalid names, explain the problem and prevent the affected job from starting until corrected. Reject invalid CLI names with a descriptive error.

When generated conversion names collide, include the original extension in each stem. For example, `Movie.avi` and `Movie.wmv` become `Movie-avi.mp4` and `Movie-wmv.mp4`, each with matching metadata.

| File | Policy |
| --- | --- |
| Original input | Always preserve. Reject any output path that would overwrite an input, even with explicit overwrite permission. |
| Existing MP4 eligible for replacement | GUI asks before the batch starts and offers to apply the choice to all conflicts. Resolve conflicts for later additions before queuing. CLI requires `--overwrite`. |
| Existing metadata | Always preserve, including on reconversion and with `--overwrite`. |
| Temporary concat list | Both applications remove it after success, failure or cancellation. |
| Explicit CLI `--concatfile` | Retain the named list in the movie directory. Replacing an existing list requires `--overwrite`. |

Write conversions to uniquely named temporary files. Replace an approved existing output only after successful processing. On failure or cancellation, remove incomplete outputs and temporary files. Never move or delete originals. (11, 34, 45–46)

## Movie metadata (8, 19, 37–39)

After a successful merge or conversion, create `<final-output-stem>_info.json` beside the movie unless it already exists. The CLI can override the metadata filename for single-directory concatenation. For a compatible skipped MP4, use the existing movie's stem and create missing metadata only.

Keep the existing Go `Movie` fields and JSON keys. Derive the title from the movie stem by replacing dashes with spaces. Use FFprobe to obtain the finished movie's duration in minutes for the integer `length` field. Leave other strings empty, lists empty and year zero. Users fill in the remaining fields themselves.

Example for a 95-minute `Night-of-the-living-dead.mp4`

```json
{
  "title": "Night of the living dead",
  "director": "",
  "writer": [],
  "year": 0,
  "genres": [],
  "length": 95,
  "plot": "",
  "cast": []
}
```

If metadata creation fails, keep the movie and report completion with a warning explaining the failure. Metadata editing is outside the application.

## Execution and recovery (5–6, 11, 18–19, 45–48)

- Run one job at a time per queue. On failure, identify the affected job and cause, continue with remaining jobs and summarize results and errors at the end.
- Both applications use the same directory lock. Independent processes may work in different directories. If a directory is busy, fail the affected job immediately and identify the conflict.
- When revisiting a directory, remove only identifiable abandoned Ular temporary files after verifying that no active process uses them.
- Fail the affected job for unreadable inputs or insufficient output permissions. Explain which path and operation failed.
- Estimate disk space requirements before processing. Warn without blocking if space appears insufficient. If space runs out during conversion, fail the job and clean up partial files. Metadata-only failures follow the warning policy above.
- On cancellation, stop the active FFmpeg process, complete cleanup and release the lock. Release locks on success and failure as well.

## Ular Desktop

Use Wails v3 with React and TypeScript. Follow the system light or dark appearance, retain turquoise accents and use English for all interface text, notifications and errors. The [prototype](screenshots/Ular-frontend.png) is a visual reference. The release has three navigation items. Omit Metadata and Settings. (26–27, 49)

| Page | Actions |
| --- | --- |
| Concatenate | Select movie directories or parts, review and reorder parts, edit names and queue jobs |
| Convert | Select independent videos or directories, review names and queue jobs |
| Batch jobs | Review the queue, start processing, monitor progress, cancel, retry and inspect results |

### Queue and progress (11, 20–23, 53–56)

- Let users prepare jobs and click **Start batch** explicitly. While running, append validated jobs with resolved conflicts to the queue and process them automatically in turn.
- Reject adding the same directory again while queued or active. Explain the duplicate and allow re-adding it after completion. A single Convert directory selection may produce multiple independent file jobs.
- Allow removing and reordering pending jobs. To change their configuration, remove and re-add them. Leave the active job unchanged.
- Display current filename, percentage, elapsed time, estimated time remaining and encoding speed, such as `2.5x`.
- **Cancel current job** continues with the next job. **Cancel entire batch** stops all remaining work. Confirm before closing during processing. If confirmed, cancel the batch and finish cleanup before quitting.
- Offer individual retry and **Retry all failed jobs**. Preserve configurations, revalidate and append retries to the queue.
- Keep results and job history for the current session only. Clear them on exit.

## CLI reference

Use `go run ./cmd/cli` in development or the compiled `ular` command. Replace `batch-concat.sh` with native batch support. (28, 30–31, 39–40, 63–66)

```sh
go run ./cmd/cli help
ular video concat ./Night-of-the-living-dead
ular video concat ./Movie --output Feature.mp4 --movieinfofile Feature_info.json --concatfile concat.txt
ular video concat ./Movie-A ./Movie-B ./Movie-C
ular video concat ./Movies --batch
ular video convert ./Movie.avi --output Feature.mp4
ular video convert ./Movies
```

### Concatenation flags

| Flag | Single movie directory | Multiple directories or batch |
| --- | --- | --- |
| `--output` | Defaults to `<directory-name>.mp4` | Reject |
| `--movieinfofile` | Defaults to `<output-stem>_info.json` | Reject |
| `--concatfile` | Retain the named list | Retain a separate list of that name in each directory |
| `--overwrite` | Allow eligible replacements | Same protection rules per job |
| `--batch` | Interpret the sole argument as a parent directory | Reject with multiple arguments |

With `--batch`, create one job per immediate subdirectory. Do not process the parent's own videos or descend further. If no immediate subdirectories exist, report the error and exit with nonzero status. Explicit multiple directories each represent one movie.

### Conversion flags

Accept a single video or a directory of independent videos. Allow `--output` for a single file only. Reject it for directories with a descriptive error. Apply the same `--overwrite` protections as for concatenation.

### Exit behaviour (36, 67)

- Return zero when no job fails. Compatible skips and metadata warnings do not count as failures.
- Return nonzero for invalid invocations or failed dependency checks. If any job fails, continue the batch and return nonzero after reporting the results.
- On Ctrl+C, cancel the active job and all remaining CLI jobs, terminate FFmpeg, clean up and exit with status 130.
