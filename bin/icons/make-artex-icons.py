# -*- coding: utf-8 -*-
"""
ARTEX 图标生成器  (v2 — 直接用 PNG 自带的 alpha，形状本来就切干净了)

从 app 自带的 logo.png 里取出「∞/A 标记」（丢掉 ARTEX 字标），产出：

  artex.ico        深色圆角底板 + 白色标记   ← 默认用这个，任何壁纸都清楚
  artex-color.ico  透明底 + 原厂蓝紫渐变标记
  外加 256 / 512 的 PNG 预览
"""
import os
from PIL import Image, ImageDraw

SRC = r"C:\Users\BeiCai\ARTEX\app\server\webui\dist\logo.png"
OUT = r"C:\Users\BeiCai\ARTEX\bin\icons"
os.makedirs(OUT, exist_ok=True)

ICO_SIZES = [(256, 256), (128, 128), (64, 64), (48, 48), (32, 32), (24, 24), (16, 16)]

im = Image.open(SRC).convert("RGBA")
W, H = im.size
A = im.getchannel("A")
ap = A.load()

# ---------------------------------------------------------------- 1) 行/列覆盖
STEP = 2
row_ink = []
for y in range(H):
    n = 0
    for x in range(0, W, STEP):
        if ap[x, y] > 128:
            n += 1
    row_ink.append(n)

inked = [y for y, n in enumerate(row_ink) if n > 0]
top, bottom = inked[0], inked[-1]

# 标记与字标之间的空白 = 区间内最长的一段 0
best = (0, 0, 0)
start = None
for y in range(top, bottom + 1):
    if row_ink[y] == 0:
        if start is None:
            start = y
    else:
        if start is not None:
            if y - start > best[0]:
                best = (y - start, start, y - 1)
            start = None
if start is not None and (bottom - start) > best[0]:
    best = (bottom - start, start, bottom)

gap_len, gap_a, gap_b = best
if gap_len < 6:
    raise SystemExit("没找到标记与字标之间的空隙，需要人工确认切分位置")
mark_bottom = gap_a - 1
print(f"logo {W}x{H}: ink {top}..{bottom}, gap {gap_len}px @ y={gap_a}..{gap_b}")

# ---------------------------------------------------------------- 2) 标记包围盒
col_ink = []
for x in range(W):
    n = 0
    for y in range(top, mark_bottom + 1, STEP):
        if ap[x, y] > 128:
            n += 1
    col_ink.append(n)

inked_cols = [x for x, n in enumerate(col_ink) if n > 0]
x0, x1 = inked_cols[0], inked_cols[-1]

PAD = 8
box = (max(0, x0 - PAD), max(0, top - PAD), min(W, x1 + 1 + PAD), min(H, mark_bottom + 1 + PAD))
mark = im.crop(box)
print(f"mark box {box} -> {mark.size}")

alpha = mark.getchannel("A")

# ---------------------------------------------------------------- 3) 两个版本
white_mark = Image.new("RGBA", mark.size, (255, 255, 255, 255))
white_mark.putalpha(alpha)

color_mark = mark.copy()

# ---------------------------------------------------------------- 4) 组图
TILE = 1024
SS = 4


def rounded_tile(size, radius_ratio=0.225, top_col=(36, 36, 46), bot_col=(13, 13, 17)):
    big = size * SS
    plate = Image.new("RGB", (big, big), bot_col)
    d = ImageDraw.Draw(plate)
    for y in range(big):
        t = y / (big - 1)
        d.line([(0, y), (big, y)],
               fill=tuple(int(top_col[i] + (bot_col[i] - top_col[i]) * t) for i in range(3)))
    mask = Image.new("L", (big, big), 0)
    ImageDraw.Draw(mask).rounded_rectangle([0, 0, big - 1, big - 1], radius=int(big * radius_ratio), fill=255)
    plate = plate.resize((size, size), Image.LANCZOS)
    mask = mask.resize((size, size), Image.LANCZOS)
    out = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    out.paste(plate, (0, 0), mask)
    return out


def fit(img, box_px):
    w, h = img.size
    s = min(box_px / w, box_px / h)
    return img.resize((max(1, round(w * s)), max(1, round(h * s))), Image.LANCZOS)


def center_paste(canvas, img, cy_ratio=0.5):
    w, h = img.size
    canvas.alpha_composite(img, (round((canvas.size[0] - w) / 2), round((canvas.size[1] - h) * cy_ratio)))


dark = rounded_tile(TILE)
center_paste(dark, fit(white_mark, int(TILE * 0.72)))

transparent = Image.new("RGBA", (TILE, TILE), (0, 0, 0, 0))
center_paste(transparent, fit(color_mark, int(TILE * 0.94)))

# ---------------------------------------------------------------- 5) 导出
for name, master in (("artex", dark), ("artex-color", transparent)):
    master.resize((256, 256), Image.LANCZOS).save(os.path.join(OUT, name + ".png"))
    master.resize((512, 512), Image.LANCZOS).save(os.path.join(OUT, name + "-512.png"))
    ico = os.path.join(OUT, name + ".ico")
    master.save(ico, format="ICO", sizes=ICO_SIZES)
    print(f"  {ico}  ({os.path.getsize(ico)} bytes)")

print("done ->", OUT)
