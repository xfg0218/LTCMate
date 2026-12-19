#!/usr/bin/env python3
"""Product-promotion posters for LTCMate (1080x1350, tech blue/purple)."""
import math
import os

from PIL import Image, ImageDraw, ImageFilter, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ASSETS = os.path.join(ROOT, "assets")
BOLD_PATH = "/System/Library/Fonts/STHeiti Medium.ttc"
LIGHT_PATH = "/System/Library/Fonts/STHeiti Light.ttc"

W, H = 1080, 1350
M = 80

BLUE = "#4F8CFF"
INDIGO = "#6C7BFF"
VIOLET = "#8B6BFF"
PURPLE = "#B06BFF"
MAGENTA = "#D46BFF"
CYAN = "#5EE7F7"
AMBER = "#FFC857"
GREEN = "#4ADE80"
RED = "#FF6B81"

_M = ImageDraw.Draw(Image.new("RGBA", (4, 4)))


def hx(h, a=255):
    h = h.lstrip("#")
    return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16), a)


def font(size, bold=True):
    return ImageFont.truetype(BOLD_PATH if bold else LIGHT_PATH, size)


def tw(s, f):
    return _M.textlength(s, font=f)


def new_bg(w, h):
    img = Image.new("RGBA", (w, h), (8, 12, 32, 255))
    d = ImageDraw.Draw(img)
    top, bot = (9, 14, 36), (32, 20, 78)
    for y in range(h):
        t = y / max(1, h - 1)
        c = tuple(int(top[i] + (bot[i] - top[i]) * t) for i in range(3)) + (255,)
        d.line([(0, y), (w, y)], fill=c)

    glow = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    gd = ImageDraw.Draw(glow)
    gd.ellipse([-260, -300, 460, 420], fill=(79, 140, 255, 95))
    gd.ellipse([w - 460, -240, w + 300, 480], fill=(168, 107, 255, 100))
    gd.ellipse([w - 420, h - 380, w + 300, h + 340], fill=(94, 231, 247, 40))
    gd.ellipse([-260, h - 340, 360, h + 280], fill=(180, 107, 255, 55))
    glow = glow.filter(ImageFilter.GaussianBlur(170))
    img = Image.alpha_composite(img, glow)

    # faint light streaks
    streak = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    sd = ImageDraw.Draw(streak)
    sd.polygon([(w * 0.62, -40), (w * 0.78, -40), (w * 0.36, h + 40), (w * 0.20, h + 40)], fill=(120, 150, 255, 12))
    sd.polygon([(w * 0.88, -40), (w * 0.93, -40), (w * 0.50, h + 40), (w * 0.45, h + 40)], fill=(190, 140, 255, 10))
    streak = streak.filter(ImageFilter.GaussianBlur(26))
    img = Image.alpha_composite(img, streak)

    grid = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    gd = ImageDraw.Draw(grid)
    for x in range(0, w, 54):
        gd.line([(x, 0), (x, h)], fill=(255, 255, 255, 7))
    for y in range(0, h, 54):
        gd.line([(0, y), (w, y)], fill=(255, 255, 255, 7))
    return Image.alpha_composite(img, grid)


def R(img, box, radius=16, fill=None, outline=None, width=1):
    layer = Image.new("RGBA", img.size, (0, 0, 0, 0))
    ImageDraw.Draw(layer).rounded_rectangle(box, radius=radius, fill=fill, outline=outline, width=width)
    return Image.alpha_composite(img, layer)


def C(img, cx, cy, r, fill=None, outline=None, width=1):
    layer = Image.new("RGBA", img.size, (0, 0, 0, 0))
    ImageDraw.Draw(layer).ellipse([cx - r, cy - r, cx + r, cy + r], fill=fill, outline=outline, width=width)
    return Image.alpha_composite(img, layer)


def T(img, xy, s, f, fill=(255, 255, 255, 255), anchor="la"):
    layer = Image.new("RGBA", img.size, (0, 0, 0, 0))
    ImageDraw.Draw(layer).text(xy, s, font=f, fill=fill, anchor=anchor)
    return Image.alpha_composite(img, layer)


