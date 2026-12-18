"""km.sys branded pages for the course PDF: the cover and the dark unit openers.

The look follows kudakwashem.is-a.dev: a thin "chrome" bar with the KM mark and a request line,
a short red rule, light Plex Sans headlines with a red cursor, and tracked Plex Mono labels.
"""

import html
from pathlib import Path

BRAND_DIR = Path(__file__).resolve().parent / "brand"
SITE = "kudakwashem.is-a.dev"
TITLE = "Go for Enterprise Software"
GO_VERSION = "1.27"
EDITION = "2026.12"
LEDE = ("From a first program to production systems: the language in depth, then testing, concurrency, "
        "performance, services, data, gRPC, events, cloud-native delivery and distributed systems.")
LAYERS = (
    ("CORE", "Units 0–5", "Workflow, types, composite data, functions, interfaces, errors and packages.", 6),
    ("QUALITY", "Units 6–10", "Testing, concurrency, generics, iterators and performance.", 5),
    ("SERVICES", "Units 11–15", "HTTP, the data layer, production APIs, gRPC and events.", 5),
    ("SYSTEMS", "Units 16–18", "Cloud-native delivery, distributed systems and the capstone.", 3),
)
WIDEST_LAYER = 6


def logo(css_class):
    svg = (BRAND_DIR / "km-logo.svg").read_text(encoding="utf-8")
    return svg.replace("<svg ", f'<svg class="{css_class}" ', 1)


def chrome(path, pills):
    pill_html = "".join(f'<span class="pill">{html.escape(p)}</span>' for p in pills)
    return (
        '<div class="chrome"><div class="left">'
        f'{logo("logo")}<span class="brand">KM.SYS</span><span class="sep"></span>'
        f'<span>GET {html.escape(path)}</span><span class="ok">200</span></div>'
        f'<div class="right">{pill_html}</div></div>'
    )


def cover(unit_count, task_count):
    rows = "".join(
        f'<div class="row"><span class="id">{name} · {span}</span><span>{html.escape(desc)}</span>'
        f'<span class="bar"><i style="width:{units / WIDEST_LAYER:.0%}"></i></span></div>'
        for name, span, desc, units in LAYERS
    )
    return (
        '<section class="dark-page cover">'
        + chrome("/courses/go", [f"GO {GO_VERSION}", f"{unit_count} UNITS"])
        + '<div class="red-rule"></div>'
        + logo("mark")
        + f'<div class="title"><h1>{TITLE}<span class="cursor"></span></h1>'
        f'<p class="sub">Course notes · practice · go {GO_VERSION}</p>'
        f'<p class="lede">{html.escape(LEDE)}</p></div>'
        f'<div class="map"><div class="head"><span>System map</span><span>{unit_count} units · {task_count} tasks</span></div>{rows}</div>'
        f'<div class="dark-foot"><span>{SITE.upper()}</span><span>KM.SYS · EDITION {EDITION}</span></div>'
        "</section>"
    )


def opener(unit, head):
    """A dark page that opens a unit. head holds title, outcome_html, table_html, task_count."""
    number = f"{unit['number']:02d}"
    return (
        f'<section class="dark-page opener" id="{unit["id"]}-notes">'
        + chrome(f"/courses/go/units/{number}", [f"UNIT {number} / {unit['last']:02d}"])
        + f'<div class="ghost">{number}</div><div class="body">'
        f'<span class="eyebrow">Unit {number}</span><h1>{head["title"]}</h1>'
        f'{head["outcome_html"]}{head["table_html"]}</div>'
        f'<div class="dark-foot"><span>UNIT {number} · {head["task_count"]} TASKS</span><span>KM.SYS</span></div>'
        "</section>"
    )
