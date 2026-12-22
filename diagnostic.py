# SPDX-License-Identifier: GPL-3.0-only
"""Embedded diagnostic. Read exactly one frame from Termolume, never the clipboard."""
import sys
import json
import struct
import contextlib
import math
from pathlib import Path


def overlap(a, b):
    area = lambda q: max(0, q[2]-q[0])*max(0, q[3]-q[1])
    inter = area((max(a[0], b[0]), max(a[1], b[1]), min(a[2], b[2]), min(a[3], b[3])))
    return inter / max(1e-10, area(a)+area(b)-inter)


def extract(model, image, size):
    if hasattr(model,"models"): return model.detect(image,size,.01,300)
    out = model.net.predict(source=image, imgsz=size, conf=.01, iou=.45, max_det=300,
                            device="cpu", verbose=False, save=False)[0].boxes
    return [dict(C=int(c), S=float(s), L=l, T=t, R=r, B=b)
            for (l,t,r,b),s,c in zip(out.xyxyn.tolist(), out.conf.tolist(), out.cls.tolist())]


def variants(model, image, roi):
    yield "BASE 640", model.detect(image)
    for size in ((640,320) if hasattr(model,"models") else (640,320,960)):
        yield "TEST "+str(size), extract(model,image,size)
    h,w=image.shape[:2]
    import numpy as np
    # Keep the entire scene, reducing its apparent scale at the same network size.
    small=image[::2,::2]
    y=(h-small.shape[0])//2
    x=(w-small.shape[1])//2
    canvas=np.full_like(image,114)
    canvas[y:y+small.shape[0],x:x+small.shape[1]]=small
    bounds=(x/w,y/h,(x+small.shape[1])/w,(y+small.shape[0])/h)
    yield "PAD 50%", remap(extract(model,canvas,640),bounds,True)
    if roi:
        l,t,r,b=roi
        dx,dy=(r-l)*.30,(b-t)*.30
        left,top=max(0,int((l-dx)*w)),max(0,int((t-dy)*h))
        right,bottom=min(w,math.ceil((r+dx)*w)),min(h,math.ceil((b+dy)*h))
        if right-left>=4 and bottom-top>=4:
            crop=np.ascontiguousarray(image[top:bottom,left:right])
            bounds=(left/w,top/h,right/w,bottom/h)
            yield "CROP 640",remap(extract(model,crop,640),bounds,False)


def remap(rows, bounds, inverse):
    l,t,r,b=bounds
    result=[]
    for box in rows:
        d=box.copy()
        for key,base,length in (("L",l,r-l),("R",l,r-l),("T",t,b-t),("B",t,b-t)):
            v=(box[key]-base)/length if inverse else base+box[key]*length
            d[key]=min(1.,max(0.,v))
        if d["R"]>d["L"] and d["B"]>d["T"]:
            result.append(d)
    return result


def summary(model, image, roi, en):
    labels=["Boar","Red deer","Roe deer"] if en else ["Cinghiale","Cervo","Capriolo"]
    md=hasattr(model,"models")
    name="MDV6" if md else "BAMBI"
    if md: labels=["Animal","Person","Vehicle"] if en else ["Animale","Persona","Veicolo"]
    h,w=image.shape[:2]
    text=["Termolume 0.13 | %s | %d x %d"%(name,w,h)]
    if roi:
        text.append(("Selection" if en else "Selezione")+" (L,T,R,B): "+", ".join("%.3f"%x for x in roi))
    text.extend(["White = original / originale. Black = inverted / invertita.",
                 "BASE: 25%, max 32. TEST / PAD / CROP: 1%, max 300.",
                 "PAD = half size on grey. CROP = selection plus margin." if en else
                 "PAD = scena dimezzata su grigio. CROP = selezione con margine.",
                 "Scores after filtering. Center inside selection is a weak match only." if en else
                 "Punteggi dopo i filtri. Un centro nella selezione da solo non conferma la specie."])
    maps=[]
    for name,src in (("White",image),("Black",255-image)):
        for tag,found in variants(model,src,roi):
            boxes=[]
            for d in found:
                rect=tuple(d[k] for k in ("L","T","R","B"))
                if not all(map(math.isfinite,rect+(d["S"],))) or d["C"] not in range(3):
                    continue
                x,y=(d["L"]+d["R"])/2,(d["T"]+d["B"])/2
                inside=not roi or roi[0]<=x<=roi[2] and roi[1]<=y<=roi[3]
                boxes.append(dict(d,Inside=bool(inside),IoU=overlap(roi,rect) if roi else 0.))
            title=("MDV6 " if md else "BAMBI ")+name+" "+tag
            maps.append(dict(Title=title,Boxes=boxes,Ground=md))
            center=[b for b in boxes if b["Inside"]]
            match=[b for b in boxes if b["IoU"]>=.25]
            text.append("\n%s | total %d"%(title,len(boxes)))
            if roi:
                text[-1]+=" | center %d | IoU >= 0.25: %d"%(len(center),len(match))
            for i,label in enumerate(labels):
                group=[b for b in boxes if b["C"]==i]
                if not group:
                    continue
                inside=[b for b in group if b["Inside"]]
                best=max(inside or group,key=lambda b:b["S"])
                line="  %-11s %5.1f%%   x %d-%d  y %d-%d"%(label,100*best['S'],best['L']*w,best['R']*w,best['T']*h,best['B']*h)
                if roi:
                    line+=(" IN" if inside else " OUT")+"  IoU %.3f"%best["IoU"]
                text.append(line)
    text.append("\nIN = center inside / centro dentro. OUT = only outside / solo fuori.")
    text.append("Best score per class, prioritizing IN. Repeated tests are not independent." if en else
                "Miglior punteggio per specie, con precedenza a IN. Prove sullo stesso fotogramma non indipendenti.")
    return "\n".join(text),maps
def run():
    path,language,engine,*region=sys.argv[1:]
    sys.path.insert(0,path)
    with contextlib.redirect_stdout(sys.stderr):
        if engine=="MDV6":
            from ground import unpack,Ground as Engine
        else:
            from wildlife import unpack,Wildlife as Engine
        w,h=struct.unpack("<II", sys.stdin.buffer.read(8))
        data=sys.stdin.buffer.read(((w*3+3)&~3)*h)
        image=unpack(data,w,h,False)
        model=Engine()
        report,maps=summary(model,image,tuple(map(float,region)),language=="en")
    sys.stdout.buffer.write(json.dumps({"Text":report,"Maps":maps}, allow_nan=False).encode())


if __name__=="__main__":
    run()
