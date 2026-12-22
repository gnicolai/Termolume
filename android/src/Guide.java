// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;

import android.net.Network;
import java.io.*;
import java.net.*;
import org.json.JSONObject;

final class Guide {
    static final String[] names={"Palette","Luminosità","Contrasto","Zoom"};
    static final String[][] choices={{"Bianco caldo","Nero caldo","Rosso caldo","Ferro","Blu caldo","Verde caldo"},
            {"1","2","3","4","5"},{"1","2","3","4","5"},{"1×","2×"}};
    static final int[][] values={{0,9,11,2,4,5},{1,2,3,4,5},{1,2,3,4,5},{10,20}};
    static final String base="http://192.168.42.1/api/v1/";
    static HttpURLConnection open(Network wifi,String path)throws IOException {
        HttpURLConnection c=(HttpURLConnection)wifi.openConnection(new URL(base+path),Proxy.NO_PROXY);
        c.setInstanceFollowRedirects(false);
        c.setUseCaches(false);
        c.setConnectTimeout(1800);
        c.setReadTimeout(2000);
        c.setRequestProperty("Connection","close");
        return c;
    }
    static byte[] packet(int row,int pos){
        int n=values[row][pos];
        if(row==3)return ("{\"value\":\""+n+"\"}").getBytes(java.nio.charset.StandardCharsets.UTF_8);
        byte a=(byte)(row==0?0:3), b=(byte)(row==0?4:8+row);
        return new byte[]{85,(byte)170,7,2,a,b,0,0,0,(byte)n,(byte)(7^2^a^b^n),(byte)240};
    }
    static String send(Network wifi,int row,int pos)throws IOException {
        boolean zoom=row==3;
        HttpURLConnection c=open(wifi,zoom?"camera/seekzoom":"files/customdata");
        try{
            byte[] data=packet(row,pos);
            c.setRequestMethod(zoom?"PUT":"POST");
            c.setRequestProperty("Content-Type",zoom?"application/json":"application/customdata");
            c.setDoOutput(true);c.setFixedLengthStreamingMode(data.length);
            try(OutputStream os=c.getOutputStream()){os.write(data);}
            int code=c.getResponseCode();
            return code>=200 && code<300?"Inviato · "+names[row]+" "+choices[row][pos]:"Errore HTTP "+code;
        }finally{c.disconnect();}
    }
    static String battery(Network wifi){
        for(String route:new String[]{"measure/getDeviceInfo","misc/deviceinfo"}){
            HttpURLConnection c=null;
            try{
                c=open(wifi,route);
                if(c.getResponseCode()!=200)continue;
                ByteArrayOutputStream out=new ByteArrayOutputStream();
                try(InputStream in=c.getInputStream()){
                    byte[] buf=new byte[2048];int count;
                    while(out.size()<32768 && (count=in.read(buf))!=-1)out.write(buf,0,count);
                }
                JSONObject obj=new JSONObject(out.toString("UTF-8"));
                if(obj.optJSONObject("data")!=null)obj=obj.getJSONObject("data");
                for(String k:new String[]{"battery_percent","battery_percentage","batteryPercent","battery_level_percent","battery"}){
                    String raw=obj.optString(k,"").trim();
                    if(k.equals("battery")&&!raw.endsWith("%"))continue;
                    if(!raw.matches("[0-9]{1,3}%?"))continue;
                    int level=Integer.parseInt(raw.replace("%",""));
                    if(level<=100)return level+"%";
                }
            }catch(Exception ignored){}finally{if(c!=null)c.disconnect();}
        }
        return "n.d.";
    }
}
