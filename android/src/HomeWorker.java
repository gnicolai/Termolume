// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;
import android.app.Service;
import android.content.Intent;
import android.os.*;
import java.util.concurrent.*;
import java.nio.*;
import java.io.File;

// Private bound service. No VLC or LiteRT in this process.
public final class HomeWorker extends Service {
    private final ExecutorService cpu=Executors.newSingleThreadExecutor(
        r->new Thread(null,r,"HomeCPU",8388608L));
    private HomeNet net;
    private static void reply(Messenger client,int tag,String stage,float[] result){
        Message m=Message.obtain(null,tag);
        m.getData().putString("stage",stage);
        if(result!=null)m.getData().putFloatArray("scores",result);
        try{client.send(m);}catch(RemoteException ignored){}
    }
    private void runFrame(Messenger client,SharedMemory mem){
        ByteBuffer data=null;
        String stage="avvio";
        try{
            reply(client,1,stage,null);
            android.os.Process.setThreadPriority(android.os.Process.THREAD_PRIORITY_BACKGROUND);
            stage="caricamento";
            reply(client,1,stage,null);
            if(net==null)try(java.io.InputStream in=getAssets().open("home.onnx"); java.io.ByteArrayOutputStream buf=new java.io.ByteArrayOutputStream()){byte[] block=new byte[65536];int n;while((n=in.read(block))!=-1)buf.write(block,0,n);net=new HomeNet(buf.toByteArray());}
            stage="analisi";
            reply(client,1,stage,null);
            data=mem.mapReadOnly();
            float[] z=net.run(data);
            reply(client,2,"OK",z);
        }catch(Exception|LinkageError|OutOfMemoryError e){
            reply(client,3,stage+" / "+e.getClass().getSimpleName(),null);
        }finally{
            if(data!=null)SharedMemory.unmap(data);
            mem.close();
        }
    }
    @Override public IBinder onBind(Intent intent){
        return new Messenger(new Handler(getMainLooper(),m->{
            if(m.replyTo==null)return true;
            final Messenger client=m.replyTo;
            final SharedMemory mem=m.getData().getParcelable("rgb");
            if(mem==null){reply(client,3,"buffer",null);return true;}
            cpu.execute(()->runFrame(client,mem));return true;
        })).getBinder();
    }
    @Override public void onDestroy(){
        cpu.execute(()->{if(net!=null)net.close();net=null;});cpu.shutdown();
        super.onDestroy();
    }
}
