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


def render(
    size: int,
    dark_tile: bool,
    small: bool,
    supersample: int = SUPERSAMPLE,
    mark_color: str | None = None,
) -> Image.Image:
    hi = size * supersample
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

    mark = mark_color or ("#F2EEE3" if dark_tile else PATINA)
    # Wall: C-bracket stroke 27/128 of canvas, open side faces the lane.
    w = 27 * s
    d.line([(66 * s, 26 * s), (26 * s, 26 * s), (26 * s, 102 * s), (66 * s, 102 * s)],
           fill=mark, width=int(w), joint="curve")
    if not small:
        rect(44, 49, 33, 33, mark)  # workload node
    rect(72, 56, 33, 17, mark)    # lane
    rect(105, 51, 15, 27, COPPER)  # checkpoint tick
    return img.resize((size, size), Image.Resampling.LANCZOS)


def render_og(width: int = 1200, height: int = 630) -> Image.Image:
    """1200x630 og:image tile: basalt field, light-variant mark left-docked."""
    img = Image.new("RGB", (width * SUPERSAMPLE, height * SUPERSAMPLE), BASALT)
    pad = int(height * SUPERSAMPLE * 0.15)
    mark = render(
        height * SUPERSAMPLE - 2 * pad,
        dark_tile=False,
        small=False,
        supersample=1,
        mark_color="#F2EEE3",
    )
    img.paste(mark, (pad, pad), mark)
    # Lane continuation: berth line extends right in fog-dark, copper
    # checkpoint tick berthed at ~70% width — "unbroken line" motif.
    d = ImageDraw.Draw(img)
    s = mark.height / VIEWBOX
    lane_y0, lane_y1 = pad + int(56 * s), pad + int(73 * s)
    lane_x0, lane_x1 = pad + mark.width, width * SUPERSAMPLE - pad
    d.rectangle([lane_x0, lane_y0, lane_x1, lane_y1], fill="#2C3833")
    tick_w, tick_h = int(15 * s), int(27 * s)
    tick_x = int(width * SUPERSAMPLE * 0.70)
    d.rectangle(
        [tick_x, pad + int(51 * s), tick_x + tick_w, pad + int(51 * s) + tick_h],
        fill=COPPER,
    )
    return img.resize((width, height), Image.Resampling.LANCZOS)


def main() -> None:
    for name, size, dark, small in TARGETS:
        out = OUT / f"{name}.png"
        render(size, dark, small).save(out, "PNG")
        print(f"wrote {out.name} ({size}px)")
    og = OUT / "og-image-1200x630.png"
    render_og().save(og, "PNG")
    print(f"wrote {og.name} (1200x630)")


if __name__ == "__main__":
    main()