def grad_text(img, xy, s, f, stops, anchor="la"):
    mask = Image.new("L", img.size, 0)
    md = ImageDraw.Draw(mask)
    md.text(xy, s, font=f, fill=255, anchor=anchor)
    bbox = md.textbbox(xy, s, font=f, anchor=anchor)
    x0, x1 = max(0, bbox[0]), min(img.size[0], bbox[2])
    cols = [hx(c) for c in stops]
    n = len(cols) - 1
    grad = Image.new("RGBA", img.size)
    gd = ImageDraw.Draw(grad)
    span = max(1, x1 - x0)
    for x in range(x0, x1 + 1):
        t = (x - x0) / span * n
        i = min(int(t), n - 1)
        fr = t - i
        c = tuple(int(cols[i][k] + (cols[i + 1][k] - cols[i][k]) * fr) for k in range(3)) + (255,)
        gd.line([(x, 0), (x, img.size[1])], fill=c)
    img.paste(grad, (0, 0), mask)
    return img


def grad_rrect(img, box, radius, c1, c2):
    x1, y1, x2, y2 = box
    w, h = x2 - x1, y2 - y1
    grad = Image.new("RGBA", (w, h), (0, 0, 0, 255))
    gd = ImageDraw.Draw(grad)
    for i in range(w):
        t = i / max(1, w - 1)
        c = tuple(int(c1[k] + (c2[k] - c1[k]) * t) for k in range(3)) + (255,)
        gd.line([(i, 0), (i, h)], fill=c)
    mask = Image.new("L", (w, h), 0)
    ImageDraw.Draw(mask).rounded_rectangle([0, 0, w - 1, h - 1], radius=radius, fill=255)
    img.paste(grad, (x1, y1), mask)
    return img


