#!/usr/bin/env python3
"""Generate article figures for the LTCMate WeChat article (tech blue/purple style, 900px wide)."""
import math
import os

from PIL import Image, ImageDraw, ImageFilter, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ASSETS = os.path.join(ROOT, "assets")
BOLD_PATH = "/System/Library/Fonts/STHeiti Medium.ttc"
LIGHT_PATH = "/System/Library/Fonts/STHeiti Light.ttc"

W = 900
M = 44  # side margin
CONTENT = W - 2 * M  # 812


def hx(h, a=255):
    h = h.lstrip("#")
    return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16), a)


def font(size, bold=True):
    return ImageFont.truetype(BOLD_PATH if bold else LIGHT_PATH, size)


_M = ImageDraw.Draw(Image.new("RGBA", (4, 4)))


def tw(s, f):
    return _M.textlength(s, font=f)


def new_img(w, h):
    img = Image.new("RGBA", (w, h), (9, 13, 34, 255))
    d = ImageDraw.Draw(img)
    top, bot = (10, 15, 38), (34, 22, 80)
    for y in range(h):
        t = y / max(1, h - 1)
        c = tuple(int(top[i] + (bot[i] - top[i]) * t) for i in range(3)) + (255,)
        d.line([(0, y), (w, y)], fill=c)

    glow = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    gd = ImageDraw.Draw(glow)
    gd.ellipse([-200, -240, 360, 320], fill=(79, 140, 255, 85))
    gd.ellipse([w - 400, -200, w + 240, 400], fill=(168, 107, 255, 90))
    gd.ellipse([w - 340, h - 280, w + 240, h + 280], fill=(94, 231, 247, 32))
    glow = glow.filter(ImageFilter.GaussianBlur(140))
    img = Image.alpha_composite(img, glow)

    grid = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    gd = ImageDraw.Draw(grid)
    for x in range(0, w, 45):
        gd.line([(x, 0), (x, h)], fill=(255, 255, 255, 8))
    for y in range(0, h, 45):
        gd.line([(0, y), (w, y)], fill=(255, 255, 255, 8))
    return Image.alpha_composite(img, grid)


def R(img, box, radius=16, fill=None, outline=None, width=1):
    layer = Image.new("RGBA", img.size, (0, 0, 0, 0))
    ImageDraw.Draw(layer).rounded_rectangle(box, radius=radius, fill=fill, outline=outline, width=width)
    return Image.alpha_composite(img, layer)


def T(img, xy, s, f, fill=(255, 255, 255, 255), anchor="la"):
    layer = Image.new("RGBA", img.size, (0, 0, 0, 0))
    ImageDraw.Draw(layer).text(xy, s, font=f, fill=fill, anchor=anchor)
    return Image.alpha_composite(img, layer)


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


def wrap_cjk(s, f, maxw):
    lines, cur = [], ""
    for ch in s:
        if ch == "\n":
            lines.append(cur)
            cur = ""
            continue
        if tw(cur + ch, f) > maxw and cur:
            lines.append(cur)
            cur = ch
        else:
            cur += ch
    if cur:
        lines.append(cur)
    return lines


def header(img, kicker, title, subtitle=None):
    fk = font(21)
    kw = tw(kicker, fk)
    x1 = M
    img = R(img, (x1, 34, x1 + int(kw) + 50, 74), 20, fill=(255, 255, 255, 18), outline=(255, 255, 255, 46))
    img = R(img, (x1 + 16, 48, x1 + 26, 60), 5, fill=hx("#7C9CFF"))
    img = T(img, (x1 + 38, 55), kicker, fk, hx("#C4D2FF"), anchor="lm")
    img = T(img, (x1, 86), title, font(40), (255, 255, 255, 255))
    if subtitle:
        img = T(img, (x1, 144), subtitle, font(25, False), hx("#B9C4E8"))
    return img


def tri(img, cx, cy, direction, size=6, fill=(255, 255, 255, 150)):
    layer = Image.new("RGBA", img.size, (0, 0, 0, 0))
    d = ImageDraw.Draw(layer)
    if direction == "right":
        pts = [(cx - size * 0.65, cy - size), (cx + size * 0.65, cy), (cx - size * 0.65, cy + size)]
    elif direction == "down":
        pts = [(cx - size, cy - size * 0.65), (cx + size, cy - size * 0.65), (cx, cy + size * 0.65)]
    elif direction == "up":
        pts = [(cx - size, cy + size * 0.65), (cx + size, cy + size * 0.65), (cx, cy - size * 0.65)]
    else:
        pts = [(cx + size * 0.65, cy - size), (cx - size * 0.65, cy), (cx + size * 0.65, cy + size)]
    d.polygon(pts, fill=fill)
    return Image.alpha_composite(img, layer)


