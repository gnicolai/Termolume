// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;
import android.content.*;
import android.os.*;
import java.util.concurrent.*;
import java.nio.*;
import java.io.IOException;

final class SpeciesLink implements ServiceConnection {
    private final Context app; private final boolean home;
    private final CountDownLatch connected=new CountDownLatch(1);
    private volatile Messenger remote;
    private volatile boolean bound;
    private volatile Call pending;
    private static class Call {
        final CountDownLatch ready=new CountDownLatch(1);
        volatile String stage="invio";
        volatile float[] scores;
        final Messenger answer=new Messenger(new Handler(Looper.getMainLooper(),m->{
            stage=m.getData().getString("stage","errore");
            if(m.what==2)scores=m.getData().getFloatArray("scores");
            if(m.what!=1)ready.countDown();
            return true;
        }));
    }
    SpeciesLink(Context c){this(c,false);}
    SpeciesLink(Context c,boolean h){app=c.getApplicationContext();home=h;}
    @Override public void onServiceConnected(ComponentName name,IBinder binder){
        remote=new Messenger(binder);connected.countDown();
    }
    @Override public void onServiceDisconnected(ComponentName name){
        remote=null;connected.countDown();Call call=pending;
        if(call!=null){call.stage+=" / processo terminato";call.ready.countDown();}
    }
    @Override public void onBindingDied(ComponentName n){onServiceDisconnected(n);}
    @Override public void onNullBinding(ComponentName n){onServiceDisconnected(n);}
    void close(){
        if(bound){bound=false;try{app.unbindService(this);}catch(IllegalArgumentException ignored){}}
        remote=null;
    }
    // Called only on the controller executor. A crop never enters a file or a large Binder message.
    float[] run(ByteBuffer src)throws Exception{
        if(!bound){
            bound=app.bindService(new Intent(app,home?HomeWorker.class:SpeciesWorker.class),this,Context.BIND_AUTO_CREATE);
            if(!bound||!connected.await(10,TimeUnit.SECONDS))throw new IOException("avvio servizio");
        }
        Call call=new Call();pending=call;
        try(SharedMemory mem=SharedMemory.create("TermolumeRGB",src.remaining())){
            ByteBuffer dst=mem.mapReadWrite();
            try{dst.put(src);}finally{SharedMemory.unmap(dst);}
            mem.setProtect(android.system.OsConstants.PROT_READ);
            Message request=Message.obtain(null,1);
            request.getData().putParcelable("rgb",mem);request.replyTo=call.answer;
            Messenger m=remote;
            if(m==null)throw new IOException("servizio scollegato");
            m.send(request);
            if(!call.ready.await(35,TimeUnit.SECONDS))throw new IOException(call.stage+" / timeout");
            if(call.scores==null||call.scores.length!=(home?1800:2498))throw new IOException(call.stage);
            return call.scores;
        }finally{pending=null;}
    }
}
