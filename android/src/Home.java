// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;
import java.nio.*;
import java.util.*;
final class Home {
    static ByteBuffer prepare(int[] pixels,int w,int h,boolean iron,boolean inverse){
        byte[] mono=new byte[640*640];
        Arrays.fill(mono,(byte)114);
        for(int y=0;y<h;y++)for(int x=0;x<w;x++){
            int p=pixels[y*w+x],r=(p>>>16)&255,g=(p>>>8)&255,b=p&255;
            int v=iron?255-r:(77*r+150*g+29*b+128)>>8;
            mono[(y+(640-h)/2)*640+x+(640-w)/2]=(byte)(!iron&&!inverse?255-v:v);
        }
        return ByteBuffer.wrap(mono);
    }
    static List<Boxes.Box> decode(Boxes tracker,float[] raw,int w,int h,float cut,int mask,boolean cautious){
        int dx=(640-w)/2,dy=(640-h)/2;
        List<Boxes.Box> found=new ArrayList<>();
        for(int i=0;i<raw.length;i+=6){
            int c=(int)raw[i+5];
            int kind=c==0?1:c==16?0:c==15?2:-1;
            float score=raw[i+4];
            if(kind<0||(mask&(1<<kind))==0||!(score>=cut&&score<=1))continue;
            float l=Math.max(0,(raw[i]-dx)/w),t=Math.max(0,(raw[i+1]-dy)/h);
            float r=Math.min(1,(raw[i+2]-dx)/w),b=Math.min(1,(raw[i+3]-dy)/h);
            if(l<r&&t<b&&(!cautious||(r-l)*(b-t)>.002f))found.add(new Boxes.Box(l,t,r,b,score,kind));
        }
        found.sort((a,b)->Float.compare(b.score,a.score));
        List<Boxes.Box> unique=new ArrayList<>();
        outer:for(Boxes.Box a:found){
            for(Boxes.Box b:unique){
                float inter=Math.max(0,Math.min(a.r,b.r)-Math.max(a.l,b.l))*Math.max(0,Math.min(a.b,b.b)-Math.max(a.t,b.t));
                if(a.overlap(b)>.52f||((a.kind==1)==(b.kind==1)&&inter>.85f*(a.r-a.l)*(a.b-a.t)))continue outer;
            }
            unique.add(a);
        }
        return tracker.track(unique);
    }
    static boolean uncertain(Boxes.Box a){
        return a.kind==1 && a.score<.55f && a.r-a.l>a.b-a.t;
    }
    static boolean retry(List<Boxes.Box> det){
        for(Boxes.Box a:det)if(uncertain(a))return true;
        return det.isEmpty();
    }
    static List<Boxes.Box> resolve(Boxes tracker,List<Boxes.Box> first,float[] second,int w,int h,float cut,int mask){
        List<Boxes.Box> candidates=decode(new Boxes(),second,w,h,cut,mask,true);
        List<Boxes.Box> keep=new ArrayList<>();
        for(Boxes.Box a:first)if(!uncertain(a))keep.add(a);
        outer:for(Boxes.Box a:candidates){
            if(uncertain(a))continue;
            for(Boxes.Box b:keep)if(a.overlap(b)>.4f)continue outer;
            keep.add(new Boxes.Box(a.l,a.t,a.r,a.b,a.score,a.kind));
        }
        return tracker.track(keep);
    }
}
