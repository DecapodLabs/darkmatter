#!/usr/bin/env python3
"""Render the canonical Darkmatter hero banner (docs/images/darkmatter.png).

Verifies exact SHA-256 digests of the official Decapod Labs wordmark
(assets/logo-b.png) and Darkmatter mark (assets/icons/darkmatter-mark.png)
before compositing a 1280x640 Obsidian (#090D16) and Electric Observatory Blue
(#38BDF8) hero banner.
"""

from __future__ import annotations

import argparse
import hashlib
import math
import subprocess
import sys
from pathlib import Path
from typing import Iterable, Tuple

from PIL import Image, ImageChops, ImageDraw, ImageFilter, ImageFont

WIDTH = 1280
HEIGHT = 640

EXPECTED_LOGO_B_SHA256 = (
    "59ffd1daee89d8270555c06643f3856a895a184ef1f11f14cc3adce95464e640"
)
EXPECTED_DARKMATTER_MARK_SHA256 = (
    "27f9e43880caf9e19b7cadd11bef0643f2b80272a964ca2cc43ef6ebfce779e5"
)

BG_HEX = "#090D16"
BG_RGB = (9, 13, 22)
ELECTRIC_BLUE = (56, 189, 248)
ELECTRIC_BLUE_HI = (96, 165, 250)
INK_PRIMARY = (244, 247, 252, 255)
INK_SECONDARY = (190, 206, 226, 255)


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def verify_sha256(label: str, data: bytes, expected: str) -> None:
    actual = sha256_bytes(data)
    if actual != expected:
        raise SystemExit(
            f"SHA-256 verification failed for {label}: "
            f"expected {expected}, got {actual}"
        )


def load_verified_asset(
    label: str,
    expected_sha256: str,
    direct_path: Path | None,
    site_repo: Path | None,
    git_relpath: str,
) -> Image.Image:
    raw: bytes
    if site_repo is not None:
        proc = subprocess.run(
            ["git", "-C", str(site_repo), "show", f"origin/main:{git_relpath}"],
            check=True,
            capture_output=True,
        )
        raw = proc.stdout
    elif direct_path is not None and direct_path.is_file():
        raw = direct_path.read_bytes()
    else:
        raise SystemExit(
            f"Missing canonical brand asset {label}: provide {direct_path} or --site-repo"
        )

    verify_sha256(label, raw, expected_sha256)
    from io import BytesIO

    return Image.open(BytesIO(raw))


def load_font(candidates: Iterable[Tuple[str, int]], size: int) -> ImageFont.FreeTypeFont:
    for path_str, index in candidates:
        p = Path(path_str)
        if p.is_file():
            try:
                return ImageFont.truetype(str(p), size=size, index=index)
            except OSError:
                continue
    return ImageFont.load_default()


