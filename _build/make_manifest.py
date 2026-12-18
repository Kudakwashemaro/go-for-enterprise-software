"""Write course.json: the index the km.sys site reads to build its /courses/go pages.

Run from anywhere:  python3 _build/make_manifest.py
The site fetches this file, then each unit's NOTES.md and README.md, from GitHub at build time.
Unit titles and outcomes come from each NOTES.md; task counts from _build/units/NN.tasks.tsv;
layers, title and edition from brand_pages.py, so the PDF cover and the site never disagree.
"""

import csv
import json
import re
import subprocess
from collections import Counter
from pathlib import Path

import brand_pages

ROOT = Path(__file__).resolve().parent.parent
BUILD = ROOT / "_build"
MANIFEST = ROOT / "course.json"
REPO = "Kudakwashemaro/go-for-enterprise-software"
BRANCH = "main"
UNIT_DIR = re.compile(r"^(\d\d)-[a-z0-9-]+$")
UNIT_TITLE = re.compile(r"^# Unit \d+ · (.+)$")
VIDEOS = ".claude/reference/videos.tsv"
DOWNLOADS = (
    # (id, title, release asset name, local file it is built as, description)
    ("course", "Course notes", "go-for-enterprise-software.pdf", "Go for Enterprise Software [Course Notes].pdf",
     "Every unit's notes and practice in one file, with a video index and a coverage map."),
    ("crash-course", "Go crash course", "go-crash-course.pdf", "Go Crash Course [Study Notes].pdf",
     "The language, spec chapter by spec chapter. Units 0–9 cite its pages."),
)


def unit_head(notes):
    """The unit title from the NOTES.md h1, and the outcome from the blockquote under it."""
    lines = notes.read_text(encoding="utf-8").splitlines()
    match = UNIT_TITLE.match(lines[0])
    if not match:
        raise SystemExit(f"{notes}: first line should be '# Unit N · Title'")
    outcome = []
    for line in lines[1:]:
        if line.startswith(">"):
            outcome.append(line.lstrip("> ").strip())
        elif outcome:
            break
    return match.group(1), " ".join(outcome)


def task_kinds(number):
    path = BUILD / "units" / f"{number}.tasks.tsv"
    with path.open(encoding="utf-8") as f:
        return Counter(row["kind"] for row in csv.DictReader(f, delimiter="\t"))


def pdf_pages(path):
    try:
        info = subprocess.run(["pdfinfo", str(path)], capture_output=True, text=True, check=True).stdout
    except (OSError, subprocess.CalledProcessError):
        return None
    match = re.search(r"^Pages:\s+(\d+)", info, re.MULTILINE)
    return int(match.group(1)) if match else None


def downloads():
    base = f"https://github.com/{REPO}/releases/latest/download"
    items = []
    for key, title, asset, local, description in DOWNLOADS:
        path = ROOT / local
        items.append({
            "id": key,
            "title": title,
            "description": description,
            "file": asset,
            "url": f"{base}/{asset}",
            "pages": pdf_pages(path) if path.exists() else None,
            # Rounded, so a rebuild that only changes the PDF's timestamp leaves course.json as it was.
            "size": f"{path.stat().st_size / 1_000_000:.1f} MB" if path.exists() else None,
        })
    return items


def units_and_layers():
    folders = sorted(p for p in ROOT.iterdir() if p.is_dir() and UNIT_DIR.match(p.name))
    units, layers, start = [], [], 0
    for name, span, summary, count in brand_pages.LAYERS:
        layer_id = name.lower()
        members = folders[start:start + count]
        start += count
        layers.append({"id": layer_id, "name": name.title(), "span": span, "summary": summary,
                       "units": [f.name[:2] for f in members]})
        for folder in members:
            title, outcome = unit_head(folder / "NOTES.md")
            kinds = task_kinds(folder.name[:2])
            units.append({
                "id": folder.name[:2],
                "number": int(folder.name[:2]),
                "folder": folder.name,
                "title": title,
                "layer": layer_id,
                "outcome": outcome,
                "tasks": sum(kinds.values()),
                "taskKinds": dict(sorted(kinds.items())),
            })
    if start != len(folders):
        raise SystemExit(f"brand_pages.LAYERS covers {start} units, but there are {len(folders)} unit folders")
    return units, layers


def main():
    units, layers = units_and_layers()
    manifest = {
        "title": brand_pages.TITLE,
        "lede": brand_pages.LEDE,
        "go": brand_pages.GO_VERSION,
        "edition": brand_pages.EDITION,
        "repo": REPO,
        "branch": BRANCH,
        "guide": "README.md",
        "videos": VIDEOS,
        "taskCount": sum(u["tasks"] for u in units),
        "downloads": downloads(),
        "layers": layers,
        "units": units,
    }
    MANIFEST.write_text(json.dumps(manifest, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    print(f"course.json: {len(units)} units, {manifest['taskCount']} tasks")


if __name__ == "__main__":
    main()
