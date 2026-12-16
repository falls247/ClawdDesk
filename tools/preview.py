from pathlib import Path
ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / 'src' / 'assets'
OUT = ROOT.parent  # 生成物はリポジトリの1階層上に出力
from PIL import Image
images=[Image.open(ASSETS / f'{i}.png') for i in range(4)]
frames=[]
for i in range(8):
 p=Image.new('RGB',(768,624),'#171820')
 for j,a in enumerate(images):
  for k,r in enumerate([9,15,16]):
   f=a.crop((192*i,r*208,192*i+192,r*208+208));p.paste(f,(192*j,k*208),f)
 frames.append(p)
frames[0].save(OUT / 'Clawd-Wardrobe.gif',save_all=True,append_images=frames[1:],duration=110,loop=0)
p=Image.new('RGB',(7*106,12*110),'#171820')
for j,a in enumerate(images):
 for r in range(21):
  f=a.crop((384,r*208,576,r*208+208)).resize((99,108),0);p.paste(f,(106*(r%7),110*(j*3+r//7)),f)
p.save(OUT / 'looks.png')
