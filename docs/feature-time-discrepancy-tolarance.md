# Add Tolerance For Duration Missmatch

## Background

After trying to concatenate splitted movie files, I've ecnountered a time discrepancy error message from the app that resulted in rejecting the mp4 transformation

Here are some of the error messages

```
Duration 7723.423s, expected 7733.700s
```

```
Duration 10513.046s, expected 10523.323s
```

```
Duration 9043.710s, expected 9053.993.s
```

By taking a closer look the time duration missmatch is relatively narrow 

## Goal

Tolerate time duraion missmatch based on that these rule and proceed with video processing

| Duration difference | Action |
|---|---|
| ≤ 1 second | Accept |
| 1–30 seconds | Accept with warnings|
| 30–120 seconds | Require explicit overrides |
| > 120 seconds | Reject by default |

This is a suggested workflow

1. Retrieve the duration of every input file using ffprobe.
2. Calculate the sum of all durations.
3. Concatenate the movies.
4. Retrieve the output duration using ffprobe.
5. Compare the expected and actual durations.
6. Keep the original files if validation fails.

If there is a better workflow like for an example check the duration at the beginning and ask the user first for continuing the process ask me first and then I decide