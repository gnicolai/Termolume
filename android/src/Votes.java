// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;
import java.util.*;

final class Votes {
    static final class Suggestion {
        final String name;
        final double score;
        final long time;
        Suggestion(String n,double s,long t){name=n;score=s;time=t;}
    }
    private final Map<Integer,Deque<Suggestion>> history=new HashMap<>();
    static int top(float[] logits){
        int k=0;
        for(int i=0;i<logits.length;i++){
            if(!Float.isFinite(logits[i]))return -1;
            if(logits[i]>logits[k])k=i;
        }
        return k;
    }
    static double confidence(float[] logits,int k){
        double sum=0;
        for(float x:logits)sum+=Math.exp(x-logits[k]);
        return 1/sum;
    }
    Suggestion add(int id,String name,double score,long now){
        history.values().removeIf(q->now-q.getLast().time>5000);
        Deque<Suggestion> q=history.computeIfAbsent(id,k->new ArrayDeque<>());
        q.addLast(new Suggestion(name,score,now));
        while(q.size()>3||now-q.getFirst().time>5000)q.removeFirst();
        for(Suggestion a:q){
            if(a.name==null)continue;
            int n=0;double sum=0;long last=0;
            for(Suggestion b:q)if(a.name.equals(b.name)&&b.score>=.35&&b.score<=1){
                n++;sum+=b.score;last=b.time;
            }
            if(n>=2)return new Suggestion(a.name,sum/n,last);
        }
        return null;
    }
}
