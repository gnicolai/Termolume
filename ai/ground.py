# SPDX-License-Identifier: GPL-3.0-only
"""MegaDetector V6 Compact. Local CPU inference, RGB NCHW, one-to-many head."""
import json, struct, sys, time
from pathlib import Path
import numpy as np
from ai_edge_litert.interpreter import Interpreter

ROOT=Path(__file__).resolve().parent

def unpack(buf,w,h,inverse=False):
    a=np.frombuffer(buf,np.uint8).reshape(h,(w*3+3)&~3)[:,:w*3].reshape(h,w,3)[::-1]
    return 255-a if inverse else a

def prepare(image,n):
    h,w=image.shape[:2]
    scale=n/max(w,h)
    a,b=max(1,round(w*scale)),max(1,round(h*scale))
    x,y=(n-a)//2,(n-b)//2
    # Pixel-center bilinear sampling with clamped borders.
    def axis(src,dst):
        t=np.clip((np.arange(dst,dtype=np.float32)+.5)*(src/dst)-.5,0,src-1)
        lo=t.astype(np.int32)
        return lo,np.minimum(lo+1,src-1),t-lo.astype(np.float32)
    l,r,dx=axis(w,a)
    u,d,dy=axis(h,b)
    dx=dx[None,:,None]
    dy=dy[:,None,None]
    def line(rows):
        return image[rows[:,None],l,::-1]*(1-dx)+image[rows[:,None],r,::-1]*dx
    canvas=np.full((n,n,3),114,dtype=np.float32)
    canvas[y:y+b,x:x+a]=line(u)*(1-dy)+line(d)*dy
    return np.ascontiguousarray(canvas.transpose(2,0,1)[None]/255),(x/n,y/n,a/n,b/n)

def decode(raw,geom,threshold,limit):
    x,y,w,h=geom
    a=raw[0].T
    scores=a[:,4:].max(axis=1)
    ids=np.flatnonzero(np.isfinite(a).all(axis=1)&(scores>=threshold)&(scores<=1))
    result=[]
    for i in ids[np.argsort(-scores[ids])[:1500]]:
        cx,cy,bw,bh=map(float,a[i,:4])
        l,r=max(0.,(cx-bw/2-x)/w),min(1.,(cx+bw/2-x)/w)
        t,b=max(0.,(cy-bh/2-y)/h),min(1.,(cy+bh/2-y)/h)
        if l>=r or t>=b: continue
        c=int(a[i,4:].argmax())
        def duplicate(q):
            inter=max(0,min(r,q['R'])-max(l,q['L']))*max(0,min(b,q['B'])-max(t,q['T']))
            return c==q['C'] and inter>.45*((r-l)*(b-t)+(q['R']-q['L'])*(q['B']-q['T'])-inter)
        if not any(map(duplicate,result)):
            result.append(dict(C=c,S=float(scores[i]),L=l,T=t,R=r,B=b))
            if len(result)>=limit: break
    return result

class Ground:
    def __init__(self):
        self.models={}
    def detect(self,image,size=640,threshold=.25,limit=32):
        if size not in self.models:
            m=Interpreter(model_path=str(ROOT/f'mdv6-yolov10c_{size}_fp16.tflite'),num_threads=3)
            m.allocate_tensors()
            i,=m.get_input_details()
            o,=m.get_output_details()
            if tuple(i['shape'])!=(1,3,size,size) or tuple(o['shape'])!=(1,7,21*(size//32)**2) or i['dtype']!=np.float32 or o['dtype']!=np.float32:
                raise ValueError('Unexpected MegaDetector model')
            self.models[size]=(m,i['index'],o['index'])
        m,i,o=self.models[size]
        rgb,geom=prepare(image,size)
        m.set_tensor(i,rgb)
        m.invoke()
        return decode(m.get_tensor(o),geom,threshold,limit)

class Adaptive:
    """Start with detail, probe every fourth frame and revisit uncertain targets."""
    def __init__(self):
        self.index=0
        self.detail=0
        self.previous=0
    def size(self):
        return 640 if self.index%4==0 or self.detail else 320
    def observe(self,boxes):
        size=self.size()
        animals=[b for b in boxes if b['C']==0]
        weak=any(b['S']<.55 or (b['R']-b['L'])*(b['B']-b['T'])<.015 for b in animals)
        if size==320 and (weak or len(animals)<self.previous):
            self.detail=2
        elif self.detail:
            self.detail-=1
        self.previous=len(animals)
        self.index+=1

if __name__=='__main__':
    net=Ground()
    adaptive=Adaptive() if '--adaptive' in sys.argv else None
    live_size=320 if '--fast' in sys.argv else 640
    for size in ([640,320] if adaptive or '--check' in sys.argv else [live_size]):
        net.detect(np.zeros((480,640,3),np.uint8),size)
    if '--check' in sys.argv:
        print('MegaDetector V6 Compact 640 + 320 OK')
        sys.exit(0)
    print('READY',flush=True)
    stream=sys.stdin.buffer
    while header:=stream.read(9):
        w,h,inv=struct.unpack('<IIB',header)
        if not (1<=w<=4096 and 1<=h<=4096): raise ValueError('Invalid frame')
        frame=unpack(stream.read(((w*3+3)&~3)*h),w,h,inv)
        boxes=net.detect(frame,adaptive.size() if adaptive else live_size)
        if adaptive: adaptive.observe(boxes)
        print(json.dumps(boxes),flush=True)
