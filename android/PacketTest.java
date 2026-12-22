package it.giulionicolai.termolume.test04;
class PacketTest {
  public static void main(String[] args) {
    int[][] expected={{0,9,11,2,4,5},{1,2,3,4,5},{1,2,3,4,5}};
    int[] a={0,3,3},b={4,9,10};
    for(int r=0;r<3;r++)for(int i=0;i<expected[r].length;i++){
      byte[] p=Guide.packet(r,i);
      if(p.length!=12 || p[0]!=85 || p[1]!=-86 || p[2]!=7 || p[3]!=2 || p[4]!=a[r] || p[5]!=b[r] || p[6]!=0 || p[7]!=0 || p[8]!=0 || p[9]!=expected[r][i] || p[11]!=-16)throw new AssertionError();
      int x=0;for(int j=2;j<=10;j++)x^=p[j];if(x!=0)throw new AssertionError();
    }
    for(int i=0;i<2;i++)if(!new String(Guide.packet(3,i)).equals("{\"value\":\""+(10+i*10)+"\"}"))throw new AssertionError();
    System.out.println("18 commands OK");
  }
}