def build_background(width: int, height: int) -> Image.Image:
    """Obsidian #090D16 backdrop with subtle radial depth and restrained #38BDF8 accents."""
    base = Image.new("RGBA", (width, height), BG_RGB + (255,))

    # Subtle radial observatory glow centered around the emblem on the right
    glow = Image.new("RGBA", (width, height), (0, 0, 0, 0))
    gdraw = ImageDraw.Draw(glow)
    cx, cy = 968, 320
    for radius, alpha, col in [
        (370, 12, (30, 82, 138)),
        (290, 16, (38, 120, 178)),
        (210, 22, ELECTRIC_BLUE),
        (135, 24, ELECTRIC_BLUE_HI),
    ]:
        gdraw.ellipse(
            (cx - radius, cy - radius, cx + radius, cy + radius),
            fill=col + (alpha,),
        )
    glow = glow.filter(ImageFilter.GaussianBlur(radius=42))
    base = Image.alpha_composite(base, glow)

    # Very subtle secondary cool wash near top-left for depth
    left_wash = Image.new("RGBA", (width, height), (0, 0, 0, 0))
    ldraw = ImageDraw.Draw(left_wash)
    ldraw.ellipse((-180, -140, 520, 440), fill=(26, 62, 110, 18))
    left_wash = left_wash.filter(ImageFilter.GaussianBlur(radius=64))
    base = Image.alpha_composite(base, left_wash)

    # Restrained architectural grid & hairline framing
    grid = Image.new("RGBA", (width, height), (0, 0, 0, 0))
    draw = ImageDraw.Draw(grid)

    step = 64
    for x in range(step, width, step):
        alpha = 14 if x >= 640 else 9
        draw.line([(x, 28), (x, height - 28)], fill=ELECTRIC_BLUE + (alpha,), width=1)
    for y in range(step, height, step):
        draw.line([(28, y), (width - 28, y)], fill=ELECTRIC_BLUE + (11,), width=1)

    # Outer architectural frame & crisp corner registration marks
    pad = 28
    draw.rectangle(
        (pad, pad, width - pad, height - pad),
        outline=ELECTRIC_BLUE + (36,),
        width=1,
    )
    tick = 14
    for (tx, ty), (dx, dy) in [
        ((pad, pad), (1, 1)),
        ((width - pad, pad), (-1, 1)),
        ((pad, height - pad), (1, -1)),
        ((width - pad, height - pad), (-1, -1)),
    ]:
        draw.line([(tx, ty), (tx + dx * tick, ty)], fill=ELECTRIC_BLUE + (140,), width=2)
        draw.line([(tx, ty), (tx, ty + dy * tick)], fill=ELECTRIC_BLUE + (140,), width=2)

    # Subtle vertical architectural datum separating editorial text and emblem field
    draw.line([(720, 68), (720, height - 68)], fill=ELECTRIC_BLUE + (26,), width=1)

    # Concentric observatory reticle rings around right focal emblem
    for radius, alpha in [(226, 26), (176, 42)]:
        draw.ellipse(
            (cx - radius, cy - radius, cx + radius, cy + radius),
            outline=ELECTRIC_BLUE + (alpha,),
            width=1,
        )

    # Subtle cardinal ticks on outer reticle
    for angle_deg in range(0, 360, 45):
        rad = math.radians(angle_deg)
        r0 = 226
        r1 = 238 if angle_deg % 90 == 0 else 232
        x0 = cx + r0 * math.cos(rad)
        y0 = cy + r0 * math.sin(rad)
        x1 = cx + r1 * math.cos(rad)
        y1 = cy + r1 * math.sin(rad)
        draw.line([(x0, y0), (x1, y1)], fill=ELECTRIC_BLUE + (72,), width=1)

    # Three quiet constellation orbital nodes on the reticle perimeter
    for angle_deg, radius, nr in [(312, 226, 3.5), (42, 176, 2.8), (218, 226, 3.0)]:
        rad = math.radians(angle_deg)
        nx = cx + radius * math.cos(rad)
        ny = cy + radius * math.sin(rad)
        draw.ellipse(
            (nx - nr - 3, ny - nr - 3, nx + nr + 3, ny + nr + 3),
            fill=ELECTRIC_BLUE + (44,),
        )
        draw.ellipse(
            (nx - nr, ny - nr, nx + nr, ny + nr),
            fill=ELECTRIC_BLUE + (220,),
        )

    return Image.alpha_composite(base, grid)


def feather_square_emblem(mark: Image.Image, target_size: int) -> Image.Image:
    """Scale darkmatter-mark.png cleanly and smoothly feather its dark square edges."""
    rgba = mark.convert("RGBA").resize(
        (target_size, target_size), Image.Resampling.LANCZOS
    )
    mask = Image.new("L", (target_size, target_size), 0)
    px = mask.load()
    half = (target_size - 1) / 2.0
    inner_r = target_size * 0.36
    outer_r = target_size * 0.49
    for y in range(target_size):
        dy = y - half
        for x in range(target_size):
            dx = x - half
            dist = math.hypot(dx, dy)
            if dist <= inner_r:
                val = 255
            elif dist >= outer_r:
                val = 0
            else:
                t = (dist - inner_r) / (outer_r - inner_r)
                # Smoothstep ease-out fade into obsidian canvas
                s = 1.0 - (3.0 * t * t - 2.0 * t * t * t)
                val = max(0, min(255, int(round(s * 255.0))))
            px[x, y] = val

    existing_alpha = rgba.getchannel("A")
    rgba.putalpha(ImageChops.multiply(existing_alpha, mask))
    return rgba


