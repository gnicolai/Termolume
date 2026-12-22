// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;

import android.app.Activity;
import android.content.Intent;
import android.graphics.*;
import android.graphics.drawable.GradientDrawable;
import android.net.*;
import android.os.*;
import android.provider.Settings;
import android.view.*;
import android.widget.*;
import java.util.ArrayList;
import java.util.concurrent.*;
import org.videolan.libvlc.LibVLC;
import org.videolan.libvlc.Media;
import org.videolan.libvlc.MediaPlayer;
import org.videolan.libvlc.interfaces.IMedia;
import org.videolan.libvlc.util.VLCVideoLayout;

public final class Viewer extends Activity {
    static final String URL="rtsp://192.168.42.1:8554/video";
    static final int ORANGE=0xffff704e, LIGHT=0xffeef3fc, MUTED=0xffaeb9ca;
    final Handler ui=new Handler(Looper.getMainLooper());
    final ExecutorService cleanup=Executors.newSingleThreadExecutor();
    ConnectivityManager cm;
    VLCVideoLayout video;
    LinearLayout bars,top,bottom;
    TextView state,hint,connect,cache,full,notice;
    LibVLC engine;
    MediaPlayer player;
    Media stream;
    boolean active,wanted,immersive,live;
    int attempts,lastFrames,stale; long sampleAt;
    final int[] buffers={50,25,80,150,300};
    int index;
    int dp(int n){return Math.round(n*getResources().getDisplayMetrics().density);}
    TextView text(String label,int size,int color){
        TextView v=new TextView(this);v.setText(label);v.setTextColor(color);v.setTextSize(size);
        v.setGravity(Gravity.CENTER_VERTICAL);return v;
    }
    LinearLayout row(){
        LinearLayout l=new LinearLayout(this);l.setGravity(Gravity.CENTER_VERTICAL);return l;
    }
    TextView button(String title,boolean accent,View.OnClickListener action){
        TextView v=text(title,14,accent?0xff11151b:LIGHT);
        v.setTypeface(Typeface.DEFAULT_BOLD);v.setGravity(Gravity.CENTER);
        GradientDrawable bg=new GradientDrawable();bg.setColor(accent?ORANGE:0xff202834);
        bg.setCornerRadius(dp(14));if(!accent)bg.setStroke(dp(1),0xff303a47);
        v.setBackground(new android.graphics.drawable.RippleDrawable(android.content.res.ColorStateList.valueOf(0x33ffffff),bg,null));v.setOnClickListener(action);
        v.setFocusable(true);v.setPadding(dp(8),0,dp(8),0);return v;
    }
    void add(LinearLayout line,View view,float weight){
        LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(0,dp(48),weight);
        if(line.getChildCount()>0)lp.leftMargin=dp(8);
        line.addView(view,lp);
    }
    @Override public void onCreate(Bundle b){
        super.onCreate(b);
        cm=getSystemService(ConnectivityManager.class);
        index=getPreferences(0).getInt("buffer",1);
        capture=new Capture(this);FrameLayout root=new FrameLayout(this);root.setBackgroundColor(BASE);
        bars=new LinearLayout(this);bars.setOrientation(LinearLayout.VERTICAL);
        root.addView(bars,new FrameLayout.LayoutParams(-1,-1));
        top=row();top.setPadding(dp(15),0,dp(9),0);top.setBackgroundColor(BASE);
        ImageView logo=new ImageView(this);logo.setImageResource(R.drawable.logo);top.addView(logo,dp(30),dp(30));
        title=text("  Termolume",20,LIGHT);title.setTypeface(Typeface.DEFAULT_BOLD);fit(title,20);
        top.addView(title,new LinearLayout.LayoutParams(0,-2,1));
        battery=control("–",Glyph.BATTERY,"Leggi batteria",v->action(-1,0));top.addView(battery,dp(78),dp(48));
        moon=control("",Glyph.MOON,"Modalità notturna",v->night(!red));top.addView(moon,dp(48),dp(48));
        bars.addView(top,-1,dp(60));
        stage=new FrameLayout(this);stage.setBackgroundColor(Color.BLACK);
        bars.addView(stage,new LinearLayout.LayoutParams(-1,0,1));
        video=new VLCVideoLayout(this);stage.addView(video,-1,-1);
        vision=new Vision(this);stage.addView(vision,-1,-1);
        View touch=new View(this);touch.setOnClickListener(v->toggle());touch.setContentDescription("Attiva o chiudi schermo intero");stage.addView(touch,-1,-1);
        idle=new LinearLayout(this);idle.setGravity(Gravity.CENTER);idle.setOrientation(LinearLayout.VERTICAL);
        idle.setBackground(new GradientDrawable(GradientDrawable.Orientation.TL_BR,new int[]{0xff161d26,0xff0a0e14,0xff131820}));
        mark=new SignalMark(this);
        idle.addView(mark,dp(156),dp(156));
        TextView device=text("TE425S APEX",22,LIGHT);device.setLetterSpacing(.055f);device.setTypeface(Typeface.DEFAULT_BOLD);
        device.setGravity(Gravity.CENTER);fit(device,22);idle.addView(device,dp(220),dp(40));
        instructions=text("Attiva il Wi-Fi del visore e seleziona\nla sua rete sul telefono.",14,MUTED);
        instructions.setGravity(Gravity.CENTER);instructions.setPadding(dp(8),0,dp(8),dp(14));
        idle.addView(instructions,-1,-2);
        TextView wifiButton=button("Apri impostazioni Wi-Fi",false,v->startActivity(new Intent(Settings.ACTION_WIFI_SETTINGS)));
        fit(wifiButton,14);idle.addView(wifiButton,dp(216),dp(48));stage.addView(idle,-1,-1);
        idle.setOnClickListener(v->{if(immersive)toggle();});
        notice=text("",15,LIGHT);notice.setGravity(Gravity.CENTER);notice.setBackgroundColor(0xe611151e);
        notice.setPadding(dp(16),dp(10),dp(16),dp(10));
        stage.addView(notice,new FrameLayout.LayoutParams(-2,-2,Gravity.CENTER));
        dock=new ScrollView(this);dock.setFillViewport(true);dock.setVerticalScrollBarEnabled(false);
        bottom=new LinearLayout(this);bottom.setOrientation(LinearLayout.VERTICAL);bottom.setGravity(Gravity.CENTER_VERTICAL);
        bottom.setPadding(dp(14),0,dp(14),dp(8));dock.addView(bottom);bars.addView(dock);
        telemetry=row();state=text("Visore offline",15,LIGHT);state.setTypeface(Typeface.DEFAULT_BOLD);fit(state,15);
        telemetry.addView(state,new LinearLayout.LayoutParams(0,-1,1));
        latency=text("",12,MUTED);latency.setTypeface(Typeface.MONOSPACE);latency.setOnClickListener(v->openPanel(2));telemetry.addView(latency);
        bottom.addView(telemetry,-1,dp(32));
        hint=text("Tocca Connetti quando il Wi-Fi è pronto.",12,MUTED);fit(hint,12);bottom.addView(hint,-1,dp(20));
        quick=row();bottom.addView(quick,-1,dp(54));quickCommands();
        shutter=row();bottom.addView(shutter,-1,dp(78));addCaptureButtons();
        nav=row();bottom.addView(nav,-1,dp(64));
        menu=navItem("Visore",Glyph.FOCUS,0);ai=navItem("AI",Glyph.AI,1);cache=navItem("App",Glyph.SETTINGS,2);
        add(nav,menu,1);add(nav,ai,1.15f);add(nav,cache,1);
        connect=button("Connetti",true,v->{if(wanted)cancel();else{wanted=true;attempts=0;start();}});
        connect.setTextSize(16);bottom.addView(connect,-1,dp(48));
        updateLatency();
        showTools();
        root.setOnApplyWindowInsetsListener((v,i)->{
            insetL=i.getSystemWindowInsetLeft();insetR=i.getSystemWindowInsetRight();
            insetT=i.getSystemWindowInsetTop();insetB=i.getSystemWindowInsetBottom();
            arrange(root.getWidth(),root.getHeight());return i;});
        root.addOnLayoutChangeListener((v,l,t,r,bt,ol,ot,orr,ob)->arrange(r-l,bt-t));
        badge=button("● REC",true,v->capture.stop());
        FrameLayout.LayoutParams badgeLP=new FrameLayout.LayoutParams(-2,dp(44),Gravity.CENTER_HORIZONTAL|Gravity.TOP);
        badgeLP.topMargin=dp(38);root.addView(badge,badgeLP);badge.setVisibility(View.GONE);
        panelSetup(root);setContentView(root);notice.setVisibility(View.GONE);
        fill=getPreferences(0).getBoolean("fill",false);night(getPreferences(0).getBoolean("red",false));
        try{engine=new LibVLC(this,new ArrayList<>());wanted=getPreferences(0).getBoolean("auto",false);}
        catch(RuntimeException|LinkageError err){state.setText("LibVLC non disponibile");connect.setEnabled(false);}
    }
    Capture capture;
    TextView rec,badge;
    long recStart;
    final Runnable timer=new Runnable(){
        public void run(){
            long elapsed=(SystemClock.elapsedRealtime()-recStart)/1000;
            String value=String.format(java.util.Locale.ROOT,"%02d:%02d",elapsed/60,elapsed%60);
            rec.setText(value);badge.setText("■ REC  "+value);
            rec.postDelayed(this,500);
        }
    };
    static final int BASE=0xff0c1016, PANEL=0xff171e28, TEAL=0xff65e3ce;
    static final int[][] PALETTES={{0xff101621,0xfffcfcfe},{0xfffefefe,0xff11151b},{0xff182031,0xffcccccc,0xffff4330},{0xff34116e,0xffbc1988,0xffff8035,0xffffed7b},{0xff09134e,0xff1aaeff,0xfff4ef99},{0xff061b19,0xff33d06c,0xffdaffaf}};
    FrameLayout stage;
    LinearLayout idle,quick,shutter,nav,telemetry;
    ScrollView dock;
    TextView title,moon,latency,instructions;
    SignalMark mark;
    View shade;
    int insetL,insetR,insetT,insetB;
    boolean wide,compact,fill,advanced;
    void fit(TextView v,int max){
        v.setMaxLines(1);v.setHorizontallyScrolling(false);v.setIncludeFontPadding(false);v.setEllipsize(android.text.TextUtils.TruncateAt.END);
        v.setAutoSizeTextTypeUniformWithConfiguration(10,max,1,android.util.TypedValue.COMPLEX_UNIT_SP);
    }
    void icon(TextView v,int id,int size,int tint,boolean above){
        Glyph d=new Glyph(id,dp(size),tint);
        v.setCompoundDrawablesWithIntrinsicBounds(above?null:d,above?d:null,null,null);
        v.setCompoundDrawablePadding(dp(above?3:6));
    }
    GradientDrawable capsule(int color,int radius){
        GradientDrawable bg=new GradientDrawable();bg.setCornerRadius(dp(radius));bg.setColor(color);return bg;
    }
    TextView control(String name,int id,String desc,View.OnClickListener tap){
        TextView v=button(name,false,tap);v.setContentDescription(desc);fit(v,13);
        v.setBackground(new android.graphics.drawable.RippleDrawable(android.content.res.ColorStateList.valueOf(0x33ffffff),capsule(BASE,16),null));
        icon(v,id,20,LIGHT,false);if(name.isEmpty())v.setPadding(dp(14),0,dp(14),0);
        return v;
    }
    TextView navItem(String name,int id,int page){
        TextView v=button(name,false,x->openPanel(page));fit(v,12);
        v.setPadding(dp(4),dp(7),dp(4),dp(6));icon(v,id,18,LIGHT,true);return v;
    }
    void updateLatency(){latency.setText(buffers[index]+" ms");}
    void showTools(){
        int visibility=live?View.VISIBLE:View.GONE;
        quick.setVisibility(visibility);shutter.setVisibility(visibility);battery.setVisibility(visibility);
        idle.setVisibility(live||immersive?View.GONE:View.VISIBLE);
        if(bars.getWidth()>0)arrange(bars.getWidth(),bars.getHeight());
    }
    void quickCommands(){
        quick.removeAllViews();
        for(int i=0;i<6;i++){
            int n=i;ImageView sw=new ImageView(this);
            GradientDrawable tile=new GradientDrawable(GradientDrawable.Orientation.BL_TR,PALETTES[i]);
            tile.setCornerRadius(dp(10));tile.setStroke(dp(selected[0]==i?3:1),selected[0]==i?ORANGE:0xff414853);
            sw.setScaleType(ImageView.ScaleType.FIT_XY);sw.setImageDrawable(tile);
            sw.setPadding(dp(3),dp(7),dp(3),dp(7));sw.setSelected(selected[0]==i);
            sw.setContentDescription(Guide.choices[0][i]);sw.setTooltipText(Guide.choices[0][i]);sw.setFocusable(true);
            sw.setOnClickListener(v->action(0,n));sw.setAlpha(live?1f:.38f);
            quick.addView(sw,new LinearLayout.LayoutParams(0,dp(48),1));
        }
        TextView zoom=button(selected[3]<0?"Zoom":Guide.choices[3][selected[3]],false,v->action(3,selected[3]==1?0:1));
        fit(zoom,13);zoom.setContentDescription("Cambia zoom del visore");quick.addView(zoom,dp(58),dp(46));
    }
    void arrange(int w,int h){
        if(w<=0||h<=0)return;
        int l=immersive?0:insetL,r=immersive?0:insetR,t=immersive?0:insetT,b=immersive?0:insetB;
        bars.setPadding(l,t,r,b);
        boolean horizontal=w>h;
        if(wide!=horizontal){
            wide=horizontal;
            ((ViewGroup)top.getParent()).removeView(top);
            if(wide)bottom.addView(top,0,new LinearLayout.LayoutParams(-1,dp(48)));
            else bars.addView(top,0,new LinearLayout.LayoutParams(-1,dp(60)));
            top.setPadding(dp(wide?0:15),0,dp(wide?0:9),0);
            bars.setOrientation(wide?LinearLayout.HORIZONTAL:LinearLayout.VERTICAL);
        }
        compact=wide||h-t-b<dp(635);
        top.setVisibility(immersive?View.GONE:View.VISIBLE);
        dock.setVisibility(immersive?View.GONE:View.VISIBLE);
        int rail=Math.min(dp(280),Math.max(dp(212),(w-l-r)/3));
        int height=Math.max(dp(100),Math.min(dp(live?320:184),h-t-b-dp(210)));
        int available=wide?h-t-b:h-t-b-height-dp(60);
        instructions.setVisibility(available<dp(272)?View.GONE:View.VISIBLE);
        resize(mark,available>=dp(336)?156:available>=dp(272)?112:Math.max(0,Math.min(86,Math.round(available/getResources().getDisplayMetrics().density)-96)));
        LinearLayout.LayoutParams vp=(LinearLayout.LayoutParams)stage.getLayoutParams();
        if(vp.width!=(wide?0:-1)||vp.height!=(wide?-1:0))stage.setLayoutParams(new LinearLayout.LayoutParams(wide?0:-1,wide?-1:0,1));
        ViewGroup.LayoutParams lp=dock.getLayoutParams();
        int dw=wide?rail:-1,dh=wide?-1:height;
        if(lp.width!=dw||lp.height!=dh)dock.setLayoutParams(new LinearLayout.LayoutParams(dw,dh));
        bottom.setPadding(dp(wide?9:14),0,dp(wide?9:14),dp(wide?4:8));
        if(wide){
            move(connect,1);move(shutter,2);move(nav,3);move(quick,4);
        }else{
            move(telemetry,0);move(hint,1);move(quick,2);move(shutter,3);move(nav,4);move(connect,5);
        }
        if(wide&&h-t-b<dp(350)){
            resize(shutter,64);resize(nav,50);resize(quick,48);resize(top,46);
        }else{resize(shutter,78);resize(nav,64);resize(quick,54);resize(top,wide?48:60);}
        if(sheet!=null){
            FrameLayout.LayoutParams p=(FrameLayout.LayoutParams)sheet.getLayoutParams();
            int sw=wide?Math.min(dp(440),Math.max(dp(300),w*3/5)):Math.min(w,dp(540));
            int sh=wide?Math.max(dp(160),h-insetT):Math.max(dp(180),Math.min(dp(662)+insetB,insetB+(int)((h-insetT-insetB)*.88f)));
            int gravity=Gravity.BOTTOM|(wide?Gravity.RIGHT:Gravity.CENTER_HORIZONTAL);
            if(p.width!=sw||p.height!=sh||p.gravity!=gravity){p.width=sw;p.height=sh;p.gravity=gravity;sheet.setLayoutParams(p);}
            sheet.setPadding(dp(14)+(!wide?insetL:0),dp(6),dp(14)+insetR,dp(8)+insetB);
        }
    }
    void resize(View v,int size){
        ViewGroup.LayoutParams lp=v.getLayoutParams();if(lp.height!=dp(size)){lp.height=dp(size);v.setLayoutParams(lp);}
    }
    void move(View v,int pos){
        if(bottom.indexOfChild(v)==pos)return;
        ViewGroup.LayoutParams lp=v.getLayoutParams();bottom.removeView(v);bottom.addView(v,pos,lp);
    }
    void addCaptureButtons(){
        full=control("Espandi",Glyph.FULL,"Schermo intero",v->toggle());icon(full,Glyph.FULL,22,LIGHT,true);
        rec=control("Video",Glyph.REC,"Avvia o ferma il video",v->capture.toggle());icon(rec,Glyph.REC,26,ORANGE,true);
        TextView photo=button("",false,v->capture.photo());
        photo.setContentDescription("Scatta foto");photo.setPadding(dp(18),0,dp(18),0);
        photo.setBackground(new android.graphics.drawable.RippleDrawable(android.content.res.ColorStateList.valueOf(0x66ff704e),capsule(LIGHT,34),null));
        icon(photo,Glyph.PHOTO,28,BASE,false);
        full.setPadding(dp(4),dp(8),dp(4),dp(7));rec.setPadding(dp(4),dp(6),dp(4),dp(6));
        shutter.addView(full,new LinearLayout.LayoutParams(0,dp(62),1));
        shutter.addView(photo,dp(64),dp(64));
        shutter.addView(rec,new LinearLayout.LayoutParams(0,dp(62),1));
    }
    void scaleStream(){
        if(player!=null)player.setVideoScale(fill?MediaPlayer.ScaleType.SURFACE_FIT_SCREEN:MediaPlayer.ScaleType.SURFACE_BEST_FIT);
    }
    void recState(boolean on){
        rec.removeCallbacks(timer);
        if(on){recStart=SystemClock.elapsedRealtime();timer.run();}
        else rec.setText("Video");
        icon(rec,on?Glyph.STOP:Glyph.REC,26,ORANGE,true);
        badge.setVisibility(immersive && on?View.VISIBLE:View.GONE);
    }
    Network wifi;
    final ExecutorService commands=Executors.newSingleThreadExecutor();
    TextView battery,menu;
    boolean busy,red;
    void message(String s){Toast.makeText(this,s,Toast.LENGTH_SHORT).show();}
    void action(int row,int pos){
        if(!live||wifi==null){message("Serve la diretta attiva");return;}
        if(busy){message("Attendi la risposta");return;}
        busy=true;
        Network current=wifi;
        MediaPlayer owner=player;
        commands.execute(()->{
            String result;
            try{result=row<0?Guide.battery(current):Guide.send(current,row,pos);}
            catch(Exception e){result="Nessuna risposta dal visore";}
            final String feedback=result;
            runOnUiThread(()->{
                busy=false;if(player!=owner||!live)return;
                if(row<0)battery.setText(feedback);
                else if(feedback.startsWith("Inviato")){selected[row]=pos;quickCommands();refreshPanel();}
                else message(feedback);
            });
        });
    }
    Vision vision;
    TextView ai;
    long aiTime;
    LinearLayout sheet,body,tabs;
    ScrollView scroll;
    int tab;
    final int[] selected={-1,-1,-1,-1};
    void aiStatus(String s){
        ai.setText(s);icon(ai,Glyph.AI,18,vision.enabled?TEAL:LIGHT,true);ai.setTextColor(vision.enabled?0xff67e8df:LIGHT);
        if(!vision.enabled)aiTime=0;
    }
    void panelSetup(FrameLayout root){
        shade=new View(this);shade.setBackgroundColor(0x71000000);shade.setOnClickListener(v->closePanel());
        shade.setVisibility(View.GONE);root.addView(shade,-1,-1);
        sheet=new LinearLayout(this);sheet.setOrientation(LinearLayout.VERTICAL);
        GradientDrawable bg=capsule(0xff141922,0);
        float r=dp(26);bg.setCornerRadii(new float[]{r,r,r,r,0,0,0,0});
        sheet.setBackground(bg);sheet.setElevation(dp(14));sheet.setClickable(true);
        FrameLayout grip=new FrameLayout(this);View handle=new View(this);handle.setBackground(capsule(0xff545d69,3));
        grip.addView(handle,new FrameLayout.LayoutParams(dp(42),dp(4),Gravity.CENTER));
        sheet.addView(grip,-1,dp(24));grip.setContentDescription("Trascina per chiudere");grip.setOnClickListener(v->closePanel());
        grip.setOnTouchListener(new View.OnTouchListener(){
            float start;
            public boolean onTouch(View v,MotionEvent e){
                float dy=Math.max(0,e.getRawY()-start);
                switch(e.getActionMasked()){
                    case MotionEvent.ACTION_DOWN:sheet.animate().cancel();start=e.getRawY();break;
                    case MotionEvent.ACTION_MOVE:sheet.setTranslationY(dy);break;
                    case MotionEvent.ACTION_UP:
                        if(dy>dp(62)){closePanel();break;}
                        if(Math.abs(e.getRawY()-start)<dp(5)){v.performClick();break;}
                    case MotionEvent.ACTION_CANCEL:sheet.animate().translationY(0).setDuration(150).start();break;
                }
                return true;
            }
        });
        tabs=row();sheet.addView(tabs);
        scroll=new ScrollView(this);scroll.setScrollbarFadingEnabled(false);scroll.setVerticalScrollBarEnabled(true);body=new LinearLayout(this);body.setOrientation(LinearLayout.VERTICAL);
        body.setPadding(0,0,dp(3),dp(12));scroll.addView(body);sheet.addView(scroll,new LinearLayout.LayoutParams(-1,0,1));
        sheet.setVisibility(View.GONE);root.addView(sheet,new FrameLayout.LayoutParams(-1,dp(426),Gravity.BOTTOM|Gravity.CENTER_HORIZONTAL));
    }
    void openPanel(int i){
        boolean opening=sheet.getVisibility()!=View.VISIBLE;
        tab=i;shade.setVisibility(View.VISIBLE);sheet.setVisibility(View.VISIBLE);refreshPanel();scroll.scrollTo(0,0);
        if(opening){
            sheet.animate().cancel();sheet.setTranslationY(dp(60));sheet.setAlpha(.25f);
            sheet.animate().translationY(0).alpha(1).setDuration(190).start();
        }
    }
    void closePanel(){sheet.animate().cancel();sheet.setVisibility(View.GONE);shade.setVisibility(View.GONE);}
    void section(String title){
        TextView label=text(title.toUpperCase(java.util.Locale.ITALIAN),11,red?ORANGE:MUTED);
        label.setTypeface(Typeface.DEFAULT_BOLD);label.setLetterSpacing(.12f);
        label.setPadding(dp(2),dp(13),0,dp(6));body.addView(label);
    }
    void note(String s){
        TextView t=text(s,13,red?ORANGE:MUTED);t.setPadding(0,dp(8),0,dp(5));body.addView(t);
    }
    LinearLayout group(){
        LinearLayout l=row();l.setPadding(0,dp(3),0,dp(3));body.addView(l);return l;
    }
    TextView pill(LinearLayout l,String s,boolean on,Runnable run){
        TextView v=button(s,on,x->run.run());
        if(!on&&red)v.setTextColor(ORANGE);
        fit(v,14);
        add(l,v,1);return v;
    }
    void switchRow(String label,boolean on,Runnable run){
        LinearLayout l=group();l.setBackground(capsule(0xff1b222d,14));l.setPadding(dp(13),0,dp(9),0);
        LinearLayout.LayoutParams gap=new LinearLayout.LayoutParams(-1,-2);gap.topMargin=dp(6);l.setLayoutParams(gap);
        TextView t=text(label,15,red?ORANGE:LIGHT);fit(t,15);
        l.addView(t,new LinearLayout.LayoutParams(0,dp(48),1));
        android.widget.Switch s=new android.widget.Switch(this);s.setChecked(on);
        s.setThumbTintList(android.content.res.ColorStateList.valueOf(on?ORANGE:MUTED));
        s.setTrackTintList(android.content.res.ColorStateList.valueOf(on?0xff923e2b:0xff414958));
        s.setClickable(false);s.setFocusable(false);l.addView(s);l.setFocusable(true);l.setContentDescription(label+(on?", attivo":", disattivato"));
        l.setOnClickListener(v->{run.run();refreshPanel();});
    }
    TextView speciesInfo;
    void progressSpecies(){
        Species s=vision.species;
        if(speciesInfo!=null)speciesInfo.setText(s.loading?"Preparazione · "+s.progress+"%":s.info);
    }
    void speciesPanel(){
        Species s=vision.species;
        speciesInfo=null;
        section("Specie   /   SpeciesNet");
        if(!s.ready()){
            if(s.loading){
                speciesInfo=text("",14,ORANGE);body.addView(speciesInfo);progressSpecies();
                note("Tieni aperta l’app fino al completamento.");
                return;
            }
            note("Facoltativo · Con Internet, prima di collegarti al visore. Le immagini restano sul telefono.");
            pill(group(),"Scarica SpeciesNet · 224 MB",true,()->{
                if(wanted||vision.loading){message("Ferma la diretta e attendi eventuali download");return;}
                s.download(null);refreshPanel();
            });
            pill(group(),"Importa model.onnx",false,()->{
                if(wanted){message("Ferma prima la diretta");return;}
                startActivityForResult(new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*"),45);
            });
            note("Hugging Face · mgranberry / SpeciesNet 4.0.3a");
            return;
        }
        if(!s.enabled){
            pill(group(),s.testing?"Test in corso…":"Test SpeciesNet",false,s::test);
            note("Due analisi locali su un’immagine vuota. Nessun visore necessario.");
            if(!s.diagnostic.isEmpty())note(s.diagnostic);
            if(s.testing)return;
        }
        switchRow("Suggerisci la specie",s.enabled,()->{
            s.enabled=!s.enabled;
            s.reset(!s.enabled);
        });
        if(!s.enabled)return;
        LinearLayout l=group();
        for(String name:new String[]{"Europa","Mondo"}){
            boolean europe=name.equals("Europa");
            pill(l,name,europe==s.europe,()->{
                s.europe=europe;getPreferences(0).edit().putBoolean("europe",europe).apply();
                s.reset(false);refreshPanel();
            });
        }
        speciesInfo=text("",14,ORANGE);speciesInfo.setPadding(0,dp(9),0,0);body.addView(speciesInfo);progressSpecies();
        note("Attiva il rilevamento e la classe Animale. Il ? indica un’ipotesi ripetuta su almeno 2 analisi su 3. Affidabilità limitata sul termico.");
    }
    void paletteOption(LinearLayout line,int index){
        boolean chosen=selected[0]==index;
        LinearLayout tile=row();
        GradientDrawable bg=capsule(chosen?0xff39231f:0xff202834,13);
        bg.setStroke(dp(1),chosen?ORANGE:0xff303a47);
        tile.setBackground(new android.graphics.drawable.RippleDrawable(android.content.res.ColorStateList.valueOf(0x33ffffff),bg,null));
        tile.setPadding(dp(9),dp(6),dp(6),dp(6));
        GradientDrawable swatch=new GradientDrawable(GradientDrawable.Orientation.BL_TR,PALETTES[index]);
        swatch.setCornerRadius(dp(7));swatch.setStroke(dp(1),0x38ffffff);
        View sample=new View(this);sample.setBackground(swatch);tile.addView(sample,dp(23),dp(30));
        String name=Guide.choices[0][index];
        TextView label=text(name,14,chosen?ORANGE:LIGHT);label.setTypeface(Typeface.DEFAULT_BOLD);
        label.setPadding(dp(8),0,0,0);label.setMaxLines(2);label.setIncludeFontPadding(false);
        label.setHorizontallyScrolling(false);label.setAutoSizeTextTypeUniformWithConfiguration(10,14,1,android.util.TypedValue.COMPLEX_UNIT_SP);
        tile.addView(label,new LinearLayout.LayoutParams(0,-1,1));
        tile.setContentDescription(name);tile.setSelected(chosen);tile.setFocusable(true);
        tile.setOnClickListener(v->action(0,index));tile.setEnabled(live);
        add(line,tile,1);
    }
    void refreshPanel(){
        if(sheet.getVisibility()!=View.VISIBLE)return;
        body.removeAllViews();tabs.removeAllViews();
        String[] labels={"Visore","AI","App"};
        for(int i=0;i<3;i++){int j=i;pill(tabs,labels[i],i==tab,()->openPanel(j));}
        TextView close=control("",Glyph.CLOSE,"Chiudi",v->closePanel());
        LinearLayout.LayoutParams p=new LinearLayout.LayoutParams(dp(48),dp(48));p.leftMargin=dp(8);tabs.addView(close,p);
        if(tab==0){
            if(!live)note("Avvia la diretta per regolare il visore.");
            section("Palette");
            for(int i=0;i<6;i+=2){
                LinearLayout line=group();
                for(int pos=i;pos<i+2;pos++)paletteOption(line,pos);
            }
            for(int k=1;k<4;k++){
                final int setting=k;section(Guide.names[k]);
                LinearLayout line=group();
                line.setBackground(capsule(0xff0c1118,14));line.setPadding(dp(3),dp(3),dp(3),dp(3));
                for(int i=0;i<Guide.choices[k].length;i++){
                    int pos=i;boolean on=selected[k]==i;
                    TextView option=pill(line,Guide.choices[k][pos],on,()->action(setting,pos));
                    if(!on)option.setBackground(new android.graphics.drawable.RippleDrawable(android.content.res.ColorStateList.valueOf(0x44ff704e),capsule(0xff0c1118,11),null));
                    option.setSelected(on);option.setEnabled(live);
                    option.setContentDescription(Guide.names[k]+" "+Guide.choices[k][pos]);
                    option.setPadding(0,0,0,0);
                }
            }
            if(live){
                note("Il corallo indica l’ultimo comando accettato.");
                pill(group(),"Leggi batteria",false,()->action(-1,0));
            }
        }else if(tab==1){
            section("Riconoscimento");
            LinearLayout choices=group();
            pill(choices,"Casa",vision.home,()->vision.profile(true));
            pill(choices,"Fauna",!vision.home,()->vision.profile(false));
            if(vision.home){
                note("Persona, cane e gatto · YOLOv10n incluso. Per gli animali selvatici usa Fauna.");
            }else section("MegaDetector V6   /   640 px");
            if(!vision.home&&!vision.ready()){
                note("Prima di collegarti al visore, scarica il modello con Internet. Dopo il download l’analisi avviene sul telefono.");
                pill(group(),vision.loading?"Scaricamento…":"Scarica il modello · 4,9 MB",true,()->{
                    if(wanted){message("Disconnetti prima la diretta");return;}
                    vision.download(null);refreshPanel();
                });
                pill(group(),"Importa modello da file",false,()->{
                    if(!vision.loading)startActivityForResult(new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*"),44);
                });
                note("Hugging Face · Valen-Peregrine / mdv6-tflite · AGPL-3.0");
            }else{
                switchRow("Rilevamento in diretta",vision.enabled,()->{vision.enabled=!vision.enabled;vision.restart();});
                note(!vision.enabled?"Attivalo per mostrare i riquadri.":!live?"Pronto per la diretta.":"Analisi locale · "+aiTime+" ms");
            }
            
            section("Soglia di rilevamento");LinearLayout l=group();
            for(int n:(vision.home?new int[]{25,35,50,70}:new int[]{25,45,65,80}))pill(l,n+"%",n==vision.threshold,()->{
                vision.threshold=n;vision.restart();refreshPanel();});
            section("Soggetti");l=group();
            for(int j=0;j<3;j++){
                int bit=1<<j;pill(l,vision.labels()[j],(vision.mask&bit)!=0,()->{
                    if(vision.mask==bit){message("Scegli almeno un soggetto");return;}
                    vision.mask^=bit;vision.restart();refreshPanel();
                });
            }
            switchRow("Riquadri in foto e video",vision.burn,()->vision.burn=!vision.burn);
            note("Gli ID seguono il soggetto finché i riquadri si sovrappongono. I risultati possono essere errati.");
            if(!vision.home&&vision.ready())speciesPanel();
            section("Regolazioni");
            pill(group(),advanced?"Nascondi opzioni":"Palette e filtro prudente",false,()->{advanced=!advanced;refreshPanel();if(advanced)scroll.post(()->scroll.fullScroll(View.FOCUS_DOWN));});
            if(advanced){
            section("Immagine per AI");
            LinearLayout profiles=group();
            String[] modes={"Auto","Ferro","Originale"};
            for(int j=0;j<modes.length;j++){
                int m=j;
                pill(profiles,modes[j],vision.mode==m,()->{
                    vision.mode=m;if(m==1)vision.invert=false;
                    getPreferences(0).edit().putInt("thermalMode",m).apply();
                    vision.restart();refreshPanel();
                });
            }
            note(vision.mode==0?"Auto riconosce le tonalità viola e arancio. Se necessario, scegli Ferro.":vision.mode==1?"Ferro cambia solo l’ingresso AI. Usa la palette viola e arancio.":"Colori originali della diretta.");
            switchRow("Filtro prudente",vision.cautious,()->{
                vision.cautious=!vision.cautious;
                getPreferences(0).edit().putBoolean("cautious",vision.cautious).apply();vision.restart();
            });
            if(vision.cautious)note(vision.home?"Con Ferro, ricontrolla i casi dubbi usando un altro canale di colore.":"Veicoli da 80% in due analisi consecutive. Ignora riquadri oltre l’82% del video.");
            if(vision.mode!=1)switchRow("Inverti per nero caldo",vision.invert,()->{vision.invert=!vision.invert;vision.restart();});
            }
        }else{
            section("Buffer della diretta · ms");
            LinearLayout l=group();
            for(int j:new int[]{1,0,2,3,4}){int i=j;pill(l,""+buffers[i],i==index,()->{
                if(index==i)return;
                if(capture.current!=null){message("Ferma prima la registrazione");return;}
                index=i;getPreferences(0).edit().putInt("buffer",i).apply();
                updateLatency();refreshPanel();if(wanted)start();
            });}
            note("Cambiare il buffer riavvia la diretta.");
            section("Vista");
            switchRow("Riempi schermo",fill,()->{
                fill=!fill;getPreferences(0).edit().putBoolean("fill",fill).apply();scaleStream();
            });
            note("Ingrandisce la diretta tagliando i bordi. Foto e video conservano l’inquadratura completa.");
            section("Preferenze");
            boolean auto=getPreferences(0).getBoolean("auto",false);
            switchRow("Connessione all’apertura",auto,()->getPreferences(0).edit().putBoolean("auto",!auto).apply());
            switchRow("Interfaccia notturna",red,()->night(!red));
            pill(group(),"Impostazioni Wi-Fi",false,()->startActivity(new Intent(Settings.ACTION_WIFI_SETTINGS)));
            note("Termolume 0.6.1 alpha   /   TE425S APEX\n"+URL);
        }
    }
    @Override protected void onActivityResult(int request,int result,Intent data){
        super.onActivityResult(request,result,data);
        if(request==45&&result==RESULT_OK&&data!=null&&data.getData()!=null&&"content".equals(data.getData().getScheme())){
            vision.species.download(data.getData());refreshPanel();
        }
        if(request==44&&result==RESULT_OK&&data!=null&&data.getData()!=null&&"content".equals(data.getData().getScheme())){
            vision.download(data.getData());refreshPanel();
        }
    }
    void night(boolean value){
        red=value;getPreferences(0).edit().putBoolean("red",red).apply();
        Paint paint=new Paint();
        paint.setColorFilter(new ColorMatrixColorFilter(new float[]{
            .32f,.58f,.10f,0,0, 0,0,0,0,0, 0,0,0,0,0, 0,0,0,1,0}));
        sheet.setLayerType(red?View.LAYER_TYPE_HARDWARE:View.LAYER_TYPE_NONE,red?paint:null);
        for(View c:new View[]{top,bottom,idle,badge,notice})
            c.setLayerType(red?View.LAYER_TYPE_HARDWARE:View.LAYER_TYPE_NONE,red?paint:null);
        moon.setSelected(red);moon.setContentDescription(red?"Disattiva modalità notturna":"Attiva modalità notturna");
        icon(moon,Glyph.MOON,20,red?0xffffaaaa:LIGHT,false);
    }
    void toggle(){
        if(sheet.getVisibility()==View.VISIBLE){closePanel();return;}
        immersive=!immersive;idle.setVisibility(live||immersive?View.GONE:View.VISIBLE);badge.setVisibility(immersive && capture.current!=null?View.VISIBLE:View.GONE);
        arrange(bars.getWidth(),bars.getHeight());
        getWindow().getDecorView().setSystemUiVisibility(immersive?5894:0);
        bars.requestApplyInsets();
        if(immersive)Toast.makeText(this,"Tocca il video per tornare",Toast.LENGTH_SHORT).show();
        notice.setVisibility(immersive && !live?View.VISIBLE:View.GONE);
        notice.setText(state.getText());
    }
    @Override public void onBackPressed(){if(sheet.getVisibility()==View.VISIBLE)closePanel();else if(immersive)toggle();else super.onBackPressed();}
    boolean cameraRoute(Network n){
        LinkProperties lp=cm.getLinkProperties(n);
        if(lp==null)return false;
        for(LinkAddress a:lp.getLinkAddresses())
            if(a.getAddress().getHostAddress().startsWith("192.168.42."))return true;
        return false;
    }
    boolean bindWifi(){
        for(Network n:cm.getAllNetworks()){
            NetworkCapabilities caps=cm.getNetworkCapabilities(n);
            if(caps!=null && caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI)
                 && caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN)
                 && cameraRoute(n) && cm.bindProcessToNetwork(n)){wifi=n;return true;}
        }
        return false;
    }
    void status(String label,String detail){
        showTools();quickCommands();
        state.setTextColor(live?TEAL:wanted?ORANGE:LIGHT);state.setText(label);hint.setText(detail);notice.setText(label);
        notice.setVisibility(immersive && !live?View.VISIBLE:View.GONE);
    }
    void start(){
        release();
        if(!active || !wanted || engine==null)return;
        if(vision.loading||vision.species.loading){wanted=false;connect.setText("Connetti");status("Preparazione AI","Attendi il completamento prima di connetterti.");return;}
        connect.setText("Disconnetti");
        try{
            if(!bindWifi()){retry("Wi-Fi non collegato");return;}
            status("Connessione al TE425S…","192.168.42.1:8554/video  ·  RTSP/TCP");
            MediaPlayer p=player=new MediaPlayer(engine);
            p.attachViews(video,null,false,false);scaleStream();
            p.setEventListener(ev->{
                if(p!=player)return;
                switch(ev.type){
                    case MediaPlayer.Event.Vout:
                        if(ev.getVoutCount()>0 && !live){
                            live=true;vision.restart();refreshPanel();attempts=0;lastFrames=stale=0;
                            ui.removeCallbacks(timeout);
                            getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
                            status("●  In diretta  ·  TE425S","RTSP/TCP  ·  Tocca il video per espandere");
                            ui.postDelayed(check,2000);
                        }break;
                    case MediaPlayer.Event.EndReached:
                    case MediaPlayer.Event.EncounteredError:
                    case MediaPlayer.Event.Stopped: retry("Diretta interrotta");break;
                }
            });
            stream=new Media(engine,Uri.parse(URL));
            stream.setHWDecoderEnabled(true,false);
            stream.addOption(":rtsp-tcp");stream.addOption(":no-audio");
            stream.addOption(":network-caching="+buffers[index]);
            p.setMedia(stream);p.play();ui.postDelayed(timeout,14000);
        }catch(RuntimeException e){retry("Errore di connessione");}
    }
    final Runnable timeout=()->retry("Nessuna risposta dal visore");
    final Runnable check=new Runnable(){
        public void run(){
            if(!live||stream==null)return;
            IMedia.Stats stats=stream.getStats();
            if(stats!=null){
                int frames=stats.displayedPictures;
                if(lastFrames>0 && frames>=lastFrames){
                    long now=SystemClock.elapsedRealtime();
                    if(now>sampleAt)hint.setText(Math.round(1000.0*(frames-lastFrames)/(now-sampleAt))+" fps  ·  persi "+stats.lostPictures+"  ·  RTSP/TCP");
                }
                sampleAt=SystemClock.elapsedRealtime();
                if(frames>0 && frames==lastFrames)stale++;else stale=0;
                lastFrames=frames;
                if(stale>=5){retry("Video fermo");return;}
            }
            ui.postDelayed(this,2000);
        }
    };
    void retry(String why){
        release();if(!active||!wanted)return;
        int delay=1<<Math.min(3,++attempts);
        status(why+" · Riprovo tra "+delay+" s","Verifica il Wi-Fi del visore e chiudi TargetIR.");
        ui.postDelayed(this::start,delay*1000L);
    }
    void release(){
        capture.stop();ui.removeCallbacksAndMessages(null);live=false;vision.restart();java.util.Arrays.fill(selected,-1);showTools();quickCommands();refreshPanel();
        getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        MediaPlayer p=player;player=null;
        if(p!=null){
            p.setEventListener(null);p.detachViews();
            Media old=stream;stream=null;
            cleanup.execute(()->{try{p.stop();}finally{p.release();if(old!=null)old.release();}});
        }
        wifi=null;battery.setText("–");cm.bindProcessToNetwork(null);
    }
    void cancel(){
        wanted=false;release();connect.setText("Connetti");
        status("Visore offline","Tocca Connetti quando il Wi-Fi è pronto.");
    }
    @Override protected void onStart(){super.onStart();active=true;if(wanted)start();}
    @Override protected void onStop(){active=false;release();super.onStop();}
    @Override protected void onDestroy(){
        if(engine!=null)cleanup.execute(()->engine.release());
        vision.close();capture.close();rec.removeCallbacks(timer);commands.shutdownNow();cleanup.shutdown();super.onDestroy();
    }
}
