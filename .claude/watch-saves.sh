#!/usr/bin/env bash
# Prints one line, "SAVED <path>", each time a practice file is saved.
# Claude runs this under its Monitor tool so every save reaches the chat.
# Watched: *.go files and answers.md files. Ignored: hidden folders,
# folders starting with "_" (break-it programs), playground/ and crash-course/
# (the crash course's example programs, which are reading material, not tasks).
set -u

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
POLL_SECONDS=1
SETTLE_SECONDS=1        # let format-on-save finish writing
REPEAT_GAP_SECONDS=5    # ignore a repeat save of the same file within 5 s

STAMP="$(mktemp)"
NEXT="$(mktemp)"
trap 'rm -f "$STAMP" "$NEXT"' EXIT

declare -A last_reported

list_changed() {
  find "$ROOT" -mindepth 1 \
    \( -name '.*' -o -name '_*' -o -path "$ROOT/playground" -o -path "$ROOT/crash-course" \) -prune -o \
    -type f \( -name '*.go' -o -name 'answers.md' \) -newer "$STAMP" -print
}

while true; do
  touch "$NEXT"
  mapfile -t changed < <(list_changed)
  mv "$NEXT" "$STAMP"
  if ((${#changed[@]} > 0)); then
    sleep "$SETTLE_SECONDS"
    now="$(date +%s)"
    for file in "${changed[@]}"; do
      rel="${file#"$ROOT"/}"
      if ((now - ${last_reported[$rel]:-0} >= REPEAT_GAP_SECONDS)); then
        echo "SAVED $rel"
        last_reported[$rel]=$now
      fi
    done
  fi
  sleep "$POLL_SECONDS"
done
