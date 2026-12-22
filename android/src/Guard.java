// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;
import java.util.*;

final class Guard {
    private Set<Integer> pending=new HashSet<>();
    List<Boxes.Box> filter(List<Boxes.Box> input){
        List<Boxes.Box> keep=new ArrayList<>();
        Set<Integer> fresh=new HashSet<>();
        for(Boxes.Box a:input){
            if((a.r-a.l)*(a.b-a.t)>.82f)continue;
            if(a.kind==2){
                if(a.score<.80f)continue;
                fresh.add(a.id);
                if(!pending.contains(a.id))continue;
            }
            keep.add(a);
        }
        pending=fresh;
        return keep;
    }
}
