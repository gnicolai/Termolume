package it.giulionicolai.termolume.test04;
import java.util.*;
public class GuardTest {
    public static void main(String[] args) {
        Guard g=new Guard();
        Boxes.Box b=new Boxes.Box(.1f,.2f,.6f,.7f,.65f,2);
        Boxes.Box c=new Boxes.Box(.1f,.2f,.6f,.7f,.87f,2);
        Boxes.Box d=new Boxes.Box(0,0,1,.95f,.95f,2);
        for(Boxes.Box box:new Boxes.Box[]{b,b,d,d,c})if(!g.filter(Collections.singletonList(box)).isEmpty())throw new AssertionError();
        if(g.filter(Collections.singletonList(c)).size()!=1)throw new AssertionError();
        int[] p=new int[1024];Arrays.fill(p,0x510069);Arrays.fill(p,30,400,0xf57b00);
        if(!Thermal.iron(p,p.length)||Thermal.intensity(0xffffff)!=255)throw new AssertionError();
        Arrays.fill(p,0xeeeeee);if(Thermal.iron(p,p.length))throw new AssertionError();
        System.out.println("Guard OK");
    }
}
