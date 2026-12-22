package it.giulionicolai.termolume.test04;
import java.nio.*;
import java.util.*;
import java.nio.file.*;
public class BoxesTest {
    public static void main(String[] args)throws Exception{
        Boxes d=new Boxes();
        float[][] p=new float[7][8400];
        if(args.length>0){
            FloatBuffer f=ByteBuffer.wrap(Files.readAllBytes(Paths.get(args[0]))).order(ByteOrder.LITTLE_ENDIAN).asFloatBuffer();
            for(float[] row:p)f.get(row);
            List<Boxes.Box> b=d.decode(p,640,359,.45f,7);
            if(b.size()!=3||b.get(0).kind!=0||Math.abs(b.get(0).l-.0531677)>.0001)throw new AssertionError();
            for(Boxes.Box a:b)System.out.println(a.kind+" "+a.score+" "+a.l+" "+a.t);
            p=new float[7][8400];
        }
        for(int i=0;i<4;i++){p[0][i]=.2f*i+.1f;p[1][i]=.5f;p[2][i]=p[3][i]=.15f;p[4+i%3][i]=.9f;}
        p[0][3]=.1f;
        List<Boxes.Box> b=d.decode(p,640,480,.45f,7);
        if(b.size()!=3||b.get(1).kind!=1||b.get(2).kind!=2)throw new AssertionError();
        p[0][0]+=.01f;
        List<Boxes.Box> c=d.decode(p,640,480,.45f,1);
        if(c.size()!=1||c.get(0).id!=b.get(0).id||!d.decode(p,640,480,.95f,7).isEmpty())throw new AssertionError();
        System.out.println("Decode, overlap, tracking, filters OK");
    }
}
