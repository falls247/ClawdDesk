from PIL import Image, ImageDraw, ImageOps
import math
from pathlib import Path
ROOT = Path(__file__).resolve().parent.parent
ASSETS = ROOT / 'src' / 'assets'

def phones(d,bx,by,bw,side=False):
 # Cyberpunk outfit: over-ear headphones with neon rings and a boom mic.
 # No pure black here: the gaze test counts black pixels as eyes.
 shell='#2a2d45';core='#3b3f63';neon='#ff2bd6';led='#22e8ff'
 def R(a,b,c,e,col):d.rectangle((bx+a,by+b,bx+c,by+e),col)
 def cup(u,v,w,h):
  R(u,v,u+w-1,v+h-1,shell);R(u+2,v+3,u+w-3,v+h-4,neon);R(u+4,v+6,u+w-5,v+h-7,core)
  R(u+w//2-2,v+h//2-3,u+w//2+2,v+h//2+3,led)
 if side:
  R(64,-11,90,-5,shell);R(68,-11,86,-10,led);R(72,-6,82,5,shell)
  cup(66,4,23,29)
  R(76,33,79,53,shell);R(32,50,79,53,shell);R(26,48,32,55,led)
  return
 R(14,-13,bw-15,-7,shell);R(22,-13,bw-23,-12,led)
 for a,c in ((4,14),(bw-15,bw-5)):R(a,-9,c,-3,shell)
 for a,c in ((-4,5),(bw-6,bw+3)):R(a,-5,c,8,shell)
 cup(-13,6,17,31);cup(bw-4,6,17,31)
 R(bw+3,37,bw+6,52,shell);R(bw-16,50,bw+3,53,shell);R(bw-20,48,bw-15,55,led)
for index,style in enumerate([0,1,2,5,6,7]):
 C='#d77757';K='black'
 sheet=Image.new('RGBA',(1536,4576));rows=[]
 for r,n in enumerate([6,8,8,4,5,8,6,6,6]):
  row=[]
  for i in range(n):
   a=Image.new('RGBA',(192,208));d=ImageDraw.Draw(a)
   run=r in [1,2]
   b=[[0,2,3,2,0,-1],[0,6,9,5,0,6,9,5],[0,6,9,5,0,6,9,5],[0,3,5,2],[-5,25,58,32,-4],[0,4,0,-6,-10,-10,-8,-4],[0,1,2,2,1,0],[0,3,1,4,2,3],[0,2,4,3,2,1]][r][i]
   t=style
   if r==4:b=([-6,11,21,15,-4] if style==2 else [-6,20,38,24,-4])[i]
   y=87-b;x=34+([0,-5,5,-4,3,0,0,0][i] if r==5 else 0)
   def rect(u,v,w,h,c=C):d.rectangle((x+u,y+v,x+u+w-1,y+v+h-1),c)
   rect(0,0,123,74)
   for j,u in enumerate([0,19,95,114]):
    s=1 if j in (0,3) else -1
    step=[0,2,4,2,0,-2,-4,-2][i]*s if run else 0
    lift=([0,5,9,5,0,0,0,0][(i+(4 if s<0 else 0))%8] if run else 0)
    if r==4 and b>0:step=(-1 if j<2 else 1)*6
    H=19+(0 if r==4 and b>0 else b)-lift
    for k in range(H):rect(u+round(step*k/H),74+k,9,1)
   for j in [0,1]:
    up=([0,20,38,16][i] if r==3 and j and t!=1 else b//2 if r==4 else (1-2*j)*step if run else (i%2*8 if j else (1-i%2)*8) if r==7 else 0)
    for k in range(19):rect(123+k if j else -1-k,37-round(up*(k+1)/19),1,19)
    if r==3 and j and t!=1:rect(134,37-up-9,13,21)
   for u in [19,95]:
    u+=8 if run else [-6,-3,0,4,6,0][i] if r==8 else [0,5,5,0,-5,-5][i] if r==6 else 0
    v=19+(9 if r in (7,8) else 0)
    if r==5:
     for k in range(5):rect(u+1+(2-abs(k-2)-1)*(6 if u<60 else -6),v-2+4*k,7,5,K)
    elif r in (3,4):
     for k in range(5):rect(u-6+k*4,v+3+abs(k-2)*4,5,6,K)
    elif r==0 and i==4:rect(u-2,v+9,13,3,K)
    else:rect(u,v,9,18,K)
   if r==6 and t==0:
    for k in range(3):rect(47+k*13,-19-(6 if i//2==k else 0),7,7)
   if r==7:
    for k in range(5):rect(26+15*k,80,11,6,'#76daca' if k<=i else '#66544e')
   if t==7 and r!=2:phones(d,x,y,123) # before the magnifier so the lens stays on top
   if r==8:
    m=x+99+[-6,-3,0,4,6,0][i];p=y+36
    d.line((m+12,p+12,m+30,p+30),'#38313a',8);d.ellipse((m-19,p-19,m+19,p+19),outline='#38313a',width=5)
    d.arc((m-12,p-12,m+12,p+12),195,245,fill='white',width=3)
   gold='#ffbf43';blue='#49418c';white='#fff8df';steel='#93a6b9';red='#ec434e';mint='#35d6be'
   def star(u,v,c=gold):
    rect(u-7,v,18,4,c);rect(u,v-7,4,18,c)
   if t==1:
    for k,w in enumerate([49,73,89,97,103,107]):rect((123-w)//2,-42+k*7,w,7,gold)
    rect(1,-6,121,8,'#e99a30');rect(42,-44,39,38,'#ffda70');rect(56,-38,11,25,'#ae6c25');rect(49,-31,25,11,'#ae6c25')
    q=round(7*math.sin(i*2));rect(130,-10+q,8,57,steel);rect(120,-19+q,28,15,steel)
    for u in [120,140]:rect(u,-30+q,8,12,steel)
    rect(126,36,16,12)
   if t==2:
    for k,(l,w) in enumerate([(33,9),(29,18),(30,28),(34,38),(35,51),(28,65),(23,75),(19,84),(13,96)]):rect(l,-63+k*7,w,7,blue)
    rect(10,-13,103,9,'#9274d9');rect(-4,-5,131,8,'#342966')
    for u,v in [(38,-51),(62,-33),(35,-24),(85,-21),(52,-40)]:rect(u,v,5,5,white)
    rect(55,-14,14,11,gold);star(133,-27+i%3*6);star(-10,-42-i%3*4, mint)
   if t==5:
    rect(5,-10,113,13,'#525978');rect(14,-21,95,12,'#525978');rect(37,-32,49,12,'#525978')
    rect(48,-20,27,21,steel);rect(55,-16,13,13,'#f8ecae')
    rect(-9,62,141,12,red)
    for k in range(6):rect(-12-k*3,65+k*4+i%2*4,16,5,red)
    if r==6:star(134,-30+i%3*5)
   if t==6:
    # White headband knotted on the right, and a dumbbell in the right hand.
    band='#fdfdfd';fold='#d9dde6';iron='#59607a';shine='#b9c1d3'
    rect(-2,4,127,9,band);rect(-2,11,127,2,fold)
    rect(118,1,9,14,band);rect(125,5,14,4,band);rect(126,11,12,4,band)
    cx,cy=(140,38-up) if r==3 else (141,46-up)
    rect(cx-2,cy-15,5,30,'#c0c6cf')
    for v in (cy-19,cy+10):rect(cx-10,v,21,9,iron);rect(cx-10,v,21,3,shine)
   if r==6 and t!=0:
    for k in range(3):rect(45+k*14,46-(4 if i//2==k else 0),7,7,white)
   if r==2:a=ImageOps.mirror(a)
   # The mic stays on the right even when running left.
   if r==2 and t==7:phones(ImageDraw.Draw(a),192-x-123,y,123)
   assert 0<a.getbbox()[0] and a.getbbox()[2]<192 and a.getbbox()[1]>0 and a.getbbox()[3]<208
   row.append(a);sheet.paste(a,(192*i,208*r))
  rows.append(row)
 colors=['#ffbe42','#49d8cb','#ec526f','#a18cf7']
 for r in range(13):
  for i in range(6 if r==10 else 8): # busy: same 6 frames as row 7, so the lamps never rewind
   b=[0,2,4,2,0,-2,-3,-2][i];x=34;y=87-b
   f=Image.new('RGBA',(192,208));d=ImageDraw.Draw(f)
   C='#d77757';K='#100f16';W='#fff5dc';B='#343653';Y=colors[0];T=colors[1]
   def box(u,v,w,h,c=C):d.rectangle((x+u,y+v,x+u+w-1,y+v+h-1),fill=c)
   def star(u,v,c):
    box(u-7,v-2,15,5,c);box(u-2,v-7,5,15,c)
   if r in [10,11]:
    src=sheet
    row=7 if r==10 else 3;j=i%([6,4][r-10]);f=src.crop((192*j,row*208,192*j+192,row*208+208));d=ImageDraw.Draw(f)
    if r==11:
     for k in range(11):box((k*49+i*5)%167-24,-82+(k*19+i*8)%71,6,9,colors[k%4])
   else:
    if r==5:y=82-[0,2,4,2,0,2,4,2][i];x+=b//2
    if r==2:y=113-b//2
    if r==1:y=96-b
    if r==3:y=87-([0,-4,8,15,21,16,8,1] if style==2 else [0,-4,14,28,38,30,14,1])[i]
    if r==6:x+=b*2
    if r==7:x+=[-6,-4,0,4,6,4,0,-4][i]
    if r==12:y=87-[0,3,-3,-4,-2,1,1,0][i]
    H=56 if r==2 else 74
    box(0,0,123,H)
    for j,u in enumerate([0,19,95,114]):
     step=b*(1 if j%2 else -1) if r==5 else 0
     if r==5:
      lift=[0,4,9,5,0,0,0,0][(i+(4 if j in (0,2) else 0))%8]
      box(u+step,H,9,184-y-H-lift)
     else:box(u+step,H,9,10 if r==2 else 18)
    for j,u in enumerate([] if r==5 else [123] if r==12 else [-19,123]):
     box(u, (H//2)+(i%2*10 if j else 10-i%2*10) if r in [0,6] else H//2,19,17)
    for u in [19,95]:
     if r in [1,2]:box(u-4,29,19,5,K)
     elif r==7:
      box(u-6,15,22,22,W);box(u-3+int(6*math.cos(i*.785)),19+int(6*math.sin(i*.785)),9,12,K)
     elif r==6:
      box(u,23,9,12,K)
      for l in range(4):box(u-8+l*6,10+3*(l if u<50 else 3-l),7,5,K)
     elif r==8 and i==5:box(u,28,10,4,K)
     elif r==12 and i in (2,3,4):box(u-2,26,14,6,K)
     else:box(u,15 if r==3 else 19,10,24 if r==3 else 18,K)
    if r==0:
     f=Image.new('RGBA',(192,208));d=ImageDraw.Draw(f)
     x=y=0
     # Side view, fixed feet and notebook on the same baseline.
     lean=[0,0,1,1,0,-1,-1,0][i]
     top=92+[1,0,0,1,0,0,1,0][i]
     for u in (89,104,154,169):
      box(u,151,9,27)
      box(u-3,173,12,7)
     box(81+lean,top,99,158-top)
     for u in [89,137]:
      box(u+lean+(style==7),top+21,9,13,K)
     # The desk stays fixed. A small follow-through at the wrist after each tap.
     box(40,172,61,8,'#7c8291')
     box(40,172,61,3,'#c0c6cf')
     for j in range(6):
      hit=(i in (0,5) and j==1) or (i in (2,6) and j==3)
      box(44+j*9,170 if hit else 167,8,3 if hit else 6,'#55e3db' if hit else '#646a78')
     for k in range(9):
      box(10+4*k,132+5*k,8,7,'#777e8d')
      box(15+4*k,132+5*k,3,5,'#b4bcca')
     for j in [0,1]:
      lift=([0,4,7,6,3,0,5,6],[6,4,0,3,7,4,0,4])[j][i]
      sx=(81 if j==0 else 100)+lean
      sy=top+48
      tx=(57 if j==0 else 79)-lift//3
      ty=165-lift
      arm='#bd654b' if j==0 else C
      for k in range(13):
       u=k/12
       px=round(sx+(tx-sx)*u)
       py=round(sy+(ty-sy)*u-(10*u*(1-u) if j else 0))
       if j and px>=86:box(px-5,py+2,10,5,'#bb6046')
       height=min(11,ty-py)
       if height>0:box(px-5,py-5,11,height,arm)
      # Shared square-ended hand, 13 by 11 pixels.
      for yy in range(ty-5,ty+6):
       if j and f.getpixel((tx+7,yy))==(215,119,87,255):box(tx+7,yy,1,1,"#bb6046")
      box(tx-6,ty-5,13,11,arm)
    if r in [1,2,8]:
     if r==8:star(-12,-22+b,Y);star(131,-34-b,W)
     if r==2:box(-12,39,146,36,'#60569b');box(-12,39,146,8,'#c8bcff')
     if r!=8:
      for j in range(1+(r==2)):
       u=127-j*23;v=-44-j*21-i*2
       box(u,v,17,4,W);box(u,v+14,17,4,W)
       for l in range(4):box(u+12-4*l,v+l*4,5,5,W)
    if r==3:star(-13,6,Y);star(135,12,T)
    if r==4:
     for j in range(3):
      v=-19+(i*9+j*27)%78;u=[-13,112,134][j]
      for l in range(3):box(u-2*l,v+l*4,5+l*4,5,'#56c9ff')
      box(u-1,v+9,4,4,W)
    if r==6:
     for j in [0,1]:
      for k in [0,1]:box(120+j*16,-50+k*16,6,10,'#ff4557');box(115+j*21,-44+k*16,11,5,'#ff4557')
    if r==7:
     for j in range(3):star(60+round(60*math.cos(i*.785+j*2.1)),(-68 if style else -24)+round(5*math.sin(i*.785+j*2.1)),Y)
    if r==9:
     box(0,50,123,19,B)
     for j in range(5):box(13+21*j,55,14,9,T if j<=i else '#65637d')
   if style in (1,2,5) and (r<10 or r==12):
    cx,cy,width=(81+lean,top,99) if r==0 else (x,y,123)
    height={1:44,2:63,5:32}[style]
    hat=sheet.crop((34,87-height,157,87))
    if style==1:
     ImageDraw.Draw(hat).rectangle((120,0,122,36),fill=(0,0,0,0))
    if style==2:
     # Keep only the hat and brim.
     hat=sheet.crop((30,24,161,87))
     if r==5:ImageDraw.Draw(hat).rectangle((125,0,130,54),fill=(0,0,0,0))
    if r==0:hat=hat.resize((width,round(height*.85)),0)
    f.alpha_composite(hat,(cx+(width-hat.width)//2,cy-hat.height))
    if style==5:
     scarf='#ec434e'
     if r==0:
      d.rectangle((cx+27,cy+50,cx+width+4,cy+59),scarf)
      d.rectangle((cx+width-7,cy+57,cx+width+3,cy+72+i%2*3),scarf)
     else:
      yy=37 if r in (2,5) else 48 if r in (9,12) else 61
      box(-6,yy,135,10,scarf)
      for j in range(5):box(-10-j*3,yy+5+j*4+i%2*3,15,5,scarf)
   if style==6 and (r<10 or r==12):
    bx,by,bw=(81+lean,top,99) if r==0 else (x,y,123)
    L=8 if r==0 else 14
    band='#fdfdfd'
    d.rectangle((bx-2,by+4,bx+bw+1,by+12),band);d.rectangle((bx-2,by+11,bx+bw+1,by+12),'#d9dde6')
    d.rectangle((bx+bw-5,by+1,bx+bw+3,by+14),band)
    d.rectangle((bx+bw+2,by+5,bx+bw+1+L,by+8),band);d.rectangle((bx+bw+2,by+11,bx+bw+L,by+14),band)
   if style==7 and (r<10 or r==12):
    if r==0:phones(d,88+lean,top,99,True)
    else:phones(d,x,y,123)
   if r==12:
    # Front view: the keyboard stays fixed. Enter is on the viewer's left, so the
    # left fist slams an L-shaped (ISO style) Enter key.
    def kb(u,v,w,h,c):d.rectangle((34+u,87+v,34+u+w-1,87+v+h-1),fill=c)
    hit=i in (2,3,4)
    kb(-16,62,155,24,'#5d6372');kb(-16,62,155,3,'#9aa1af')
    for row in range(2):
     for k in range(8):kb(23+k*14,67+row*9,11,6,'#8a91a0')
    press=3 if hit else 0
    face,edge=('#55e3db','#ffffff') if hit else ('#c0c6cf','#e3e7ee')
    # Narrow stem on top at the outer (left) side, wide row below.
    kb(-12,65+press,14,9,face);kb(-12,74+press,30,8-press,face)
    kb(-12,65+press,14,2,edge);kb(2,74+press,16,2,edge)
    hx,hy=[(-23,14),(-15,-26),(3,60+press),(3,60+press),(3,60+press),(-15,28),(-19,42),(-17,48)][i]
    d.line((34-5,y+30,34+hx,87+hy),C,15)
    kb(hx-9,hy-8,19,17,C)
    if i==1:
     for k in range(3):kb(-9,-34+k*8,6,3,W)
    if i in (2,3):
     for u,v,w,h in [(-16,52,4,9),(22,52,4,9),(-25,62,8,3),(23,62,8,3)]:kb(u,v,w,h,'#ffbf43' if i==2 else W)
   if r==5:
    # Both palms and the parcel share an anchor, including the settling motion.
    top=45+[0,1,1,0,0,1,1,0][i]
    base=top+40
    for side in [0,1]:
     def limb(u,v,w,h,color):
      box(123-u-w if side else u,v,w,h,color)
     limb(-14,45,24,24,C)
     limb(-10,60,32,17,C)
     limb(-11,57,32,16,C)
    box(14,top,95,40,'#8c502f')
    box(17,top+3,89,33,'#de994e')
    box(17,top+3,89,6,'#f3bb70')
    box(17,top+9,89,2,'#b36e39')
    box(54,top+1,15,35,'#ffda93')
    box(54,top+1,15,8,'#ffe9bb')
    box(76,top+13,21,11,W)
    box(79,top+16,13,2,'#8c502f')
    box(79,top+20,8,2,'#8c502f')
    for side in [0,1]:
     limb(0,base-20,21,22,C)
     limb(5,base-14,33,21,C)
     limb(0,base-17,17,15,C)
     limb(6,base-10,29,15,C)
     limb(17,base-15,13,13,C)
   assert all(0<t<z for t,z in zip(f.getbbox(),(192,208,192,208))), (r,i,f.getbbox())
   sheet.paste(f,(192*i,208*(r+9)))
 sheet.save(ASSETS / f"{index}.png")

mix=Image.new("RGBA",(1536,4576))
for r,idx in enumerate([0,3,3,4,5,0,2,1,3,5,2,2,2,4,1,3,2,5,1,1,0,4]):
 with Image.open(ASSETS / f"{idx}.png") as atlas:
  mix.paste(atlas.crop((0,r*208,1536,r*208+208)),(0,r*208))
mix.save(ASSETS / "6.png")
