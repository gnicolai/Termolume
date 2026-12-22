// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;
import java.util.*;

final class Boxes {
    static final class Box {
        final float l,t,r,b,score;
        final int kind;
        int id;
        Box(float l,float t,float r,float b,float score,int kind){
            this.l=l;this.t=t;this.r=r;this.b=b;this.score=score;this.kind=kind;
        }
        float overlap(Box o){
            float a=Math.max(0,Math.min(r,o.r)-Math.max(l,o.l))*Math.max(0,Math.min(b,o.b)-Math.max(t,o.t));
            return a/((r-l)*(b-t)+(o.r-o.l)*(o.b-o.t)-a);
        }
    }
    int sequence;
    List<Box> previous=Collections.emptyList();
    List<Box> decode(float[][] p,int w,int h,float threshold,int mask){
        float x=(640-w)/2,y=(640-h)/2;
        ArrayList<Box> all=new ArrayList<>();
        for(int i=0;i<p[0].length;i++){
            int c=0;
            for(int j=1;j<=2;j++)if(p[4+j][i]>p[4+c][i])c=j;
            float s=p[4+c][i];
            if(!(s>=threshold&&s<=1)||(mask&(1<<c))==0)continue;
            float cx=p[0][i]*640-x,cy=p[1][i]*640-y,dx=p[2][i]*320,dy=p[3][i]*320;
            float l=Math.max(0,(cx-dx)/w),r=Math.min(1,(cx+dx)/w),t=Math.max(0,(cy-dy)/h),b=Math.min(1,(cy+dy)/h);
            if(l<r&&t<b)all.add(new Box(l,t,r,b,s,c));
        }
        return track(all);
    }
    List<Box> track(List<Box> all){
        ArrayList<Box> keep=new ArrayList<>();
        all.sort((a,b)->Float.compare(b.score,a.score));
        Set<Integer> used=new HashSet<>();
        outer:for(Box a:all){
            for(Box b:keep)if(a.kind==b.kind&&a.overlap(b)>.45f)continue outer;
            float best=.25f;
            for(Box b:previous)if(a.kind==b.kind&&!used.contains(b.id)&&a.overlap(b)>best){
                best=a.overlap(b);a.id=b.id;
            }
            if(a.id==0)a.id=++sequence;
            used.add(a.id);keep.add(a);
            if(keep.size()==32)break;
        }
        return previous=keep;
    }
}
