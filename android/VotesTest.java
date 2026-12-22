package it.giulionicolai.termolume.test04;
public class VotesTest {
    public static void main(String[] args){
        Votes v=new Votes();
        if(v.add(1,"Cane",.99,0)!=null||v.add(2,"Cane",.95,10)!=null||v.add(1,null,.88,100)!=null)throw new AssertionError();
        Votes.Suggestion a=v.add(1,"Cane",.55,500);
        if(a==null||!a.name.equals("Cane")||Math.abs(a.score-.77)>.001)throw new AssertionError();
        if(v.add(1,"Gatto",.95,1000)!=null||v.add(1,"Gatto",.34,1300)!=null||v.add(2,"Cane",.92,6000)!=null)throw new AssertionError();
        float[] z={999,1000,998};
        if(Votes.top(z)!=1||Math.abs(Votes.confidence(z,1)-.66524)>.001||Votes.top(new float[]{Float.NaN})!=-1)throw new AssertionError();
        System.out.println("Votes OK");
    }
}