def render_banner(logo_img: Image.Image, mark_img: Image.Image, out_path: Path) -> None:
    canvas = build_background(WIDTH, HEIGHT)

    # 1. Composite official Decapod Labs wordmark (logo-b.png), cropped tightly for alignment
    logo_rgba = logo_img.convert("RGBA")
    bbox = logo_rgba.getbbox()
    if bbox:
        logo_rgba = logo_rgba.crop(bbox)
    target_logo_h = 34
    scale = target_logo_h / logo_rgba.height
    target_logo_w = max(1, int(round(logo_rgba.width * scale)))
    logo_scaled = logo_rgba.resize(
        (target_logo_w, target_logo_h), Image.Resampling.LANCZOS
    )

    left_x = 84
    canvas.alpha_composite(logo_scaled, (left_x, 122))

    # 2. Composite official Darkmatter mark on right focal observatory axis
    emblem_size = 304
    emblem = feather_square_emblem(mark_img, emblem_size)
    emblem_x = 968 - emblem_size // 2
    emblem_y = 320 - emblem_size // 2
    canvas.alpha_composite(emblem, (emblem_x, emblem_y))

    # 3. Crisp typography on left editorial column
    draw = ImageDraw.Draw(canvas)
    title_font = load_font(
        [
            ("/System/Library/Fonts/Avenir Next.ttc", 0),  # Bold
            ("/System/Library/Fonts/HelveticaNeue.ttc", 1),  # Bold
            ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf", 0),
        ],
        size=82,
    )
    tagline_font = load_font(
        [
            ("/System/Library/Fonts/Avenir Next.ttc", 2),  # Demi Bold
            ("/System/Library/Fonts/HelveticaNeue.ttc", 10),  # Medium
            ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf", 0),
        ],
        size=32,
    )
    body_font = load_font(
        [
            ("/System/Library/Fonts/Avenir Next.ttc", 5),  # Medium
            ("/System/Library/Fonts/HelveticaNeue.ttc", 0),  # Regular
            ("/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", 0),
        ],
        size=23,
    )

    # "Darkmatter" title
    draw.text((left_x - 3, 204), "Darkmatter", font=title_font, fill=INK_PRIMARY)

    # Official tagline: "Know your software."
    draw.text(
        (left_x, 312),
        "Know your software.",
        font=tagline_font,
        fill=ELECTRIC_BLUE + (255,),
    )

    # Restrained Electric Blue architectural divider rule
    draw.rectangle(
        (left_x, 380, left_x + 64, 382),
        fill=ELECTRIC_BLUE + (195,),
    )

    # Capability statement (exact wording, clean two-line editorial wrap)
    draw.text(
        (left_x, 412),
        "Map your codebase in 3D. Rewind a change.",
        font=body_font,
        fill=INK_SECONDARY,
    )
    draw.text(
        (left_x, 450),
        "See what your agents proved.",
        font=body_font,
        fill=INK_SECONDARY,
    )

    out_path.parent.mkdir(parents=True, exist_ok=True)
    canvas.convert("RGB").save(out_path, format="PNG", optimize=True)


def main(argv: list[str] | None = None) -> int:
    repo_root = Path(__file__).resolve().parent.parent
    parser = argparse.ArgumentParser(
        description="Render Darkmatter hero banner from SHA-256-verified canonical brand assets."
    )
    parser.add_argument(
        "--site-repo",
        type=Path,
        default=None,
        help="Optional path to decapodlabs.github.io git checkout to read origin/main assets directly.",
    )
    parser.add_argument(
        "--logo",
        type=Path,
        default=repo_root / "docs" / "images" / "brand" / "logo-b.png",
        help="Path to canonical Decapod Labs logo-b.png",
    )
    parser.add_argument(
        "--mark",
        type=Path,
        default=repo_root / "docs" / "images" / "brand" / "darkmatter-mark.png",
        help="Path to canonical Darkmatter darkmatter-mark.png",
    )
    parser.add_argument(
        "--out",
        type=Path,
        default=repo_root / "docs" / "images" / "darkmatter.png",
        help="Output PNG path",
    )
    args = parser.parse_args(argv)

    logo_img = load_verified_asset(
        label="assets/logo-b.png",
        expected_sha256=EXPECTED_LOGO_B_SHA256,
        direct_path=args.logo,
        site_repo=args.site_repo,
        git_relpath="assets/logo-b.png",
    )
    mark_img = load_verified_asset(
        label="assets/icons/darkmatter-mark.png",
        expected_sha256=EXPECTED_DARKMATTER_MARK_SHA256,
        direct_path=args.mark,
        site_repo=args.site_repo,
        git_relpath="assets/icons/darkmatter-mark.png",
    )

    render_banner(logo_img, mark_img, args.out)
    out_sha = sha256_bytes(args.out.read_bytes())
    print(
        f"Rendered {args.out} ({WIDTH}x{HEIGHT}, sha256={out_sha}) "
        f"[logo-b={EXPECTED_LOGO_B_SHA256[:12]} darkmatter-mark={EXPECTED_DARKMATTER_MARK_SHA256[:12]}]"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
