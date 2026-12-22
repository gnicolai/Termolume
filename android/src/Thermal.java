// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;

// Preserve the image shown by VLC. Only condition the RGB input of the detector.
final class Thermal {
    static final int[] LUT=new int[256];
    static {for(int i=0;i<256;i++)LUT[i]=(int)(255*Math.pow(i/255.0,2.2));}
    static boolean iron(int[] p,int n){
        int purple=0,orange=0,total=0;
        for(int i=0;i<n;i+=31){
            int r=(p[i]>>16)&255,g=(p[i]>>8)&255,b=p[i]&255;
            if(r>g+18&&b>g+32)purple++;
            if(r>b+50&&r>g+24)orange++;
            total++;
        }
        return purple>total*.15 && orange>total*.008;
    }
    static int intensity(int pixel){return LUT[(pixel>>8)&255];}
}
