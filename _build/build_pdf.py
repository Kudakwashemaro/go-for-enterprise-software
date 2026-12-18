"""Build the course document: every unit's NOTES.md and README.md in one km.sys-branded PDF.

Run from anywhere:  python3 _build/build_pdf.py
Needs python-markdown, pygments and google-chrome (all installed).
Output: "Go for Enterprise Software [Course Notes].pdf" in the workbook root.
Styling lives in _build/course.css; the cover and unit openers in _build/brand_pages.py.
"""

import csv
import re
import subprocess
import sys
from pathlib import Path

import markdown
from markdown.extensions.toc import slugify as default_slugify

import brand_pages

ROOT = Path(__file__).resolve().parent.parent
BUILD = ROOT / "_build"
OUT_DIR = BUILD / "out"
PDF_NAME = "Go for Enterprise Software [Course Notes].pdf"
UNIT_DIR_PATTERN = re.compile(r"^(\d\d)-[a-z0-9-]+$")
LIST_ITEM = re.compile(r"^\s*([-*+]|\d+\.)\s")
FENCE = re.compile(r"^(\s*)(`{3,}|~{3,})\s*([\w+-]*)\s*$")
LABEL_HEADS = ("Before you start", "Watch", "Read", "Key points", "If you get stuck", "Check yourself")
EXTENSIONS = ["tables", "fenced_code", "codehilite", "toc", "sane_lists", "md_in_html", "attr_list"]


def unit_folders():
    folders = [p for p in ROOT.iterdir() if p.is_dir() and UNIT_DIR_PATTERN.match(p.name)]
    return sorted(folders, key=lambda p: p.name)


def starts_list(line, previous):
    """A list item right under a paragraph line needs a blank line first, or Markdown joins them."""
    return bool(LIST_ITEM.match(line)) and previous.strip() != "" and not previous[:1].isspace() \
        and not LIST_ITEM.match(previous) and not previous.lstrip().startswith("|")


def tag_fences(text):
    """Give every fenced block a language class, so CSS can tell code (dark) from output (light).

    Outside fences, also open a blank line before a list that follows a paragraph line directly.
    """
    lines, open_fence = [], None
    for line in text.splitlines():
        match = FENCE.match(line)
        if open_fence is None and not match and lines and starts_list(line, lines[-1]):
            lines.append("")
        if match and open_fence is None:
            indent, marker, lang = match.groups()
            lang = lang.lower() or "none"
            lexer = "text" if lang == "none" else lang
            open_fence = marker
            line = f"{indent}{marker}{{ .{lexer} .lang-{lang} }}"
        elif match and not match.group(3) and match.group(2).startswith(open_fence):
            open_fence = None
        lines.append(line)
    return "\n".join(lines) + "\n"


def render(text, prefix):
    def slugify(value, separator):
        return prefix + default_slugify(value, separator)

    md = markdown.Markdown(
        extensions=EXTENSIONS,
        extension_configs={"toc": {"slugify": slugify}, "codehilite": {"guess_lang": False, "css_class": "hl"}},
    )
    return polish(md.convert(tag_fences(text)))


def polish(body):
    body = re.sub(r"<p>(Output|OUTPUT|Output \(.*?\)):</p>", r'<p class="label">\1</p>', body)
    body = re.sub(r"<li>(\s*<p>)?\[[ xX]\] ", r'<li class="task">\1', body)
    body = body.replace("★", '<span class="star">★</span>').replace("<details>", "<details open>")
    for head in LABEL_HEADS:
        body = re.sub(rf'<h2 id="([^"]+)">{re.escape(head)}</h2>', rf'<h2 class="label-head" id="\1">{head}</h2>', body)
    return body


def rewrite_unit_links(body, unit_id, doc, all_units):
    """Point links between unit files, and to their sections, at anchors inside the PDF.

    Headings get ids prefixed with the unit and document ("u03-notes-2-defer"), so a
    section link such as "#2-defer" or "../03-functions/NOTES.md#2-defer" gets the same prefix.
    """
    body = re.sub(r'href="#([^"]+)"', rf'href="#{unit_id}-{doc}-\1"', body)
    folders = {"": unit_id} | {f"../{other.name}/": "u" + other.name[:2] for other in all_units}
    for folder, target in folders.items():
        for name, part in (("NOTES.md", "notes"), ("README.md", "practice")):
            body = re.sub(rf'href="{re.escape(folder + name)}#([^"]+)"', rf'href="#{target}-{part}-\1"', body)
            body = body.replace(f'href="{folder}{name}"', f'href="#{target}-{part}"')
        if folder:
            body = body.replace(f'href="{folder}"', f'href="#{target}-notes"')
    return body


def split_head(body):
    """Take the unit's h1, outcome blockquote and summary table off the top of the notes."""
    first_h2 = body.find("<h2")
    top, rest = body[:first_h2], body[first_h2:]
    title = re.search(r"<h1[^>]*>(.*?)</h1>", top, re.S)
    outcome = re.search(r"<blockquote>.*?</blockquote>", top, re.S)
    table = re.search(r"<table>.*?</table>", top, re.S)
    head = {
        "title": re.sub(r"^Unit \d+ · ", "", title.group(1)) if title else "",
        "outcome_html": outcome.group(0) if outcome else "",
        "table_html": table.group(0) if table else "",
    }
    # Anything else above the first section (an intro paragraph under the table) stays in the body.
    extra = top
    for match in (title, outcome, table):
        if match:
            extra = extra.replace(match.group(0), "", 1)
    return head, extra.strip() + rest


