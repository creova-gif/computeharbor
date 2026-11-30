"""Deterministic checks for the ComputeHarbor brand token set (docs/brand/)."""

from __future__ import annotations

import json
import re
import xml.etree.ElementTree as ET
from pathlib import Path
from typing import Any, cast

BRAND_DIR = Path(__file__).resolve().parents[2] / "docs" / "brand"
HEX_RE = re.compile(r"#[0-9A-Fa-f]{6}\b")
CSS_VAR_RE = re.compile(r"--ch-([a-z0-9-]+):\s*([^;]+);")

EXPECTED_STATES = {"QUEUED", "RUNNING", "CHECKPOINTING", "MIGRATING", "COMPLETED", "FAILED"}


def _tokens() -> dict[str, Any]:
    return cast(dict[str, Any], json.loads((BRAND_DIR / "tokens.json").read_text()))


def _flat_json_hexes() -> set[str]:
    return {m.upper() for m in HEX_RE.findall(json.dumps(_tokens()))}


def test_tokens_json_covers_all_job_states() -> None:
    state_map = _tokens()["stateMap"]
    assert isinstance(state_map, dict)
    assert set(state_map) == EXPECTED_STATES


def test_css_color_values_match_json() -> None:
    css = (BRAND_DIR / "tokens.css").read_text()
    css_hexes = {m.upper() for m in HEX_RE.findall(css)}
    assert css_hexes == _flat_json_hexes()


def test_css_state_colors_match_json() -> None:
    state = cast(dict[str, str], _tokens()["color"]["state"])
    css = (BRAND_DIR / "tokens.css").read_text()
    vars_ = dict(CSS_VAR_RE.findall(css))
    for name, hex_value in state.items():
        assert vars_[f"state-{name}"] == hex_value


def test_svgs_are_well_formed_and_on_palette() -> None:
    palette = _flat_json_hexes()
    for path in sorted(BRAND_DIR.glob("*.svg")):
        root = ET.parse(path).getroot()
        assert root.tag.endswith("svg")
        colors = [
            color
            for el in root.iter()
            if el is not root
            for key in ("fill", "stroke")
            if (color := el.attrib.get(key)) is not None and color != "none"
        ]
        assert colors, f"{path.name} has no shapes"
        for color in colors:
            assert color.upper() in palette, f"{path.name} uses off-palette {color}"


def test_mono_variant_uses_a_single_color() -> None:
    svg = (BRAND_DIR / "berth-mark-mono.svg").read_text()
    assert {m.upper() for m in HEX_RE.findall(svg)} == {"#1C2624"}


def test_generated_pngs_exist_with_expected_dimensions() -> None:
    expected = {
        "favicon-16.png": (16, 16),
        "favicon-24.png": (24, 24),
        "favicon-32.png": (32, 32),
        "favicon-48.png": (48, 48),
        "icon-64-dark.png": (64, 64),
        "apple-touch-icon-180.png": (180, 180),
        "icon-512.png": (512, 512),
        "og-image-1200x630.png": (1200, 630),
    }
    for name, dims in expected.items():
        data = (BRAND_DIR / name).read_bytes()
        assert data[:8] == b"\x89PNG\r\n\x1a\n", f"{name} is not a PNG"
        width, height = int.from_bytes(data[16:20], "big"), int.from_bytes(data[20:24], "big")
        assert (width, height) == dims, f"{name} is {width}x{height}, want {dims}"


def test_favicon_variant_drops_the_node() -> None:
    full = (BRAND_DIR / "berth-mark.svg").read_text()
    small = (BRAND_DIR / "berth-mark-favicon.svg").read_text()
    # The node is the 33px square rect absent from the small-size variant.
    assert 'width="33" height="33"' in full
    assert 'width="33" height="33"' not in small
