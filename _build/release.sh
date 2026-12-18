#!/usr/bin/env bash
# Publish a release of the course: rebuild the course PDF and course.json, then
# create a GitHub release with both PDFs attached under stable names. The
# download links in README.md and on kudakwashem.is-a.dev use
# releases/latest/download/<name>, so they always serve the newest release.
#
# Usage: _build/release.sh v1.2.0
# Needs: python3 (markdown, pygments), google-chrome, pdfinfo, git, gh (signed in).
set -euo pipefail

version="${1:-}"
if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "usage: _build/release.sh vMAJOR.MINOR.PATCH (for example v1.2.0)" >&2
  exit 1
fi

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

course_pdf="Go for Enterprise Software [Course Notes].pdf"
crash_pdf="Go Crash Course [Study Notes].pdf"
site="https://kudakwashem.is-a.dev/courses/go"

python3 _build/build_pdf.py
python3 _build/make_manifest.py

# The PDF must match what is on GitHub, so refuse to release uncommitted or
# unpushed changes. course.json counts: a new page count shows up there.
if [[ -n "$(git status --porcelain --untracked-files=no)" ]]; then
  echo "Uncommitted changes (course.json included). Commit and push them, then run this again." >&2
  git status --short --untracked-files=no >&2
  exit 1
fi
git fetch --quiet origin main
if [[ "$(git rev-parse HEAD)" != "$(git rev-parse origin/main)" ]]; then
  echo "HEAD is not origin/main. Push your commits (or pull), then run this again." >&2
  exit 1
fi

stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
cp "$course_pdf" "$stage/go-for-enterprise-software.pdf"
cp "$crash_pdf" "$stage/go-crash-course.pdf"

pages() { pdfinfo "$1" | awk '/^Pages:/ {print $2}'; }

gh release create "$version" "$stage/go-for-enterprise-software.pdf" "$stage/go-crash-course.pdf" \
  --target main \
  --title "Go for Enterprise Software $version" \
  --notes "Course notes ($(pages "$course_pdf") pages) and the Go crash course ($(pages "$crash_pdf") pages). Read the course online at $site."