def task_count(number):
    path = BUILD / "units" / f"{number:02d}.tasks.tsv"
    return len(read_tsv(path)) if path.exists() else 0


def unit_section(folder, all_units):
    number, unit_id = int(folder.name[:2]), "u" + folder.name[:2]
    unit = {"number": number, "id": unit_id, "last": int(all_units[-1].name[:2])}
    notes = render((folder / "NOTES.md").read_text(encoding="utf-8"), f"{unit_id}-notes-")
    head, notes_body = split_head(rewrite_unit_links(notes, unit_id, "notes", all_units))
    head["task_count"] = task_count(number)
    practice = render((folder / "README.md").read_text(encoding="utf-8"), f"{unit_id}-practice-")
    practice = rewrite_unit_links(practice, unit_id, "practice", all_units)
    practice = re.sub(r"<h1[^>]*>.*?</h1>", "<h1>Practice</h1>", practice, count=1, flags=re.S)
    eyebrow = f'<span class="eyebrow">Unit {number:02d} · {head["title"]}</span>'
    return (
        brand_pages.opener(unit, head)
        + f'<section class="unit-notes" id="{unit_id}-notes-body">{notes_body}</section>'
        + f'<section class="unit-practice" id="{unit_id}-practice">{eyebrow}{practice}</section>'
    )


def contents(all_units):
    rows = []
    for folder in all_units:
        unit_id = "u" + folder.name[:2]
        title = re.search(r"^# (.+)$", (folder / "NOTES.md").read_text(encoding="utf-8"), re.M).group(1)
        title = re.sub(r"^Unit \d+ · ", "", title)
        rows.append(
            f'<div class="row"><span class="id">U{folder.name[:2]}</span>'
            f'<span class="name"><a href="#{unit_id}-notes">{title}</a></span>'
            f'<span class="links"><a href="#{unit_id}-notes">notes</a><a href="#{unit_id}-practice">practice</a></span></div>'
        )
    for anchor, letter, name in (("app-videos", "A", "Video index"), ("app-coverage", "B", "Coverage map")):
        rows.append(f'<div class="row"><span class="id">APP {letter}</span>'
                    f'<span class="name"><a href="#{anchor}">{name}</a></span><span class="links"></span></div>')
    return '<section class="contents"><span class="eyebrow">Index</span><h1>Contents</h1>' + "".join(rows) + "</section>"


def read_tsv(path):
    with path.open(encoding="utf-8", newline="") as handle:
        return list(csv.DictReader(handle, delimiter="\t"))


def appendix(anchor, letter, markdown_text):
    body = render(markdown_text, f"{anchor}-")
    return f'<section class="appendix-page" id="{anchor}"><span class="eyebrow">Appendix {letter}</span>{body}</section>'


def video_index():
    lines = ["# Video index", "", "| Unit | Video | Who | Length |", "|------|-------|-----|--------|"]
    for row in read_tsv(ROOT / ".claude" / "reference" / "videos.tsv"):
        title = row["title"].replace("|", "\\|")
        lines.append(f"| {row['unit']} | [{title}]({row['url']}) | {row['speaker/channel']} | {row['length']} |")
    return appendix("app-videos", "A", "\n".join(lines))


def coverage_map():
    lines = ["# Coverage map", "", "Every GO7 lecture topic, and where this course covers it.", "",
             "| Item | Covered in |", "|------|------------|"]
    for tsv in sorted((BUILD / "units").glob("*.coverage.tsv")):
        for row in read_tsv(tsv):
            if row["source"] == "GO7":
                where = row["where"].split("#")[0].replace("/NOTES.md", "").replace("/README.md", " (practice)")
                lines.append(f"| {row['item'].replace('|', '/')} | {where} |")
    return appendix("app-coverage", "B", "\n".join(lines))


def build_html():
    all_units = unit_folders()
    tasks = sum(task_count(int(f.name[:2])) for f in all_units)
    about = render((BUILD / "front.md").read_text(encoding="utf-8"), "front-")
    css = (BUILD / "course.css").read_text(encoding="utf-8")
    body = [brand_pages.cover(len(all_units), tasks), contents(all_units),
            f'<section class="about"><span class="eyebrow">Readme</span>{about}</section>']
    body += [unit_section(folder, all_units) for folder in all_units]
    body += [video_index(), coverage_map()]
    return (
        '<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">'
        f"<title>Go for Enterprise Software · Course Notes · km.sys</title><style>{css}</style></head>"
        f'<body>{"".join(body)}</body></html>'
    )


def main():
    OUT_DIR.mkdir(exist_ok=True)
    html_path = OUT_DIR / "course.html"
    html_path.write_text(build_html(), encoding="utf-8")
    pdf_path = ROOT / PDF_NAME
    result = subprocess.run(
        ["google-chrome", "--headless", "--disable-gpu", "--no-pdf-header-footer",
         f"--print-to-pdf={pdf_path}", html_path.as_uri()],
        capture_output=True, text=True, check=False,
    )
    if result.returncode != 0 or not pdf_path.exists():
        sys.exit(f"chrome failed:\n{result.stderr}")
    print(f"wrote {pdf_path} ({pdf_path.stat().st_size // 1024} KiB)")


if __name__ == "__main__":
    main()
