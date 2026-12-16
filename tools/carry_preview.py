from pathlib import Path
ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / 'src' / 'assets'
OUT = ROOT.parent  # 生成物はリポジトリの1階層上に出力
from PIL import Image
frames=[]
for j in range(5):
 a=Image.open(ASSETS / f'{j}.png')
 if (OUT / 'v31' / 'assets' / '0.png').exists():
  old=Image.open(OUT / 'v31' / 'assets' / f'{j}.png')
  for top,bot in [(0,14),(15,21)]:
   area=(0,208*top,1536,208*bot)
   assert a.crop(area).tobytes()==old.crop(area).tobytes()
 for i in range(8):
  f=a.crop((192*i,208*14,192*i+192,208*15))
  assert not set(color for _,color in f.getcolors()).intersection({(168,73,51,255),(243,155,114,255)})
  if not j:frames.append(Image.new('RGB',(768,208),'#191927'))
  if j<4:frames[i].paste(f,(192*j,0),f)
  x=34+[0,2,4,2,0,-2,-3,-2][i]//2
  y=82-[0,2,4,2,0,2,4,2][i]+85+[0,1,1,0,0,1,1,0][i]
  for u in [20,102]:
   assert f.getpixel((x+u,y))==(215,119,87,255)
   assert f.getpixel((x+u,y-12))==(215,119,87,255)
  assert f.getpixel((x+61,y-1))==(140,80,47,255)
frames[0].save(OUT / 'Clawd-Carry-v3.2.gif',save_all=True,append_images=frames[1:],duration=140,loop=0)
frames[2].save(OUT / 'parcel.png')
