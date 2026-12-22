// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;
import android.graphics.*;
import android.graphics.drawable.Drawable;

final class Glyph extends Drawable {
    static final int MOON=0, POWER=1, FOCUS=2, AI=3, SETTINGS=4, FULL=5, PHOTO=6, REC=7, STOP=8, CLOSE=9, BATTERY=10, ZOOM=11, WIFI=12;
    final int kind,size;
    final Paint p=new Paint(Paint.ANTI_ALIAS_FLAG);
    Glyph(int id,int px,int color){
        kind=id;size=px;p.setColor(color);p.setStyle(Paint.Style.STROKE);
        p.setStrokeWidth(1.8f);p.setStrokeCap(Paint.Cap.ROUND);p.setStrokeJoin(Paint.Join.ROUND);
    }
    void line(Canvas c,float a,float b,float x,float y){c.drawLine(a,b,x,y,p);}
    void circle(Canvas c,float x,float y,float r){c.drawCircle(x,y,r,p);}
    public void draw(Canvas c){
        Rect b=getBounds();c.save();c.translate(b.left,b.top);c.scale(b.width()/24f,b.height()/24f);
        Path q=new Path();
        switch(kind){
            case MOON:q.moveTo(20.8f,14);q.cubicTo(18,25,1,22,3,10);q.quadTo(4,4,10,3);q.cubicTo(6,9,13,17,20.8f,14);c.drawPath(q,p);break;
            case POWER:c.drawArc(3,3,21,21,-54,288,false,p);line(c,12,2,12,11);break;
            case FOCUS:case FULL:
                for(int i=0;i<4;i++){line(c,3,8,3,3);line(c,3,3,8,3);c.rotate(90,12,12);}
                if(kind==FOCUS)circle(c,12,12,4);break;
            case AI:c.drawRoundRect(5,5,19,19,3,3,p);c.drawRoundRect(9,9,15,15,1,1,p);
                for(int i=0;i<4;i++){line(c,9,2,9,5);line(c,15,2,15,5);c.rotate(90,12,12);}break;
            case SETTINGS:for(int i=0;i<3;i++){int y=5+7*i,x=i==1?15:9;line(c,3,y,x-3,y);line(c,x+3,y,21,y);circle(c,x,y,2.4f);}break;
            case PHOTO:q.moveTo(2,8);q.lineTo(7,8);q.lineTo(9,5);q.lineTo(15,5);q.lineTo(17,8);q.lineTo(22,8);q.lineTo(22,20);q.lineTo(2,20);q.close();c.drawPath(q,p);circle(c,12,13,3.8f);break;
            case REC:case STOP:circle(c,12,12,10);p.setStyle(Paint.Style.FILL);if(kind==REC)circle(c,12,12,6);else c.drawRoundRect(7,7,17,17,2,2,p);break;
            case CLOSE:line(c,6,6,18,18);line(c,6,18,18,6);break;
            case BATTERY:c.drawRoundRect(2,6,20,18,3,3,p);line(c,22,10,22,14);line(c,6,10,6,14);break;
            case ZOOM:circle(c,10,10,7);line(c,15,15,21,21);line(c,10,7,10,13);line(c,7,10,13,10);break;
            case WIFI:for(int r=4;r<=16;r+=6)c.drawArc(12-r,20-r,12+r,20+r,230,80,false,p);circle(c,12,20,.6f);break;
        }
        c.restore();
    }
    public int getIntrinsicWidth(){return size;}
    public int getIntrinsicHeight(){return size;}
    public int getOpacity(){return PixelFormat.TRANSLUCENT;}
    public void setAlpha(int a){p.setAlpha(a);}
    public void setColorFilter(ColorFilter f){p.setColorFilter(f);}
}
