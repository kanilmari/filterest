"""test_sort_arrow_font.py
Check the small same-origin sort arrow and its licence.
Connect the shipped WOFF2 file to its single-character generator.
Keep these checks independent of optional font build dependencies.
"""
import ast
from pathlib import Path

APP = Path(__file__).resolve().parents[2]
FONTS = APP / "frontend/fonts"


def test_arrow_asset_and_license():
    font = (FONTS / "filterest-sort-arrow.woff2").read_bytes()
    assert font.startswith(b"wOF2") and len(font) < 4096
    license_text = (FONTS / "OFL.txt").read_text()
    assert "SIL OPEN FONT LICENSE Version 1.1" in license_text
    assert "Copyright 2026 The Filterest Project Authors" in license_text


def test_generator_limits_character_map_and_embeds_license():
    source = (APP / "server_tools/scripts/fonts/build_sort_arrow_font.py").read_text()
    tables = {node.targets[0].id: node.value for node in ast.parse(source).body
              if isinstance(node, ast.Assign)}
    assert ast.literal_eval(tables["CHARACTERS"]) == {0x2192: "arrowright"}
    assert 'setupGlyphOrder([".notdef", "arrowright"])' in source
    names = {key.value: value for key, value in zip(tables["NAMES"].keys, tables["NAMES"].values)}
    assert names[0].value == "Copyright 2026 The Filterest Project Authors"
    assert "SIL Open Font License, Version 1.1" in names[13].value
    assert names[14].value == "https://openfontlicense.org/"
    assert "setupNameTable(NAMES)" in source
