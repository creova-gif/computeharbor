#!/usr/bin/env python3
"""Render Berth Mark PNGs deterministically from the canonical geometry.

Geometry matches berth-mark.svg (viewBox 128). Sizes < 32px use the
small-size variant (node dropped), matching berth-mark-favicon.svg.

Usage: python3 docs/brand/render_mark.py
Requires: Pillow (dev environment only; outputs are checked in).
"""

from __future__ import annotations

from pathlib import Path

from PIL import Image, ImageDraw

OUT = Path(__file__).parent
VIEWBOX = 128.0
PATINA = "#2E7D6B"
COPPER = "#B26A3B"
BASALT = "#131917"
SUPERSAMPLE = 4

# (name, size_px, dark_tile, small_variant)
TARGETS = [
    ("favicon-16", 16, False, True),
    ("favicon-24", 24, False, True),
    ("favicon-32", 32, False, False),
    ("favicon-48", 48, False, False),
    ("icon-64-dark", 64, True, False),
    ("apple-touch-icon-180", 180, True, False),
    ("icon-512", 512, False, False),
]


def render(size: int, dark_tile: bool, small: bool) -> Image.Image:
    hi = size * SUPERSAMPLE
    img = Image.new("RGBA", (hi, hi), (0, 0, 0, 0))
    if dark_tile:
        radius = int(hi * 0.18)
        ImageDraw.Draw(img).rounded_rectangle(
            [0, 0, hi - 1, hi - 1], radius=radius, fill=BASALT
        )
    d = ImageDraw.Draw(img)
    s = hi / VIEWBOX

    def rect(x: float, y: float, w: float, h: float, color: str) -> None:
        d.rectangle([x * s, y * s, (x + w) * s, (y + h) * s], fill=color)

    mark = "#F2EEE3" if dark_tile else PATINA
    # Wall: C-bracket stroke 27/128 of canvas, open side faces the lane.
    w = 27 * s
    d.line([(66 * s, 26 * s), (26 * s, 26 * s), (26 * s, 102 * s), (66 * s, 102 * s)],
           fill=mark, width=int(w), joint="curve")
    if not small:
        rect(44, 49, 33, 33, mark)  # workload node
    rect(72, 56, 33, 17, mark)    # lane
    rect(105, 51, 15, 27, COPPER)  # checkpoint tick
    return img.resize((size, size), Image.LANCZOS)


def main() -> None:
    for name, size, dark, small in TARGETS:
        out = OUT / f"{name}.png"
        render(size, dark, small).save(out, "PNG")
        print(f"wrote {out.name} ({size}px)")


if __name__ == "__main__":
    main()
