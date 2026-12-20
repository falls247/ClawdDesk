"""README用のサンプルGIFを src/assets から生成し media/demo.gif に保存する。要Pillow。"""
from pathlib import Path
from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / 'src' / 'assets'
OUT = ROOT / 'media' / 'demo.gif'
W, H, SCALE = 192, 208, 2  # フレームサイズと縮小率
BG = '#171820'

# motion.go の counts/periods と reactions.go の init() に対応（行 0〜21）
COUNTS = [6, 8, 8, 4, 5, 8, 6, 6, 6] + [8] * 10 + [6] + [8] * 2
PERIODS = [290, 82, 82, 145, 125, 140, 220, 155, 180,
           105, 270, 360, 105, 140, 140, 115, 140, 275, 150, 145, 150, 90]
# 通常待機, タイピング, Enterキー, エージェント作業, 完了, 荷物運び, 汗, 怒り, 目回し, 夜間, 居眠り
SEQUENCE = [0, 9, 21, 19, 20, 14, 13, 15, 16, 17, 10]
SHOW_MS = 1600  # 1動作あたりの表示時間

sheets = [Image.open(ASSETS / f'{i}.png').convert('RGBA') for i in range(6)]
cw, ch = W // SCALE, H // SCALE
frames, durations = [], []
for row in SEQUENCE:
    n, period = COUNTS[row], PERIODS[row]
    for k in range(max(n, SHOW_MS // period)):
        i = k % n
        canvas = Image.new('RGB', (cw * len(sheets), ch), BG)
        for j, sheet in enumerate(sheets):
            f = sheet.crop((W * i, H * row, W * i + W, H * row + H)).resize((cw, ch), Image.Resampling.NEAREST)
            canvas.paste(f, (cw * j, 0), f)
        frames.append(canvas)
        durations.append(period)

OUT.parent.mkdir(exist_ok=True)
frames[0].save(OUT, save_all=True, append_images=frames[1:], duration=durations, loop=0, optimize=True)
print(OUT, OUT.stat().st_size, 'bytes', len(frames), 'frames')
