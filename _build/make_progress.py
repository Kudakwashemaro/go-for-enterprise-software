"""Rebuild PROGRESS.md's task table from _build/units/*.tasks.tsv.

Scores already recorded in PROGRESS.md are kept, and so is the marking log.
Run from anywhere:  python3 _build/make_progress.py
"""

import csv
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
PROGRESS = ROOT / "PROGRESS.md"
ROW = re.compile(r"^\| (\S+) \| (.*?) \| (.*?) \| (.*?) \| (.*?) \|$")
HEADER = """# Progress

Claude updates this file after each marking. Status: ⬜ not started ·
🔁 redo (under 7) · ✅ passed (7 or more). "Best" is the best score so far.

## Tasks
"""
LOG_INTRO = """## Marking log

Newest first. One line each: date, task, score, the main point.

| Date | Task | Score | Note |
|------|------|-------|------|
"""


def existing_scores(text):
    scores = {}
    for line in text.splitlines():
        match = ROW.match(line)
        if match and match.group(1) not in ("Task", "Date") and not match.group(1).startswith("-"):
            task, _title, status, best, last = match.groups()
            scores[task] = (status, best, last)
    return scores


def existing_log(text):
    if "## Marking log" not in text:
        return []
    log_part = text.split("## Marking log", 1)[1]
    return [line for line in log_part.splitlines()
            if line.startswith("| ") and not line.startswith("| Date") and not line.startswith("|--")]


def unit_tables(scores):
    out = []
    for tsv in sorted((ROOT / "_build" / "units").glob("*.tasks.tsv")):
        unit = tsv.name[:2]
        folder = next(ROOT.glob(f"{unit}-*"), None)
        title = folder.name if folder else unit
        out += [f"\n### Unit {int(unit)} · `{title}/`\n", "| Task | Title | Status | Best | Last marked |",
                "|------|-------|--------|------|-------------|"]
        with tsv.open(encoding="utf-8", newline="") as handle:
            for row in csv.DictReader(handle, delimiter="\t"):
                status, best, last = scores.get(row["task"], ("⬜", "", ""))
                out.append(f"| {row['task']} | {row['title']} | {status} | {best} | {last} |")
    return out


def main():
    text = PROGRESS.read_text(encoding="utf-8") if PROGRESS.exists() else ""
    scores = existing_scores(text)
    log = existing_log(text)
    body = HEADER + "\n".join(unit_tables(scores)) + "\n\n" + LOG_INTRO + "\n".join(log)
    PROGRESS.write_text(body.rstrip() + "\n", encoding="utf-8")
    print(f"PROGRESS.md: {sum(1 for _ in (ROOT / '_build' / 'units').glob('*.tasks.tsv'))} units")


if __name__ == "__main__":
    main()