def dashed(img, pts, fill, width=2, dash=8, gap=6):
    layer = Image.new("RGBA", img.size, (0, 0, 0, 0))
    d = ImageDraw.Draw(layer)
    for (x1, y1), (x2, y2) in zip(pts, pts[1:]):
        L = math.hypot(x2 - x1, y2 - y1)
        if L == 0:
            continue
        ux, uy = (x2 - x1) / L, (y2 - y1) / L
        pos = 0
        while pos < L:
            end = min(pos + dash, L)
            d.line([(x1 + ux * pos, y1 + uy * pos), (x1 + ux * end, y1 + uy * end)], fill=fill, width=width)
            pos = end + gap
    return Image.alpha_composite(img, layer)


def pill(img, x, y, text, f, h=44, pad=12, fill=(255, 255, 255, 18), outline=(255, 255, 255, 50),
         color=(238, 242, 255, 255)):
    w = int(tw(text, f)) + 2 * pad
    img = R(img, (x, y, x + w, y + h), h // 2, fill=fill, outline=outline, width=1)
    img = T(img, (x + pad, y + h // 2 + 1), text, f, color, anchor="lm")
    return img, x + w


# ---------------------------------------------------------------- fig 1: data
def fig_data():
    w, h = W, 532
    img = new_img(w, h)
    img = header(img, "LTCMate · 数据对照", "1048 个接口 vs 102 个视图", "按主链价值粗分，38% 的端点是膨胀或孤立功能")
    f_lab = font(26)
    f_val = font(38)
    rows = [("后端注册接口", 1048, "#4F8CFF", "#A26BFF", 194),
            ("前端视图承接", 102, "#2FB9CF", "#5EE7F7", 282)]
    bar_x, track_w, scale = 250, 606, 1250
    for label, val, c1, c2, y in rows:
        img = T(img, (M, y + 19), label, f_lab, (232, 236, 255, 255), anchor="lm")
        img = R(img, (bar_x, y, bar_x + track_w, y + 38), 12, fill=(255, 255, 255, 16))
        bw = max(12, int(track_w * val / scale))
        img = grad_rrect(img, (bar_x, y, bar_x + bw, y + 38), 12, hx(c1), hx(c2))
        if val > 500:
            img = T(img, (bar_x + bw - 14, y + 20), str(val), f_val, (255, 255, 255, 255), anchor="rm")
        else:
            img = T(img, (bar_x + bw + 14, y + 20), str(val), f_val, hx(c2), anchor="lm")

    cards = [("约 38%", "膨胀 / 孤立端点", "#7C9CFF"),
             ("约 80 个", "高填报成本端点", "#FFC857"),
             ("41 个", "已物理删除端点", "#C58BFF")]
    cw = (CONTENT - 2 * 16) // 3
    cy = 356
    for i, (num, lab, col) in enumerate(cards):
        x = M + i * (cw + 16)
        img = R(img, (x, cy, x + cw, cy + 128), 18, fill=(255, 255, 255, 14), outline=(255, 255, 255, 38))
        img = T(img, (x + 22, cy + 30), num, font(38), hx(col))
        img = T(img, (x + 22, cy + 88), lab, font(24, False), hx("#C3CEEE"))
    return img


# ---------------------------------------------------------------- fig 2: 5 stages
def fig_stages():
    w, h = W, 1052
    img = new_img(w, h)
    img = header(img, "LTC 全流程 · 体检表", "5 个阶段，15 类典型挑战", "从接触到回款，每个阶段都有 3 个固定的漏点")
    stages = [
        ("01", "从接触到线索", "Contact to Lead", ["信息孤岛", "交接摩擦", "数据质量堪忧"], "#4F8CFF"),
        ("02", "从线索到商机", "Lead to Opportunity", ["过程不透明", "标准不统一", "协同不畅"], "#6C7BFF"),
        ("03", "从商机到报价", "Opportunity to Quote", ["审批与合规瓶颈", "报价准确性差", "版本管理混乱"], "#8B6BFF"),
        ("04", "从报价到订单", "Quote to Order", ["合同风险", "数据断点", "跨部门协同摩擦"], "#B06BFF"),
        ("05", "从订单到现金", "Order to Cash", ["交付过程失控", "开票与回款脱节", "客户满意度黑盒"], "#D46BFF"),
    ]
    y0, ch, gap = 190, 128, 10
    for i, (num, name, en, items, col) in enumerate(stages):
        y = y0 + i * (ch + gap)
        x1, x2 = M, W - M
        img = R(img, (x1, y, x2, y + ch), 18, fill=(255, 255, 255, 13), outline=(255, 255, 255, 38))
        img = R(img, (x1 + 1, y + 22, x1 + 6, y + ch - 22), 2, fill=hx(col))
        img = T(img, (x1 + 26, y + 24), num, font(24), hx(col))
        img = T(img, (x1 + 76, y + 21), name, font(26), (255, 255, 255, 255))
        img = T(img, (x2 - 24, y + 32), en, font(19, False), hx("#8E9BC4"), anchor="ra")

        f_chip = font(22)
        widths = [int(tw(t, f_chip)) + 24 for t in items]
        total = sum(widths) + 12 * (len(items) - 1)
        cx = (w - total) // 2
        cy = y + 70
        for t, cw in zip(items, widths):
            img = R(img, (cx, cy, cx + cw, cy + 44), 22, fill=hx(col, 38), outline=hx(col, 115), width=1)
            img = T(img, (cx + 12, cy + 23), t, f_chip, (240, 243, 255, 255), anchor="lm")
            cx += cw + 12

    by = 892
    img = R(img, (M, by, W - M, by + 126), 20, fill=(255, 255, 255, 12), outline=(255, 255, 255, 36))
    img = T(img, (M + 26, by + 24), "4 条横向共性挑战", font(24), hx("#FFC857"))
    x = M + 26
    for p in ["跨部门·隐形墙", "数据·断头路", "权责·模糊地带", "度量·盲人摸象"]:
        img, x = pill(img, x, by + 60, p, font(22), h=46, pad=12, fill=(255, 255, 255, 16),
                      outline=(255, 255, 255, 46), color=hx("#DCE3FF"))
        x += 10
    return img


# ---------------------------------------------------------------- fig 3: org walls
def draw_brick(img, cx, cy):
    layer = Image.new("RGBA", img.size, (0, 0, 0, 0))
    d = ImageDraw.Draw(layer)
    col = (255, 201, 87, 185)
    bw, bh, gp, rows = 12, 7, 1, 5
    H = rows * bh + (rows - 1) * gp
    x0, y0 = cx - bw / 2, cy - H / 2
    for r in range(rows):
        y = y0 + r * (bh + gp)
        d.rectangle([x0, y, x0 + bw, y + bh], outline=col, width=1)
        if r % 2 == 1:
            d.line([(cx, y), (cx, y + bh)], fill=col, width=1)
    return Image.alpha_composite(img, layer)


def fig_org():
    w, h = W, 766
    img = new_img(w, h)
    img = header(img, "组织架构 · 五本账", "组织架构也得背锅：五个角色，五本账", "KPI 各算各的，交接就一定会掉链子")
    roles = [("市场", "线索量", "给的都是好线索", "#4F8CFF"),
             ("销售", "签约额", "线索根本没法跟", "#6C7BFF"),
             ("交付", "按期验收", "签完才知签了啥", "#8B6BFF"),
             ("财务", "回款", "条件不清怎么收", "#B06BFF")]
    cw, gap, y, ch = 192, 14, 190, 260
    for i, (role, metric, note, col) in enumerate(roles):
        x = M + i * (cw + gap)
        img = R(img, (x, y, x + cw, y + ch), 18, fill=(255, 255, 255, 13), outline=(255, 255, 255, 38))
        img = R(img, (x + 20, y + 24, x + 62, y + 30), 3, fill=hx(col))
        img = T(img, (x + 20, y + 46), role, font(24), hx("#AEB9E6"))
        img = T(img, (x + 20, y + 90), metric, font(30), (255, 255, 255, 255))
        img = R(img, (x + 20, y + 150, x + cw - 20, y + 151), 0, fill=(255, 255, 255, 36))
        for j, ln in enumerate(wrap_cjk(note, font(21, False), cw - 40)):
            img = T(img, (x + 20, y + 172 + j * 29), ln, font(21, False), hx("#A9B4DA"))
        if i < 3:
            img = draw_brick(img, x + cw + gap / 2, y + ch / 2)

    my = 474
    img = R(img, (M, my, W - M, my + 72), 18, fill=(255, 255, 255, 12), outline=(255, 255, 255, 36))
    img = R(img, (M + 1, my + 18, M + 6, my + 54), 2, fill=hx("#9BB0FF"))
    img = T(img, (M + 26, my + 37), "管理层", font(24), hx("#9BB0FF"), anchor="lm")
    img = T(img, (M + 116, my + 37), "只看红黄项目、重大变更和待决策事项", font(22, False), hx("#C3CEEE"), anchor="lm")

    walls = [("部门墙", "各说各的语言，信息传着传着就衰减", "#FFC857"),
             ("KPI 墙", "指标各算各的，交接没人兜底", "#FF9F6B"),
             ("审批墙", "小事也要往上捅，审批链越拉越长", "#FF7E9D")]
    wy, wh = 574, 152
    ww = (CONTENT - 2 * 16) // 3
    for i, (name, desc, col) in enumerate(walls):
        x = M + i * (ww + 16)
        img = R(img, (x, wy, x + ww, wy + wh), 18, fill=(255, 255, 255, 12), outline=(255, 255, 255, 36))
        img = R(img, (x + 1, wy + 24, x + 6, wy + wh - 24), 2, fill=hx(col))
        img = T(img, (x + 24, wy + 24), name, font(28), hx(col))
        for j, ln in enumerate(wrap_cjk(desc, font(20, False), ww - 48)):
            img = T(img, (x + 24, wy + 74 + j * 28), ln, font(20, False), hx("#C3CEEE"))
    return img


# ---------------------------------------------------------------- fig 4: 12 stages chain
def fig_chain():
    w, h = W, 582
    img = new_img(w, h)
    img = header(img, "LTCMate · Leads to Cash", "12 个阶段，一条主链", "线索、合同、订单、回款、交付、续约，不再各存一份")
    names = ["线索获取", "线索培育", "客户开发", "商机建立", "售前支持", "报价方案",
             "招投标", "合同签约", "订单回款", "项目交付", "客户成功", "续约增购"]
    cols = ["#4F8CFF", "#4F8CFF",
            "#6C7BFF", "#6C7BFF", "#6C7BFF",
            "#8B6BFF", "#8B6BFF",
            "#B06BFF", "#B06BFF",
            "#D46BFF", "#D46BFF", "#D46BFF"]
    gap = 10
    nw = (CONTENT - 5 * gap) // 6  # 127
    total = 6 * nw + 5 * gap
    x_start = (w - total) // 2
    nh, y1, y2 = 88, 190, 344

    def pos(i):
        r, c = divmod(i, 6)
        return x_start + c * (nw + gap), (y1 if r == 0 else y2)

    for i, (name, col) in enumerate(zip(names, cols)):
        x, y = pos(i)
        img = R(img, (x, y, x + nw, y + nh), 16, fill=(255, 255, 255, 15), outline=hx(col, 120), width=1)
        img = T(img, (x + 13, y + 10), f"{i + 1:02d}", font(15), hx(col))
        img = T(img, (x + nw // 2, y + 55), name, font(24), (255, 255, 255, 255), anchor="mm")
        if i % 6 != 5:
            img = tri(img, x + nw + gap // 2, y + nh // 2, "right", size=4, fill=(255, 255, 255, 150))

    # row1 -> row2 connector
    x6, _ = pos(5)
    x7, _ = pos(6)
    c1x = x6 + nw // 2
    c2x = x7 + nw // 2
    img = dashed(img, [(c1x, y1 + nh), (c1x, 316), (c2x, 316), (c2x, y2 - 6)], (170, 185, 255, 175), width=2)
    img = tri(img, c2x, y2 - 4, "down", size=5, fill=(170, 185, 255, 210))

    # loop: node 12 -> node 3
    x12, _ = pos(11)
    x3, _ = pos(2)
    l1x = x12 + nw // 2
    l2x = x3 + nw // 2
    ly = 486
    img = dashed(img, [(l1x, y2 + nh), (l1x, ly), (l2x, ly), (l2x, y2 + nh + 6)], (255, 201, 87, 190), width=2)
    img = tri(img, l2x, y2 + nh + 4, "up", size=5, fill=(255, 201, 87, 225))

    label = "续约环回 · 客户开发"
    f_lab = font(20)
    lw = int(tw(label, f_lab)) + 32
    lx = (l1x + l2x) // 2
    img = R(img, (lx - lw // 2, ly - 20, lx + lw // 2, ly + 20), 20, fill=(21, 19, 52, 250),
            outline=hx("#FFC857", 110))
    img = T(img, (lx, ly + 1), label, f_lab, hx("#FFD470"), anchor="mm")

    img = T(img, (w // 2, 544), "201 张有效表 · 1000+ 条路由 · 16 个角色工作台", font(22, False),
            hx("#A9B4DA"), anchor="mm")
    return img


# ---------------------------------------------------------------- fig 5: gates
def fig_gates():
    w, h = W, 684
    img = new_img(w, h)
    img = header(img, "交付主链 · 状态只认阶段门", "5 道阶段门，把主状态锁死",
                 "主状态只能由受校验的阶段门命令推进，通用更新改不了「已完成」")
    gates = [("G0", "立项与交接", ["合同关联", "范围摘要", "验收标准"], "#4F8CFF"),
             ("G1", "计划基线", ["里程碑基线", "责任到人", "付款节点"], "#6C7BFF"),
             ("G2", "交付就绪", ["交付物", "测试证据", "部署交接"], "#8B6BFF"),
             ("G3", "客户验收", ["验收记录", "客户结论", "遗留项责任"], "#B06BFF"),
             ("G4", "结项与复盘", ["未关闭事项", "复盘沉淀", "售后移交"], "#D46BFF")]
    gap = 12
    cw = (CONTENT - 4 * gap) // 5  # 152
    y, ch = 190, 248
    for i, (g, name, items, col) in enumerate(gates):
        x = M + i * (cw + gap)
        img = R(img, (x, y, x + cw, y + ch), 18, fill=(255, 255, 255, 13), outline=(255, 255, 255, 38))
        img = T(img, (x + 20, y + 22), g, font(36), hx(col))
        img = T(img, (x + 20, y + 78), name, font(24), (255, 255, 255, 255))
        img = R(img, (x + 20, y + 122, x + cw - 20, y + 123), 0, fill=(255, 255, 255, 36))
        for j, it in enumerate(items):
            cy = y + 148 + j * 32
            img = R(img, (x + 20, cy, x + 26, cy + 6), 3, fill=hx(col))
            img = T(img, (x + 34, cy + 3), it, font(21, False), hx("#D6DEF7"), anchor="lm")
        if i < 4:
            img = tri(img, x + cw + gap // 2, y + ch // 2, "right", size=4, fill=(255, 255, 255, 170))

    img = T(img, (M, 458), "放行结果只有三种", font(24), (255, 255, 255, 255))

    ty, th = 492, 150
    cards = [
        ("pass", "正常推进", "#4ADE80", ["正常推进"], 200),
        ("conditional_pass", "推进，但遗留项必须落地", "#FFC857",
         ["遗留项拆成有责任人、到期日、验收标准的行动项"], 372),
        ("fail", "阻断推进", "#FF6B81", ["阻断推进，不放行"], 200),
    ]
    x = M
    for code, short, col, desc, cwid in cards:
        img = R(img, (x, ty, x + cwid, ty + th), 18, fill=hx(col, 22), outline=hx(col, 100), width=1)
        img = R(img, (x + 1, ty + 22, x + 6, ty + th - 22), 2, fill=hx(col))
        img = T(img, (x + 22, ty + 22), code, font(28 if len(code) > 6 else 30), hx(col))
        if len(desc) == 1 and cwid <= 200:
            img = T(img, (x + 22, ty + 76), desc[0], font(22, False), hx("#E6EBFA"))
        else:
            img = T(img, (x + 22, ty + 66), short, font(20), hx("#E6EBFA"))
            for j, ln in enumerate(wrap_cjk(desc[0], font(20, False), cwid - 44)):
                img = T(img, (x + 22, ty + 96 + j * 28), ln, font(20, False), hx("#C3CEEE"))
        x += cwid + 20
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    figures = {
        "fig1-1048-vs-102.png": fig_data,
        "fig2-ltc-5-stages.png": fig_stages,
        "fig3-org-walls.png": fig_org,
        "fig4-12-stages-chain.png": fig_chain,
        "fig5-stage-gates.png": fig_gates,
    }
    for name, fn in figures.items():
        path = os.path.join(ASSETS, name)
        fn().convert("RGB").save(path, "PNG", optimize=True)
        im = Image.open(path)
        print(f"saved {path} {im.size} {os.path.getsize(path)} bytes")


if __name__ == "__main__":
    main()
