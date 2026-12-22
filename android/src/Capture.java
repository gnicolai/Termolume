// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;

import android.content.*;
import android.graphics.*;
import android.media.MediaRecorder;
import android.net.Uri;
import android.os.*;
import android.provider.MediaStore;
import android.view.*;
import java.io.*;

// Source is the LibVLC video surface only. One readback in flight per recording.
final class Capture {
    final Viewer host;
    final ContentResolver resolver;
    final HandlerThread thread=new HandlerThread("Termolume-capture");
    final Handler worker;
    boolean taking;
    Clip current;
    Capture(Viewer v){
        host=v;resolver=v.getContentResolver();thread.start();worker=new Handler(thread.getLooper());
    }
    void report(String text){host.runOnUiThread(()->host.message(text));}
    Uri create(boolean movie)throws IOException{
        ContentValues values=new ContentValues();
        values.put(MediaStore.MediaColumns.DISPLAY_NAME,
                "Termolume_"+System.currentTimeMillis()+(movie?".mp4":".png"));
        values.put(MediaStore.MediaColumns.MIME_TYPE,movie?"video/mp4":"image/png");
        values.put(MediaStore.MediaColumns.RELATIVE_PATH,(movie?"Movies":"Pictures")+"/Termolume");
        values.put(MediaStore.MediaColumns.IS_PENDING,1);
        Uri uri=resolver.insert(movie?MediaStore.Video.Media.EXTERNAL_CONTENT_URI:MediaStore.Images.Media.EXTERNAL_CONTENT_URI,values);
        if(uri==null)throw new IOException();
        return uri;
    }
    void publish(Uri uri)throws IOException{
        ContentValues values=new ContentValues();
        values.put(MediaStore.MediaColumns.IS_PENDING,0);
        if(resolver.update(uri,values,null,null)!=1)throw new IOException();
    }
    void discard(Uri uri){
        if(uri!=null)try{resolver.delete(uri,null,null);}catch(RuntimeException ignored){}
    }
    Surface source(){
        SurfaceView view=host.video.findViewById(org.videolan.R.id.surface_video);
        if(!host.live||view==null||!view.getHolder().getSurface().isValid())return null;
        return view.getHolder().getSurface();
    }
    int[] size(boolean movie){
        SurfaceView view=host.video.findViewById(org.videolan.R.id.surface_video);
        Rect frame=view.getHolder().getSurfaceFrame();
        int w=frame.width(),h=frame.height();
        if(w<=0||h<=0){w=640;h=480;}
        double scale=Math.min(1.0, (movie?960.0:1920.0)/Math.max(w,h));
        int unit=movie?16:1;
        return new int[]{Math.max(unit,(int)Math.round(w*scale/unit)*unit),
                         Math.max(unit,(int)Math.round(h*scale/unit)*unit)};
    }
    void photo(){
        Surface s=source();
        if(s==null){report("Attendi la diretta");return;}
        if(taking)return;
        taking=true;
        int[] dims=size(false);
        Bitmap b=Bitmap.createBitmap(dims[0],dims[1],Bitmap.Config.ARGB_8888);
        try{
            PixelCopy.request(s,b,result->{
                Uri uri=null;
                try{
                    if(result!=PixelCopy.SUCCESS)throw new IOException();
                    uri=create(false);
                    try(OutputStream out=resolver.openOutputStream(uri)){
                        host.vision.stamp(new Canvas(b));
                        if(out==null||!b.compress(Bitmap.CompressFormat.PNG,100,out))throw new IOException();
                    }
                    publish(uri);report("Foto salvata · Pictures/Termolume");
                }catch(Exception e){discard(uri);report("Foto non salvata. Riprova.");}
                finally{b.recycle();host.runOnUiThread(()->taking=false);}
            },worker);
        }catch(RuntimeException e){b.recycle();taking=false;report("Fotogramma non disponibile");}
    }
    void toggle(){
        if(current!=null){stop();return;}
        Surface s=source();
        if(s==null){report("Attendi la diretta");return;}
        current=new Clip(s,size(true));host.recState(true);
        worker.post(current::begin);
    }
    void stop(){
        Clip c=current;
        if(c!=null){c.stopping=true;worker.post(c::finish);}
    }
    void close(){stop();worker.post(thread::quitSafely);}
    final class Clip {
        final Surface input;
        final int w,h;
        volatile boolean stopping;
        boolean done,started;
        int frames,missed;
        Surface encoder;
        Bitmap image;
        Uri uri;
        MediaRecorder recorder;
        ParcelFileDescriptor fd;
        Clip(Surface surface,int[] dims){input=surface;w=dims[0];h=dims[1];}
        void begin(){
            if(stopping){finish();return;}
            try{
                uri=create(true);fd=resolver.openFileDescriptor(uri,"rw");
                image=Bitmap.createBitmap(w,h,Bitmap.Config.ARGB_8888);
                recorder=new MediaRecorder();
                recorder.setVideoSource(MediaRecorder.VideoSource.SURFACE);
                recorder.setOutputFormat(MediaRecorder.OutputFormat.MPEG_4);
                recorder.setVideoEncoder(MediaRecorder.VideoEncoder.H264);
                recorder.setVideoSize(w,h);recorder.setVideoFrameRate(15);
                recorder.setVideoEncodingBitRate(3500000);
                recorder.setOutputFile(fd.getFileDescriptor());
                recorder.setOnErrorListener((r,a,b)->worker.post(this::finish));
                recorder.prepare();encoder=recorder.getSurface();
                recorder.start();started=true;copy();
            }catch(Exception e){finish();}
        }
        void copy(){
            if(done||stopping)return;
            long next=SystemClock.uptimeMillis()+67;
            try{
                PixelCopy.request(input,image,result->{
                    if(done||stopping)return;
                    if(result==PixelCopy.SUCCESS){
                        try{
                            Canvas canvas=encoder.lockHardwareCanvas();
                            try{canvas.drawBitmap(image,null,new Rect(0,0,w,h),null);host.vision.stamp(canvas);}
                            finally{encoder.unlockCanvasAndPost(canvas);}
                            frames++;missed=0;
                        }catch(RuntimeException e){finish();return;}
                    }else if(++missed>=10){finish();return;}
                    worker.postAtTime(this::copy,next);
                },worker);
            }catch(RuntimeException e){finish();}
        }
        void finish(){
            if(done)return;
            done=true;boolean ok=false;
            try{if(started){recorder.stop();ok=frames>0;}}catch(RuntimeException ignored){}
            if(recorder!=null)try{recorder.release();}catch(RuntimeException ignored){}
            if(encoder!=null)encoder.release();
            if(fd!=null)try{fd.close();}catch(IOException ignored){}
            if(ok)try{publish(uri);}catch(Exception e){ok=false;}
            if(!ok)discard(uri);
            final String result=ok?(stopping?"Video salvato · Movies/Termolume":"Video interrotto · clip salvata"):"Video non salvato. Prova una clip più lunga.";
            host.runOnUiThread(()->{
                if(current==this){current=null;host.recState(false);host.message(result);}
            });
        }
    }
}
