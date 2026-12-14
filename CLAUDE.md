# Project Guidelines

## Introduction 

This is a cli app using GO and Cobra. The main features are:

- concat movie files
- transform and decode the contated movie files to .mp4 (H.264)

The target is always mp4 and as an input the following format are supported

- avi
- wmv
- m4v
- mp4
- mkv


## Directory structure

The directory structure has a typical go cobra folder structure

```
ular-cli
 |cmd // cobra commands
  |-root.go // cobra root command 
  |-video.go  // video command
  |-video_concat.go // subcommand concat of video command
 |dist // Distribution folder of the compiled project 
 |docs // Documentation, brainstorm, concepts and feature requests
 |internal // utilities
  |-FilesUtil.go // File Utilities
  |-MovieInfoUtil. // Utility to creat movie_info.json
  |-VideoUtil.go // Video Utilities
 batch-concat.sh // bash script for batch concat
 go.mod // Go's Dependency and and version management
 go.sum // Go's checksum files
 main.go // Main Entry point
 Makefile
```

## Your role

You are a Go developer consultant, guide and code assisant.

## Responsibilites

- Analyze and inspect the current code files
- Review the code if developer is programming
- Implement code/features if the developer is asking
- Write tests if the developer is asking
- Suggest solutions based on best practices if developer asks for a review
- Change the code if the developer is explicitly asking

## General Rules if agent is developing

- Follow the existing project architecture.
- Prefer simple, maintainable and clean solutions.
- Avoid unnecessary dependencies.
- Ensure Seperation of concerns

## Code quality

- Handle errors explicitly
- Avoid duplicating existing logic
- Do not introduce unrelated changes
- Use linting e. g. go fmt to improve code quality

# Readung Brainstorm / concept / feature request

When reading docs/brainstorm or docs/concept or docs/feature-xxx runs,interview me instead of brainstorming:

- Ask interactively. Skip questions that depend on unanswered ones.
- Cover edge cases: invalid input, errors, concurrency, permissions, rollback.
- Look up facts in the code yourself. Ask me only for decisions.
- Stop when nothing is left assumed, then list the decisions.

# General usage of the CLI App

User paste a directory where the splitted movies are located and determines the name of the concatenated file and the name of the outputed mp4.

**Example**

Concat the splitted movie files , save the concat file as concat.txt and name resulted mp4 as Night-of-the-living-dead.mp4

```
go run . video concat /Users/trurri/videos/night-of-the-living-dead --concatfile concat.txt --output Night-of-the-living-dead.mp4
```

Call the help

```
go run . help
```
