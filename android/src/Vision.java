// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;

import android.graphics.*;
import android.view.*;
import android.os.*;
import java.util.*;
import java.io.*;
import java.net.*;
import java.nio.*;
import java.security.*;
import org.tensorflow.lite.Interpreter;

final class Vision extends View {
    final Viewer host;
    final Species species;
    final File model;
    final HandlerThread thread=new HandlerThread("Detection",android.os.Process.THREAD_PRIORITY_BACKGROUND);
    final Handler work;
    Interpreter net;
    boolean enabled,loading;
    volatile int generation;
    int mask=7,threshold=35;
    boolean home;
    SpeciesLink local;
    final String[] domestic={"Cane","Persona","Gatto"};
    String[] labels(){return home?domestic:names;}
    void profile(boolean h){
        if(h==home)return;
        home=h;mask=7;threshold=h?35:45;
        host.getPreferences(0).edit().putBoolean("homeProfile",home).apply();
        if(!h&&!ready())enabled=false;
        restart();host.refreshPanel();
    }
    boolean invert;
    int mode;
    boolean cautious;
    volatile boolean ironActive;
    Guard guard=new Guard();
    volatile boolean burn=true;
    final Boxes decoder=new Boxes();
    final String[] names={"Animale","Persona","Veicolo"};
    final int[] colors={0xff5fe6ff,0xffffae69,0xffa4ef93};
    static final String HASH="330c828a19b6521b15cb162248a3fff172a3f4b47d3e8fd54fe8a758f8314751";
    static final String SOURCE="https://huggingface.co/Valen-Peregrine/mdv6-tflite/resolve/b3f30dd3b6953216f7cc311d5aea11a5400eacde/mdv6-yolov10c_640_fp16.tflite";
    static final class Frame {
        final List<Boxes.Box> list;final long time=SystemClock.elapsedRealtime();
        Frame(List<Boxes.Box> v){list=v;}
    }
    volatile Frame last;
    Vision(Viewer v){
        super(v);host=v;species=new Species(v);
        home=v.getPreferences(0).getBoolean("homeProfile",true);threshold=home?35:45;
        mode=v.getPreferences(0).getInt("thermalMode",0);
        cautious=v.getPreferences(0).getBoolean("cautious",true);
        model=new File(v.getFilesDir(),"md640.tflite");thread.start();work=new Handler(thread.getLooper());
    }
    boolean ready(){return model.length()==4899960;}
    void download(android.net.Uri local){
        if(loading)return;
        loading=true;host.aiStatus("Download…");
        work.post(()->{
            File part=new File(model+".part");
            boolean ok=false;
            try{
                URLConnection conn=local==null?new URL(SOURCE).openConnection():null;
                if(conn!=null){conn.setConnectTimeout(12000);conn.setReadTimeout(20000);}
                MessageDigest digest=MessageDigest.getInstance("SHA-256");
                try(InputStream in=local==null?conn.getInputStream():host.getContentResolver().openInputStream(local);FileOutputStream out=new FileOutputStream(part)){
                    byte[] bytes=new byte[32768];int n,total=0;
                    while((n=in.read(bytes))!=-1){
                        if((total+=n)>4899960)throw new IOException();
                        digest.update(bytes,0,n);out.write(bytes,0,n);
                    }
                }
                StringBuilder hex=new StringBuilder();
                for(byte b:digest.digest())hex.append(String.format(Locale.ROOT,"%02x",b&255));
                ok=HASH.equals(hex.toString())&&part.renameTo(model);
            }catch(Exception ignored){}finally{part.delete();}
            final boolean saved=ok;
            host.runOnUiThread(()->{
                loading=false;if(host.isDestroyed())return;
                enabled=saved;restart();
                host.message(saved?"AI pronta · collega il visore":local!=null?"File non valido per MDV6 640":"Download fallito. Riprova con Internet.");
                host.refreshPanel();
            });
        });
    }
    void restart(){
        int g=++generation;species.reset(home||!enabled||!host.live);last=null;ironActive=false;
        boolean release=!home||!enabled||!host.live;
        boolean releaseBase=home||!enabled||!host.live;
        work.post(()->{
            if(release&&local!=null){local.close();local=null;}
            if(releaseBase&&net!=null){net.close();net=null;pixels=null;input=null;out=null;}
            guard=new Guard();decoder.previous=Collections.emptyList();});invalidate();
        host.aiStatus(loading?"Download…":enabled?"AI attiva":"AI");
        if(enabled&&host.live)next(g);
        else work.post(()->{if(g==generation&&net!=null){net.close();net=null;pixels=null;input=null;out=null;decoder.previous=Collections.emptyList();}});
    }
    void next(int g){
        if(g!=generation||!host.live)return;
        Surface source=host.capture.source();
        if(source==null){postDelayed(()->next(g),350);return;}
        int[] size=host.capture.size(false);
        boolean pets=home; float side=pets?384f:640f;
        int w=Math.max(1,Math.round(side*size[0]/Math.max(size[0],size[1])));
        int h=Math.max(1,Math.round(side*size[1]/Math.max(size[0],size[1])));
        boolean inverse=invert,protect=cautious;int profile=mode;int classes=mask,cut=threshold;
        work.post(()->{
            if(g!=generation)return;
            try{
                if(pets){if(local==null)local=new SpeciesLink(host,true);if(pixels==null)pixels=new int[640*640];}else if(net==null){
                    net=new Interpreter(model,new Interpreter.Options().setNumThreads(3));
                    if(!Arrays.equals(net.getInputTensor(0).shape(),new int[]{1,3,640,640})||
                       !Arrays.equals(net.getOutputTensor(0).shape(),new int[]{1,7,8400}))throw new IOException();
                    pixels=new int[640*640];input=ByteBuffer.allocateDirect(640*640*12).order(ByteOrder.nativeOrder());
                    out=new float[1][7][8400];
                }
                Bitmap image=Bitmap.createBitmap(w,h,Bitmap.Config.ARGB_8888);
                PixelCopy.request(source,image,code->{
                    try{
                        if(g!=generation)return;
                        if(code==PixelCopy.SUCCESS){
                            long start=SystemClock.elapsedRealtime();
                            image.getPixels(pixels,0,w,0,0,w,h);
                            boolean iron=profile==1||(profile==0&&!inverse&&Thermal.iron(pixels,w*h));
                            Frame result;
                            if(pets){
                                float[] raw=local.run(Home.prepare(pixels,w,h,iron,inverse));
                                List<Boxes.Box> prior=decoder.previous;
                                List<Boxes.Box> det=Home.decode(decoder,raw,w,h,cut/100f,classes,protect);
                                if(iron&&protect&&Home.retry(det)){
                                    int[] alt=new int[w*h];
                                    for(int j=0;j<alt.length;j++)alt[j]=(pixels[j]&0xff00)<<8;
                                    float[] second=local.run(Home.prepare(alt,w,h,true,false));
                                    decoder.previous=prior;
                                    det=Home.resolve(decoder,det,second,w,h,cut/100f,classes);
                                }
                                result=new Frame(det);
                            }else{
                            input.clear();
                            int left=(640-w)/2,top=(640-h)/2;
                            for(int shift=16;shift>=0;shift-=8)
                                for(int y=-top;y<640-top;y++)for(int x=-left;x<640-left;x++){
                                    int val=114;
                                    if(y>=0&&y<h&&x>=0&&x<w){
                                        val=iron?Thermal.intensity(pixels[y*w+x]):(pixels[y*w+x]>>shift)&255;
                                        if(inverse&&!iron)val=255-val;
                                    }
                                    input.putFloat(val/255f);
                                }
                            input.rewind();net.run(input,out);
                            List<Boxes.Box> seen=decoder.decode(out[0],w,h,cut/100f,classes);
                            result=new Frame(protect?guard.filter(seen):seen);
                            species.offer(image,result.list,inverse&&!iron,g);
                            }
                            host.runOnUiThread(()->{
                                if(g!=generation)return;
                                ironActive=iron;last=result;invalidate();host.aiStatus(pets?"Casa · "+result.list.size():(iron?"Ferro · ":"AI · ")+result.list.size());
                                host.aiTime=result.time-start;
                                if(!result.list.isEmpty())postDelayed(()->{if(last==result)invalidate();},1250);
                            });
                        }
                        host.runOnUiThread(()->postDelayed(()->next(g),code==PixelCopy.SUCCESS?110:500));
                    }catch(Exception|LinkageError e){fail(g);}
                    finally{image.recycle();}
                },work);
            }catch(Exception|LinkageError e){fail(g);}
        });
    }
    int[] pixels;
    ByteBuffer input;
    float[][][] out;
    void fail(int g){
        host.runOnUiThread(()->{if(g==generation){enabled=false;restart();host.message("AI non disponibile sul dispositivo");host.refreshPanel();}});
    }
    void close(){enabled=false;restart();species.close();work.post(thread::quitSafely);}
    @Override protected void onDraw(Canvas c){
        SurfaceView v=host.video.findViewById(org.videolan.R.id.surface_video);
        if(v==null||last==null)return;
        int[] a=new int[2],b=new int[2];v.getLocationInWindow(a);getLocationInWindow(b);
        c.save();c.translate(a[0]-b[0],a[1]-b[1]);drawBoxes(c,v.getWidth(),v.getHeight());c.restore();
    }
    void stamp(Canvas c){if(burn)drawBoxes(c,c.getWidth(),c.getHeight());}
    void drawBoxes(Canvas c,int w,int h){
        Frame frame=last;
        if(frame==null||frame.list.isEmpty()||SystemClock.elapsedRealtime()-frame.time>1200)return;
        Paint p=new Paint(Paint.ANTI_ALIAS_FLAG);
        float s=Math.max(12f,Math.min(w,h)*.039f);p.setTextSize(s);p.setTypeface(Typeface.DEFAULT_BOLD);
        for(Boxes.Box a:frame.list){
            p.setStyle(Paint.Style.STROKE);p.setStrokeWidth(Math.max(2,s*.085f));p.setColor(colors[a.kind]);
            c.drawRect(w*a.l,h*a.t,w*a.r,h*a.b,p);
            String guess=!home&&a.kind==0?species.label(a.id):null;
            String label=labels()[a.kind]+" #"+a.id+"  "+Math.round(a.score*100)+"%";
            float len=Math.max(p.measureText(label),guess==null?0:p.measureText(guess))+.65f*s;
            float x=Math.max(0,Math.min(w-len,w*a.l)),dy=guess==null?s*1.45f:s*2.85f,y=Math.max(dy,h*a.t);
            p.setStyle(Paint.Style.FILL);p.setColor(0xe6090d15);c.drawRect(x,y-dy,x+len,y,p);
            p.setColor(colors[a.kind]);c.drawText(label,x+s*.3f,y-s*.34f,p);
            if(guess!=null){p.setColor(0xffffd383);c.drawText(guess,x+s*.3f,y-s*1.73f,p);}
        }
    }
}
