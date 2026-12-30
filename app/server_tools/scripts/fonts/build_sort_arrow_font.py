"""build_sort_arrow_font.py
Draw the Sort by arrow for both plain input text and dropdown rows.
Ship frontend/fonts/ separately alongside dist/ so the same-origin URL resolves.
Rebuild with python3 -m venv /tmp/fontgen && /tmp/fontgen/bin/pip install fonttools brotli
then /tmp/fontgen/bin/python app/server_tools/scripts/fonts/build_sort_arrow_font.py
"""
from pathlib import Path

OUTPUT = Path(__file__).resolve().parents[3] / "frontend/fonts/filterest-sort-arrow.woff2"
UNITS = 1000
SHAFT_CENTRE_EM = 0.33
ADVANCE = 800
BEARING = 50
STROKE = 76
HEAD_HEIGHT = 170
FAMILY = "Filterest Sort Arrow"
CHARACTERS = {0x2192: "arrowright"}
NAMES = {
    0: "Copyright 2026 The Filterest Project Authors",
    1: FAMILY,
    2: "Regular",
    3: "FilterestSortArrow-Regular-1.000",
    4: FAMILY,
    5: "Version 1.000",
    6: "FilterestSortArrow-Regular",
    13: "This Font Software is licensed under the SIL Open Font License, Version 1.1.",
    14: "https://openfontlicense.org/",
}


def arrow_points():
    """Trace one clockwise contour with a constant-width shaft and diagonal head."""
    y = round(SHAFT_CENTRE_EM * UNITS)
    tip = ADVANCE - BEARING
    half = STROKE // 2
    corner = round(half / 2**0.5)
    join = tip - half - 4 * corner
    back = tip - HEAD_HEIGHT
    return [
        (BEARING, y - half), (BEARING, y + half), (join, y + half),
        (back - 2 * corner, y + HEAD_HEIGHT - 2 * corner), (back, y + HEAD_HEIGHT),
        (tip, y), (back, y - HEAD_HEIGHT), (back - 2 * corner, y - HEAD_HEIGHT + 2 * corner),
        (join, y - half),
    ]


def build_font():
    """Write a single encoded glyph with the project copyright and OFL metadata."""
    from fontTools.fontBuilder import FontBuilder
    from fontTools.pens.ttGlyphPen import TTGlyphPen

    builder = FontBuilder(UNITS, isTTF=True)
    builder.setupGlyphOrder([".notdef", "arrowright"])
    builder.setupCharacterMap(CHARACTERS)
    pen = TTGlyphPen(None)
    first, *rest = arrow_points()
    pen.moveTo(first)
    for point in rest:
        pen.lineTo(point)
    pen.closePath()
    builder.setupGlyf({".notdef": TTGlyphPen(None).glyph(), "arrowright": pen.glyph()})
    builder.setupHorizontalMetrics({".notdef": (ADVANCE, 0), "arrowright": (ADVANCE, BEARING)})
    builder.setupHorizontalHeader(ascent=800, descent=-200)
    builder.setupNameTable(NAMES)
    builder.setupOS2(sTypoAscender=800, sTypoDescender=-200, usWinAscent=800, usWinDescent=200)
    builder.setupPost()
    builder.font.recalcTimestamp = False
    builder.font["head"].created = builder.font["head"].modified = 3850070400
    builder.font.flavor = "woff2"
    builder.save(OUTPUT)


if __name__ == "__main__":
    build_font()
