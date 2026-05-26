#!/usr/bin/env bash

set -e

go build -o tmp/boba
./tmp/boba &
pid=$!

trap 'kill $pid 2>/dev/null; exit 0' INT TERM

while true; do
  inotifywait -r -e close_write,create,moved_to --include '\.go$' . >/dev/null

  if go build -o tmp/boba; then
    kill $pid 2>/dev/null
    wait $pid 2>/dev/null || true

    ./tmp/boba &
    pid=$!
  fi
done
