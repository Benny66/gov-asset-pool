"""生成「公物仓」品牌 logo 与 favicon。

设计语言：深藏青圆角方块 + 白色屋檐与三层货架线（方案 A）。
线宽与层间距按 36px 最小使用尺寸反推，保证侧边栏小图标不粘连。
可直接重跑：python3 docs/brand/make_logo.py
"""
from PIL import Image, ImageDraw
import os

BASE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(BASE))

SUPER = 2048  # 超采样画布，缩回 512 获得抗锯齿
NAVY = (30, 58, 92, 255)      # #1E3A5C 品牌深藏青
NAVY_DEEP = (15, 43, 70, 255)  # #0F2B46 favicon 底
WHITE = (255, 255, 255, 255)


def px(v):
    """512 坐标系 -> 超采样坐标系"""
    return int(v * SUPER / 512)


def round_line(draw, pts, width, color):
    """带圆头的折线：逐段粗线 + 端点圆，模拟 SVG stroke-linecap=round"""
    w = px(width)
    for i in range(len(pts) - 1):
        draw.line([(px(pts[i][0]), px(pts[i][1])),
                   (px(pts[i + 1][0]), px(pts[i + 1][1]))], fill=color, width=w)
    r = w / 2
    for (x, y) in pts:
        draw.ellipse([px(x) - r, px(y) - r, px(x) + r, px(y) + r], fill=color)


def build_mark():
    img = Image.new("RGBA", (SUPER, SUPER), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    # 圆角方块底（留 26/512 外边距，圆角 100）
    d.rounded_rectangle([px(26), px(26), px(486), px(486)],
                        radius=px(100), fill=NAVY)
    # 屋檐
    round_line(d, [(140, 256), (256, 152), (372, 256)], 38, WHITE)
    # 左侧立柱，把三层串成货架
    round_line(d, [(140, 306), (140, 428)], 32, WHITE)
    # 三层货架线：间距 62 > 线宽 34，保证 36px 下仍有间隙
    round_line(d, [(190, 310), (346, 310)], 34, WHITE)
    round_line(d, [(190, 372), (346, 372)], 34, WHITE)
    round_line(d, [(190, 434), (286, 434)], 34, WHITE)
    return img.resize((512, 512), Image.LANCZOS)


def main():
    mark = build_mark()
    mark.save(os.path.join(BASE, "logo-512.png"))

    # favicon：实底（浏览器标签栏是浅色/深色不定，实底更稳）
    fav_bg = Image.new("RGBA", (512, 512), NAVY_DEEP)
    fav_bg.alpha_composite(mark)
    fav_bg.resize((64, 64), Image.LANCZOS).save(os.path.join(BASE, "favicon-64.png"))

    # 预览：36px 真实尺寸在四种底色上的表现（放大 3 倍便于肉眼判断）
    small = mark.resize((36, 36), Image.LANCZOS)
    prev = Image.new("RGB", (4 * 140, 140), (255, 255, 255))
    for i, c in enumerate([(11, 33, 54), (15, 43, 70), (255, 255, 255), (245, 247, 250)]):
        box = Image.new("RGB", (140, 140), c)
        box.paste(small, (52, 52), small)
        prev.paste(box, (i * 140, 0))
    prev.resize((prev.width * 3, prev.height * 3), Image.NEAREST).save("/tmp/logo-compare.png")
    print("generated: docs/brand/logo-512.png, docs/brand/favicon-64.png")


if __name__ == "__main__":
    main()
