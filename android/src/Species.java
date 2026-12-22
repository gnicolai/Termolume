// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;

import android.graphics.*;
import android.net.Uri;
import android.os.SystemClock;
import java.io.*;
import java.net.*;
import java.nio.*;
import java.security.*;
import java.util.*;
import java.util.concurrent.*;
import java.util.concurrent.atomic.*;


final class Species {
    static final long LENGTH=224020918;
    static final String HASH="68bc9b271a54096550d2bbb5397c64a4d659f3db9dd98bbe357c7862780ca698";
    static final String URL_MODEL="https://huggingface.co/mgranberry/speciesnet-v4.0.3a-nhwc-uint8-onnx/resolve/24a80c4bdc4be59631e9ad3a7d9e54bb0627d83a/model.onnx";
    final Viewer host;
    final File model;
    final ExecutorService queue=Executors.newSingleThreadExecutor();
    volatile boolean enabled,europe,loading,closed;
    volatile int progress;
    volatile String info="In attesa di un animale";
    final AtomicBoolean busy=new AtomicBoolean();
    final Map<Integer,Long> sampled=new HashMap<>();
    final Map<Integer,Votes.Suggestion> confirmed=new ConcurrentHashMap<>();
    final Map<String,String> it=new HashMap<>();
    final Set<String> eu=new HashSet<>();
    final List<String> names=new ArrayList<>();
    Votes votes=new Votes();
    volatile int version;
    int previous=-1;
    SpeciesLink link;
    volatile boolean testing;
    volatile String diagnostic="";
    final int[] rgb=new int[480*480];
    final ByteBuffer buffer=ByteBuffer.allocate(480*480*3);
    Species(Viewer v){
        host=v;model=new File(v.getFilesDir(),"species4.onnx");
        enabled=false;diagnostic=v.getPreferences(0).getString("speciesStatus","");
        europe=v.getPreferences(0).getBoolean("europe",true);
    }
    boolean ready(){return model.length()==LENGTH;}
    void download(Uri local){
        if(closed||loading||ready())return;
        if(model.getParentFile().getUsableSpace()<LENGTH+32000000){host.message("Libera almeno 260 MB");return;}
        loading=true;progress=0;
        queue.execute(()->{
            File part=null;
            try{
                part=File.createTempFile("species",".tmp",model.getParentFile());
                MessageDigest digest=MessageDigest.getInstance("SHA-256");
                URLConnection c=local==null?new URL(URL_MODEL).openConnection():null;
                if(c!=null){c.setConnectTimeout(20000);c.setReadTimeout(60000);}
                try(InputStream in=c==null?host.getContentResolver().openInputStream(local):c.getInputStream();
                    FileOutputStream out=new FileOutputStream(part)){
                    byte[] buf=new byte[131072];long count=0;int n;
                    while((n=in.read(buf))!=-1){
                        if((count+=n)>LENGTH||closed)throw new IOException();
                        digest.update(buf,0,n);out.write(buf,0,n);
                        int pct=(int)(count*100/LENGTH);
                        if(pct!=progress){
                            progress=pct;
                            host.runOnUiThread(()->{if(!closed)host.progressSpecies();});
                        }
                    }
                    if(count!=LENGTH)throw new IOException();
                }
                StringBuilder hex=new StringBuilder();
                for(byte b:digest.digest())hex.append(String.format(Locale.ROOT,"%02x",b&255));
                if(!HASH.equals(hex.toString())||!part.renameTo(model))throw new IOException();
            }catch(Exception ignored){}finally{
                if(part!=null)part.delete();
                host.runOnUiThread(()->{
                    loading=false;if(closed)return;
                    enabled=false;
                    host.message(ready()?"SpeciesNet pronto per il test":"Modello non salvato. Riprova o importa il file originale.");
                    host.refreshPanel();
                });
            }
        });
    }
    void reset(boolean release){
        version++;confirmed.clear();info="In attesa di un animale";
        if(release&&!closed)queue.execute(this::unload);
    }
    void unload(){
        if(link!=null)link.close();link=null;
    }
    void close(){closed=true;version++;queue.execute(this::unload);queue.shutdown();}
    void load()throws Exception{
        if(link!=null)return;
        info="Caricamento del modello…";
        names.clear();
        for(String path:new String[]{"labelmap.txt","ranges.tsv","species-it.tsv"}){
            try(BufferedReader br=new BufferedReader(new InputStreamReader(host.getAssets().open(path),"UTF-8"))){
                String line;
                while((line=br.readLine())!=null){
                    String[] a=line.split("\t");
                    if(path.equals("labelmap.txt"))names.add(line);
                    else if(path.equals("ranges.tsv")){if((Integer.parseInt(a[1])&1)!=0)eu.add(a[0]);}
                    else it.put(a[0],a[1]);
                }
            }
        }
        if(names.size()!=2498)throw new IOException();
        link=new SpeciesLink(host);
    }
    void report(String text){
        diagnostic=text;
        host.getPreferences(0).edit().putString("speciesStatus",text).apply();
        host.runOnUiThread(()->{if(!closed)host.refreshPanel();});
    }
    void failed(Throwable error){
        unload();enabled=false;confirmed.clear();info="Specie sospese";
        String detail=error instanceof IOException?error.getMessage():error.getClass().getSimpleName();
        report("Specie sospese · "+detail);
        host.runOnUiThread(()->{if(!closed)host.message("SpeciesNet sospeso. Rilevamento base disponibile.");});
    }
    void test(){
        if(testing||closed||!ready()||enabled)return;
        testing=true;report("Test in corso…");
        queue.execute(()->{
            try{
                load();
                ByteBuffer blank=ByteBuffer.allocate(480*480*3);
                for(int i=0;i<2;i++){blank.rewind();link.run(blank);}
                report("Test OK · 2 analisi completate");
            }catch(Exception|LinkageError|OutOfMemoryError e){failed(e);}
            finally{unload();testing=false;host.runOnUiThread(()->{if(!closed)host.refreshPanel();});}
        });
    }
    // Called from the detector thread. Copy a single animal before PixelCopy recycles the image.
    void offer(Bitmap frame,List<Boxes.Box> boxes,boolean inverse,int generation){
        if(!enabled||testing||closed||busy.get()||generation!=host.vision.generation)return;
        int token=version;
        if(previous!=token){sampled.clear();previous=token;}
        long now=SystemClock.elapsedRealtime();
        sampled.values().removeIf(t->now-t>5000);
        confirmed.values().removeIf(a->now-a.time>3000);
        int w=frame.getWidth(),h=frame.getHeight();
        Boxes.Box best=null;long oldest=now-1100;
        for(Boxes.Box a:boxes){
            long t=sampled.getOrDefault(a.id,0L);
            if(a.kind==0&&(a.r-a.l)*w>=16&&(a.b-a.t)*h>=16&&t<=oldest){oldest=t;best=a;}
        }
        if(best==null||!busy.compareAndSet(false,true))return;
        int id=best.id;
        sampled.put(id,now);
        Bitmap crop=null;
        try{
            int x=(int)(best.l*w),y=(int)(best.t*h);
            crop=Bitmap.createBitmap((int)(best.r*w)-x,(int)(best.b*h)-y,Bitmap.Config.ARGB_8888);
            new Canvas(crop).drawBitmap(frame,-x,-y,null);
            final Bitmap copy=crop;
            queue.execute(()->{
                try{
                    if(token!=version||closed)return;
                    load();
                    if(token!=version||closed)return;
                    Bitmap resized=Bitmap.createScaledBitmap(copy,480,480,true);
                    resized.getPixels(rgb,0,480,0,0,480,480);
                    if(resized!=copy)resized.recycle();
                    ByteBuffer b=buffer;b.clear();
                    for(int pixel:rgb){
                        int val=inverse?~pixel:pixel;
                        b.put((byte)(val>>16)).put((byte)(val>>8)).put((byte)val);
                    }
                    b.flip();
                    float[] z=link.run(b);
                    if(token!=version||closed||SystemClock.elapsedRealtime()-now>5000)return;
                    int k=Votes.top(z);
                    String raw=k<0?"":names.get(k);
                    String label=europe&&!eu.contains(raw)?null:it.get(raw);
                    if(voteVersion!=token){votes=new Votes();voteVersion=token;}
                    Votes.Suggestion a=votes.add(id,label,k<0?0:Votes.confidence(z,k),now);
                    if(a!=null)confirmed.put(id,a);else confirmed.remove(id);
                    info="Traccia #"+id+" · "+(a==null?"specie incerta":a.name+"?");
                    if(token!=version)confirmed.remove(id);
                    host.runOnUiThread(()->{if(!closed){host.vision.invalidate();host.progressSpecies();}});
                }catch(Exception|LinkageError|OutOfMemoryError ex){
                    failed(ex);
                }finally{copy.recycle();busy.set(false);}
            });
        }catch(RuntimeException|OutOfMemoryError ex){if(crop!=null)crop.recycle();busy.set(false);}
    }
    int voteVersion=-1;
    String label(int id){
        Votes.Suggestion a=confirmed.get(id);
        if(!enabled||a==null||SystemClock.elapsedRealtime()-a.time>3000)return null;
        return a.name+"? "+Math.round(a.score*100)+"%";
    }
}
