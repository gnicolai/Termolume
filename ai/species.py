# SPDX-License-Identifier: GPL-3.0-only
"""Offline SpeciesNet review and live crop classifier."""
import json,sys,struct,hashlib
from pathlib import Path
import numpy as np
import onnxruntime as ort
from PIL import Image

root=Path(__file__).resolve().parent
assets={'model.onnx':'68bc9b271a54096550d2bbb5397c64a4d659f3db9dd98bbe357c7862780ca698',
        'labelmap.txt':'4c212d2c5084dbaf0063dfb1aba20fcf8c956e851504781fef00406176e7ae79'}
it={'white-tailed deer':'cervo dalla coda bianca','european roe deer':'capriolo europeo','red deer':'cervo nobile','mule deer':'cervo mulo','fallow deer':'daino','wild boar':'cinghiale','red fox':'volpe rossa','cervidae family':'cervidi','blank':'vuoto','giraffe':'giraffa','gray wolf':'lupo grigio'}

def install():
    from urllib.request import urlopen
    url='https://huggingface.co/mgranberry/speciesnet-v4.0.3a-nhwc-uint8-onnx/resolve/24a80c4bdc4be59631e9ad3a7d9e54bb0627d83a/'
    for name,digest in assets.items():
        dest=root/name
        if dest.exists() and hashlib.sha256(dest.read_bytes()).hexdigest()==digest:continue
        print('Download',name,flush=True)
        tmp=dest.with_suffix('.part')
        try:
            with urlopen(url+name,timeout=180) as src,tmp.open('wb') as out:
                while data:=src.read(1024*1024):
                    out.write(data)
                    if out.tell()>225000000: raise ValueError('Unexpected file size')
            if hashlib.sha256(tmp.read_bytes()).hexdigest()!=digest: raise ValueError('SHA256 mismatch')
            tmp.replace(dest)
        finally: tmp.unlink(missing_ok=True)

def main():
    setup='--install' in sys.argv
    if setup: install()
    opts=ort.SessionOptions()
    opts.intra_op_num_threads=2
    net=ort.InferenceSession(str(root/'model.onnx'),opts,providers=['CPUExecutionProvider'])
    names=(root/'labelmap.txt').read_text(encoding='utf8').splitlines()
    if len(names)!=2498: raise ValueError('Unexpected label count')
    def predict(im):
        arr=np.asarray(im.resize((480,480),Image.Resampling.BILINEAR))[None]
        z=net.run(None,{'images':arr})[0][0]
        if z.shape!=(len(names),) or not np.isfinite(z).all():raise ValueError('Unexpected output')
        p=np.exp(z-z.max())
        return p/p.sum()
    if setup:
        predict(Image.new('RGB',(480,480)))
        print('SpeciesNet OK')
        return
    if '--live' in sys.argv:
        print("READY",flush=True)
        stream=sys.stdin.buffer
        while head:=stream.read(8):
            w,h=struct.unpack('<II',head)
            if not (1<=w<=4096 and 1<=h<=4096): raise ValueError('Invalid crop')
            im=Image.frombytes('RGB',(w,h),stream.read(w*h*3),'raw','BGR',w*3,-1)
            p=predict(im)
            idx=int(p.argmax())
            print(json.dumps(dict(Name=names[idx],Score=float(p[idx]))),flush=True)
        return
    en=sys.argv[1]=='en'
    buf=sys.stdin.buffer
    w,h=struct.unpack('<II',buf.read(8))
    if not (1<=w<=4096 and 1<=h<=4096):raise ValueError('Invalid frame')
    im=Image.frombytes('RGB',(w,h),buf.read(((w*3+3)&~3)*h),'raw','BGR',(w*3+3)&~3,-1)
    a,b,c,d=[round(float(v)*n) for v,n in zip(sys.argv[2:],(w,h,w,h))]
    if min(c-a,d-b)<4:raise ValueError('Selection too small')
    lines=['Termolume 0.13 | SpeciesNet 4.0.3a | ONNX CPU',f'{w} x {h}  |  ROI {a}, {b}, {c}, {d}',
           'Experimental scores only. Species unverified.' if en else 'Punteggi sperimentali. Specie non verificata.',
           'Same image twice. No geographic filter.' if en else 'Stessa immagine, due ritagli. Nessun filtro geografico.']
    tops=[]
    for margin in (0,.10):
        m=max(c-a,d-b)*margin
        p=predict(im.crop((max(0,a-m),max(0,b-m),min(w,c+m),min(h,d+m))))
        top=p.argsort()[::-1][:5]
        tops.append(top[0])
        lines.append(('\nMargin ' if en else '\nMargine ')+f'{margin:.0%}')
        for i in top:
            label=names[i]
            lines.append(f'{p[i]:6.2%}   '+(label if en else it.get(label,label)))
    if tops[0]!=tops[1]:lines.append('\n'+('Top label changes with crop.' if en else 'La prima ipotesi cambia con il ritaglio.'))
    lines.append('No labels saved to dataset.' if en else 'Nessuna etichetta aggiunta al dataset.')
    sys.stdout.buffer.write(('\n'.join(lines)+'\n').encode())
if __name__=='__main__':main()
