from PIL import Image, ImageDraw, ImageFont
import os
RAIZ=os.path.join(os.path.dirname(__file__),'..')
def fonte(n,bold=False,mono=False):
    if mono: p='/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf' if bold else '/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf'
    else: p='/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf' if bold else '/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf'
    return ImageFont.truetype(p,n) if os.path.exists(p) else ImageFont.load_default()
def quadro(passo=3):
    img=Image.new('RGB',(1200,675),(1,4,9)); d=ImageDraw.Draw(img,'RGBA')
    d.ellipse([-240,-300,460,220],fill=(8,51,68,150)); d.ellipse([900,400,1340,840],fill=(8,74,110,90))
    d.rounded_rectangle([60,42,440,82],20,outline=(21,94,117),width=2)
    d.text((80,51),'$ local e privado · 127.0.0.1:2870',font=fonte(18,mono=True),fill=(103,232,249))
    d.text((60,98),'Segurança Digital em Grupo',font=fonte(50,True),fill=(236,254,255))
    d.text((62,160),'checklist anti-golpe · segredos mascarados',font=fonte(23),fill=(125,211,252))
    d.rounded_rectangle([60,205,700,625],24,fill=(8,47,73,90),outline=(34,211,238,70),width=2)
    d.text((92,222),'60/100',font=fonte(72,True,True),fill=(34,211,238))
    d.text((330,262),'nível médio · Família Exemplo',font=fonte(20),fill=(103,232,249))
    d.rounded_rectangle([92,320,668,595],16,fill=(1,4,9),outline=(22,78,99),width=2)
    linhas=[('$ Ana   100/100  completo',(74,222,128)),('$ Beto   40/100  falta MFA, senha, backup',(251,191,36)),
            ('$ Cida   40/100  falta senha, updates, tela',(251,191,36)),('$ Davi   60/100  falta MFA, backup',(251,191,36))]
    for i,(t,cor) in enumerate(linhas):
        if i<=passo: d.text((118,342+i*44),t,font=fonte(20,mono=True),fill=cor)
    if passo>=2: d.text((118,530),'$ plano: MFA primeiro (2 de 4)',font=fonte(20,mono=True),fill=(165,243,252))
    d.rounded_rectangle([735,205,1140,625],24,fill=(8,47,73,90),outline=(34,211,238,70),width=2)
    d.text((768,228),'Checklist do grupo',font=fonte(26,True),fill=(236,254,255))
    checks=[('MFA',50),('Senha única',50),('Atualizações',75),('Backup',50),('Bloqueio de tela',75)]
    for i,(nome,v) in enumerate(checks):
        y=282+i*66; d.text((768,y),f'{nome} — {v}%',font=fonte(19,mono=True),fill=(165,243,252))
        d.rounded_rectangle([768,y+28,1108,y+42],7,fill=(8,47,73))
        d.rounded_rectangle([768,y+28,768+int(340*v/100*min(1,passo/2)),y+42],7,fill=(34,211,238))
    return img
os.makedirs(os.path.join(RAIZ,'assets'),exist_ok=True)
quadro().save(os.path.join(RAIZ,'assets','print.png'))
frames=[quadro(i) for i in (1,2,3,3)]
frames[0].save(os.path.join(RAIZ,'assets','demo.gif'),save_all=True,append_images=frames[1:],duration=[650,650,1400,500],loop=0)
print('assets gerados')
