#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="${1:?Usage: batch-concat.sh <directory>}"
PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ ! -d "$ROOT_DIR" ]]; then
    echo "Directory does not exist: $ROOT_DIR"
    exit 1
fi

ROOT_DIR="$(cd "$ROOT_DIR" && pwd)"

cd "$PROJECT_DIR"

shopt -s nullglob

for dir in "$ROOT_DIR"/*/; do
    movie_name=$(basename "$dir")

    echo "----------------------------------------"
    echo "Processing: $movie_name"
    echo "----------------------------------------"

    ular video concat "$dir"

    echo "Completed: $movie_name"
done

echo "All movies processed."