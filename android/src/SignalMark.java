// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;
import android.content.Context;
import android.graphics.*;
import android.view.View;

// Static contours keep the idle screen independent of the video surface.
final class SignalMark extends View {
    private final Paint ink=new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Path[] rings=new Path[7];
    private final Glyph wifi=new Glyph(Glyph.WIFI,40,Viewer.ORANGE);
    SignalMark(Context context){
        super(context);
        for(int i=0;i<rings.length;i++){
            Path p=rings[i]=new Path();
            for(int j=0;j<=128;j++){
                double a=Math.PI*j/64;
                double r=31+i*5.6+(1+i*.7)*Math.sin(3*a+.16*i)+1.4*Math.cos(5*a-.2*i);
                float x=(float)(r*Math.cos(a)),y=(float)(r*Math.sin(a));
                if(j==0)p.moveTo(x,y);else p.lineTo(x,y);
            }
            p.close();
        }
        wifi.setBounds(-19,-18,19,20);
    }
    protected void onDraw(Canvas c){
        c.save();c.translate(getWidth()/2f,getHeight()/2f);
        float s=Math.min(getWidth(),getHeight())/150f;c.scale(s,s);
        ink.setColor(0x20ff704e);ink.setStyle(Paint.Style.FILL);c.drawCircle(0,0,26,ink);
        ink.setStyle(Paint.Style.STROKE);ink.setStrokeWidth(1.1f);
        for(int i=0;i<rings.length;i++){ink.setAlpha(126-18*i);c.drawPath(rings[i],ink);}
        wifi.draw(c);c.restore();
    }
}