def pill(img, x, y, text, f, h=42, pad=16, fill=(255, 255, 255, 16), outline=(255, 255, 255, 46),
         color=(220, 227, 255, 255)):
    w = int(tw(text, f)) + 2 * pad
    img = R(img, (x, y, x + w, y + h), h // 2, fill=fill, outline=outline)
    img = T(img, (x + pad, y + h // 2 + 1), text, f, color, anchor="lm")
    return img, x + w


def brand_bar(img, h=60, y=64):
    # logo mark
    img = grad_rrect(img, (M, y, M + h, y + h), 17, hx(BLUE), hx(MAGENTA))
    img = T(img, (M + h / 2, y + h / 2 + 1), "L", font(int(h * 0.58)), (255, 255, 255, 255), anchor="mm")
    img = T(img, (M + h + 18, y + h / 2), "LTCMate", font(int(h * 0.56)), (255, 255, 255, 255), anchor="lm")
    f = font(22)
    label = "LTC 全流程一体化平台"
    pw = int(tw(label, f)) + 32
    px = W - M - pw
    img = R(img, (px, y + (h - 42) // 2, px + pw, y + (h - 42) // 2 + 42), 21,
            fill=(255, 255, 255, 16), outline=(255, 255, 255, 46))
    img = T(img, (px + 16, y + h // 2 + 1), label, f, hx("#C4D2FF"), anchor="lm")
    return img


def footer(img, left, right, y=1272):
    layer = Image.new("RGBA", img.size, (0, 0, 0, 0))
    ImageDraw.Draw(layer).line([(M, y - 44), (W - M, y - 44)], fill=(255, 255, 255, 38), width=1)
    img = Image.alpha_composite(img, layer)
    img = T(img, (M, y), left, font(24), hx("#C4D2FF"), anchor="lm")
    img = T(img, (W - M, y), right, font(21, False), hx("#8E9BC4"), anchor="rm")
    return img


def bezier(p0, p1, p2, p3, n=140):
    pts = []
    for i in range(n + 1):
        t = i / n
        mt = 1 - t
        x = mt ** 3 * p0[0] + 3 * mt * mt * t * p1[0] + 3 * mt * t * t * p2[0] + t ** 3 * p3[0]
        y = mt ** 3 * p0[1] + 3 * mt * mt * t * p1[1] + 3 * mt * t * t * p2[1] + t ** 3 * p3[1]
        pts.append((x, y))
    return pts


# ------------------------------------------------------------------ poster 1: hero
def poster_hero():
    img = new_bg(W, H)
    img = brand_bar(img)

    img = T(img, (M, 186), "LEADS TO CASH  ·  从线索到现金", font(24), hx("#8FA8FF"))
    img = T(img, (M - 4, 228), "线索到回款", font(104), (255, 255, 255, 255))
    img = grad_text(img, (M - 4, 352), "一条链跑到底", font(104), [BLUE, VIOLET, MAGENTA])
    img = T(img, (M, 500), "把 12 个阶段，收进同一套数据", font(34, False), hx("#C3CEEE"))

    # glass panel
    px1, py1, px2, py2 = 70, 580, 1010, 1000
    img = R(img, (px1, py1, px2, py2), 28, fill=(255, 255, 255, 10), outline=(255, 255, 255, 32))
    img = T(img, (px1 + 34, py1 + 28), "LTC 主链", font(22), hx("#8FA8FF"))
    img = T(img, (px2 - 34, py1 + 30), "Leads to Cash", font(19, False), hx("#7A87B3"), anchor="ra")

    p0, p1, p2, p3 = (150, 905), (420, 900), (620, 640), (920, 690)
    pts = bezier(p0, p1, p2, p3)
    stops = [hx(BLUE), hx(INDIGO), hx(VIOLET), hx(PURPLE), hx(MAGENTA)]

    def curve_color(t):
        tt = t * (len(stops) - 1)
        i = min(int(tt), len(stops) - 2)
        fr = tt - i
        return tuple(int(stops[i][k] + (stops[i + 1][k] - stops[i][k]) * fr) for k in range(4))

    glow = Image.new("RGBA", img.size, (0, 0, 0, 0))
    gd = ImageDraw.Draw(glow)
    for i in range(len(pts) - 1):
        col = curve_color(i / (len(pts) - 1))
        gd.line([pts[i], pts[i + 1]], fill=(col[0], col[1], col[2], 200), width=14)
    glow = glow.filter(ImageFilter.GaussianBlur(16))
    img = Image.alpha_composite(img, glow)

    layer = Image.new("RGBA", img.size, (0, 0, 0, 0))
    ld = ImageDraw.Draw(layer)
    for i in range(len(pts) - 1):
        col = curve_color(i / (len(pts) - 1))
        ld.line([pts[i], pts[i + 1]], fill=(col[0], col[1], col[2], 255), width=4)
    img = Image.alpha_composite(img, layer)

    stages = [("线索获取", 0.02), ("商机推进", 0.29), ("报价审批", 0.52), ("合同签署", 0.74), ("回款核销", 0.965)]
    ncols = [BLUE, INDIGO, VIOLET, PURPLE, MAGENTA]
    for (name, t), col in zip(stages, ncols):
        idx = int(t * (len(pts) - 1))
        nx, ny = pts[idx]
        gl = Image.new("RGBA", img.size, (0, 0, 0, 0))
        ImageDraw.Draw(gl).ellipse([nx - 30, ny - 30, nx + 30, ny + 30], fill=hx(col, 220))
        gl = gl.filter(ImageFilter.GaussianBlur(14))
        img = Image.alpha_composite(img, gl)
        img = C(img, nx, ny, 22, fill=hx(col))
        img = C(img, nx, ny, 8, fill=(255, 255, 255, 240))
        img = T(img, (nx, ny + 50), name, font(28), (240, 244, 255, 255), anchor="mm")

    # stats row
    stats = [("12", "个阶段"), ("201", "张有效表"), ("16", "个角色工作台"), ("1", "个二进制交付")]
    colw = (W - 2 * M) // 4
    for i, (num, lab) in enumerate(stats):
        cx = M + colw * i + colw // 2
        img = T(img, (cx, 1084), num, font(52), (255, 255, 255, 255), anchor="mm")
        img = T(img, (cx, 1142), lab, font(23, False), hx("#9FAAD0"), anchor="mm")
        if i > 0:
            img = R(img, (M + colw * i - 1, 1052, M + colw * i + 1, 1168), 1, fill=(255, 255, 255, 30))

    img = footer(img, "LTCMate · Leads to Cash", "github.com/xfg0218/LTCMate", y=1256)
    img = T(img, (W // 2, 1312), "线索  →  商机  →  报价  →  合同  →  交付  →  回款", font(22, False),
            hx("#7A87B3"), anchor="mm")
    return img


# ------------------------------------------------------------------ poster 2: pain -> value
def poster_pain():
    img = new_bg(W, H)
    img = brand_bar(img)

    img = T(img, (58, 140), "“", font(230), (255, 255, 255, 24))
    img = T(img, (M, 218), "签单时一团和气", font(78), (255, 255, 255, 255))
    img = grad_text(img, (M, 322), "交付时一地鸡毛", font(78), ["#FF8FA3", "#FFB36B", AMBER])
    img = grad_rrect(img, (M, 440, M + 104, 447), 3, hx("#FF8FA3"), hx(AMBER))

    rows = ["合同里没写的承诺，交付时才看见",
            "报价改了七八版，没人知道哪版有效",
            "项目验收了，回款还卡在应收表里"]
    y = 492
    for i, r in enumerate(rows):
        img = R(img, (M, y, W - M, y + 104), 20, fill=(255, 255, 255, 12), outline=(255, 255, 255, 36))
        img = C(img, M + 40, y + 52, 7, fill=hx("#FF8FA3"))
        img = T(img, (M + 68, y + 53), r, font(30, False), hx("#E6EBFA"), anchor="lm")
        y += 120

    img = T(img, (M, 872), "问题不在人不努力，", font(38, False), hx("#C3CEEE"))
    img = grad_text(img, (M, 930), "在链子断在系统外。", font(56), [BLUE, VIOLET, MAGENTA])

    # product card
    cy = 1032
    img = R(img, (M, cy, W - M, cy + 156), 24, fill=(255, 255, 255, 12), outline=hx(VIOLET, 90))
    img = grad_rrect(img, (M + 32, cy + 36, M + 92, cy + 96), 16, hx(BLUE), hx(MAGENTA))
    img = T(img, (M + 62, cy + 67), "L", font(34), (255, 255, 255, 255), anchor="mm")
    img = grad_text(img, (M + 114, cy + 32), "LTCMate", font(42), ["#FFFFFF", "#C9B4FF"])
    img = T(img, (M + 114, cy + 92), "把交接写进状态机，把承诺落到阶段门", font(24, False), hx("#A9B4DA"))

    img = footer(img, "LTCMate · Leads to Cash", "12 阶段 · 201 张表 · 16 角色工作台", y=1256)
    return img


# ------------------------------------------------------------------ poster 3: gates
def poster_gates():
    img = new_bg(W, H)
    img = brand_bar(img)

    img = T(img, (M, 176), "核心机制  ·  阶段门 GATE", font(24), hx("#8FA8FF"))
    img = T(img, (M, 216), "状态不能手改", font(86), (255, 255, 255, 255))
    img = grad_text(img, (M, 322), "承诺必须闭环", font(86), [BLUE, VIOLET, MAGENTA])
    img = T(img, (M, 444), "主状态只能由受校验的阶段门推进", font(30, False), hx("#B9C4E8"))

    # rail
    xs = [150, 345, 540, 735, 930]
    ry = 600
    layer = Image.new("RGBA", img.size, (0, 0, 0, 0))
    ImageDraw.Draw(layer).line([(xs[0], ry), (xs[-1], ry)], fill=hx("#7C9CFF", 90), width=4)
    img = Image.alpha_composite(img, layer)

    gates = [("G0", "立项与交接", ["合同 / 范围", "验收标准"], BLUE),
             ("G1", "计划基线", ["里程碑 / 责任人", "付款节点"], INDIGO),
             ("G2", "交付就绪", ["交付物 / 测试", "部署交接"], VIOLET),
             ("G3", "客户验收", ["验收记录", "客户结论 / 遗留项"], PURPLE),
             ("G4", "结项与复盘", ["未关闭事项", "复盘 / 售后移交"], MAGENTA)]
    for x, (g, name, subs, col) in zip(xs, gates):
        gl = Image.new("RGBA", img.size, (0, 0, 0, 0))
        ImageDraw.Draw(gl).ellipse([x - 52, ry - 52, x + 52, ry + 52], fill=hx(col, 150))
        gl = gl.filter(ImageFilter.GaussianBlur(16))
        img = Image.alpha_composite(img, gl)
        img = C(img, x, ry, 46, fill=(21, 19, 54, 255), outline=hx(col, 235), width=3)
        img = T(img, (x, ry + 1), g, font(30), hx(col), anchor="mm")
        img = T(img, (x, ry + 86), name, font(26), (255, 255, 255, 255), anchor="mm")
        for j, sub in enumerate(subs):
            img = T(img, (x, ry + 126 + j * 28), sub, font(19, False), hx("#9FAAD0"), anchor="mm")

    # tri-state
    ty = 792
    cards = [("pass", GREEN, 86, ["正常推进"], None),
             ("conditional_pass", AMBER, 176, ["推进，但遗留项必须落地",
                                              "拆成有责任人 / 到期日 / 验收标准的行动项"], None),
             ("fail", RED, 86, ["阻断推进，不放行"], None)]
    for code, col, ch, lines, _ in cards:
        img = R(img, (M, ty, W - M, ty + ch), 22, fill=hx(col, 20), outline=hx(col, 96))
        img = R(img, (M + 1, ty + 22, M + 7, ty + ch - 22), 3, fill=hx(col))
        if ch < 120:
            img = T(img, (M + 40, ty + ch // 2 + 1), code, font(32), hx(col), anchor="lm")
            img = T(img, (W - M - 36, ty + ch // 2 + 1), lines[0], font(26, False), hx("#E6EBFA"), anchor="rm")
        else:
            img = T(img, (M + 40, ty + 30), code, font(32), hx(col))
            img = T(img, (M + 40, ty + 86), lines[0], font(26), hx("#F0F3FF"))
            img = T(img, (M + 40, ty + 130), lines[1], font(22, False), hx("#B9C4E8"))
        ty += ch + 14

    img = T(img, (W // 2, 1210), "通用更新改不了「已完成」", font(36), (255, 255, 255, 255), anchor="mm")
    img = footer(img, "LTCMate · Leads to Cash", "github.com/xfg0218/LTCMate", y=1290)
    return img


# ------------------------------------------------------------------ poster 4: mission
def poster_mission():
    img = new_bg(W, H)

    # decorative rings
    rings = Image.new("RGBA", img.size, (0, 0, 0, 0))
    rd = ImageDraw.Draw(rings)
    for r, a in [(360, 22), (470, 16), (580, 10)]:
        rd.ellipse([W - 220 - r, H - 220 - r, W - 220 + r, H - 220 + r], outline=(160, 170, 255, a), width=2)
    img = Image.alpha_composite(img, rings)

    # centered brand
    mw = 62
    bx = W // 2 - 118
    img = grad_rrect(img, (bx, 92, bx + mw, 92 + mw), 18, hx(BLUE), hx(MAGENTA))
    img = T(img, (bx + mw / 2, 92 + mw / 2 + 1), "L", font(36), (255, 255, 255, 255), anchor="mm")
    img = T(img, (bx + mw + 16, 92 + mw / 2), "LTCMate", font(36), (255, 255, 255, 255), anchor="lm")

    img = T(img, (W // 2, 232), "我们的宗旨，只有一句", font(26), hx("#8FA8FF"), anchor="mm")
    img = T(img, (W // 2, 310), "让每个角色打开系统后", font(46, False), hx("#C3CEEE"), anchor="mm")
    img = T(img, (W // 2, 396), "都知道", font(72), (255, 255, 255, 255), anchor="mm")
    img = T(img, (W // 2, 522), "下一步做什么", font(98), (255, 255, 255, 255), anchor="mm")
    img = grad_text(img, (W // 2, 656), "谁负责", font(116), [BLUE, VIOLET, MAGENTA], anchor="mm")
    img = T(img, (W // 2, 800), "什么时候必须处理", font(98), (255, 255, 255, 255), anchor="mm")

    img = grad_rrect(img, (W // 2 - 150, 902, W // 2 + 150, 908), 3, hx(BLUE), hx(MAGENTA))

    img = T(img, (W // 2, 980), "LTCMate 只做一件事：", font(28), hx("#9FAAD0"), anchor="mm")
    img = T(img, (W // 2, 1036), "把从线索到回款的每一步，写进状态机。", font(36), (240, 244, 255, 255), anchor="mm")

    # bottom tags
    labels = ["线索", "商机", "报价", "合同", "交付", "回款"]
    f = font(24)
    widths = [int(tw(l, f)) + 36 for l in labels]
    total = sum(widths) + 12 * (len(labels) - 1)
    x = (W - total) // 2
    for l, pw in zip(labels, widths):
        img = R(img, (x, 1140, x + pw, 1186), 23, fill=(255, 255, 255, 14), outline=(255, 255, 255, 42))
        img = T(img, (x + pw // 2, 1164), l, f, hx("#DCE3FF"), anchor="mm")
        x += pw + 12

    img = footer(img, "LTCMate · Leads to Cash", "github.com/xfg0218/LTCMate", y=1286)
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    posters = {
        "promo-1-hero.png": poster_hero,
        "promo-2-pain.png": poster_pain,
        "promo-3-gates.png": poster_gates,
        "promo-4-mission.png": poster_mission,
    }
    for name, fn in posters.items():
        path = os.path.join(ASSETS, name)
        fn().convert("RGB").save(path, "PNG", optimize=True)
        im = Image.open(path)
        print(f"saved {path} {im.size} {os.path.getsize(path)} bytes")


if __name__ == "__main__":
    main()
