# Migrating to the shared Ular CLI

Run `go run ./cmd/cli help` during development. Use the compiled `ular` binary in scripts so the shell receives its exit status directly.

Replace `batch-concat.sh ./Movies` with the first command below. Use the second to choose specific movie directories.

```sh
ular video concat ./Movies --batch
ular video concat ./Movie-A ./Movie-B
```

The native batch includes immediate directories with hidden names and skips symlinked directories and recognized temporary workspaces. It ignores videos in the parent and nested directories. An empty parent fails. The old script stopped on the first failure. Ular now finishes the remaining jobs, prints a summary and returns 1 if any failed. Successful skips and warnings return 0. Ctrl+C cancels the batch and returns 130 after cleanup.

## Files created beside the inputs

- Concatenation uses natural order and defaults to `<directory>.mp4` and `<directory>_info.json`. The parts list is temporary unless you supply `--concatfile`. A named list is kept in each directory.
- To keep the old filenames for one movie, run `ular video concat ./Movie --output output.mp4 --movieinfofile empty-movie_info.json --concatfile concat.txt`. Automatic scans only exclude MP4s paired with matching stem metadata. Review older outputs with unrelated metadata names before running again.
- Use `ular video convert ./Movie.avi` for one video or `ular video convert ./Movies` for independent files. A compatible MP4 is skipped and receives missing metadata. An incompatible MP4 defaults to a new name ending in `-converted.mp4`.
- Existing movies and named lists require `--overwrite`. Existing metadata and source files stay protected. Use `--output` only with a single movie directory for concat or a single file for convert.

See the [CLI reference](feature-ular-gui.md#cli-reference) for the full flag matrix.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| Missing executable or encoder | Run `ffmpeg -version`, `ffprobe -version` and `ffmpeg -hide_banner -encoders`. Look for both `libx264` and `aac`. Both tools and both encoders are checked even on a copy or skip. The desktop launcher may have a different search path from your shell. |
| A directory has only one part | Use `video convert FILE` for one movie. For a merge, put matching parts in one directory and inspect the reported filename for a missing or incompatible track. |
| Cannot replace an output | Check whether it is an input, a link or an existing regular file. Change the name or explicitly approve an eligible regular file. If a target changed after inspection, review it again. |
| Directory is busy | Wait for the other job and its encoder to finish. The CLI and desktop use the same directory lock. Retrying after the lock is free also checks for abandoned Ular workspaces. |
| Permission denied or publication failed | Check read access to every input and write access to the movie directory. The volume must support directory locking, hard links for exclusive creation and same-filesystem rename for replacement. |
| Low space or interrupted job | Free space on the source volume. The estimate is advisory. Keep the sources and any previous output. After cleanup, retry the failed job. A metadata warning leaves the completed movie usable. |

## Processing details

- Concatenation compares the ordered video and audio tracks, ignoring cover art. It checks stream type and index, codec, width, height, pixel format, sample aspect ratio, field order, nominal frame rate, time base, sample rate, channel count and channel layout. Average frame rates may differ for variable-rate parts.
- Matching H.264 MP4 parts with AAC or no audio can use stream copy. Different codec profiles or codec configuration hashes require encoding. A compatible standalone MP4 is skipped. Encoding uses libx264 at CRF 21 with the fast preset, yuv420p and AAC at 192 kb/s for audio. Odd dimensions are padded to the next even value.
- Supported text subtitles are mov_text, SubRip, ASS, SSA, WebVTT and text. Matching index, codec and time base are required across all parts. Ular copies mov_text or converts compatible text to mov_text. It warns when omitting unsupported or inconsistent subtitles.
- Metadata uses the final stem with dashes replaced by spaces for the title. Length is the number of completed minutes from FFprobe. For example, 183.168 seconds produces a length of 3.
- Space estimates use 105% of input bytes for copy or 150% for encoding, plus 1 MiB. Staging occurs in the movie directory. A verified movie and an explicitly requested parts list are published separately. A list can remain if final movie publication fails. Locks coordinate Ular processes. Avoid modifying files concurrently with other programs.
