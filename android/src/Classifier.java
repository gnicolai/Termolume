// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;
import java.nio.*;
import java.util.*;
import ai.onnxruntime.*;

// Used only by the secondary process. The session and its options have the same lifetime.
final class Classifier implements AutoCloseable {
    private OrtEnvironment env;
    private OrtSession session;
    private OrtSession.SessionOptions options;
    private ByteBuffer input;
    void load(String path)throws Exception{
        if(session!=null)return;
        env=OrtEnvironment.getEnvironment();
        options=new OrtSession.SessionOptions();
        options.setIntraOpNumThreads(1);
        options.setInterOpNumThreads(1);
        options.setCPUArenaAllocator(false);
        options.setMemoryPatternOptimization(false);
        options.setOptimizationLevel(OrtSession.SessionOptions.OptLevel.BASIC_OPT);
        input=ByteBuffer.allocateDirect(480*480*3).order(ByteOrder.nativeOrder());
        session=env.createSession(path,options);
    }
    float[] run(ByteBuffer src)throws Exception{
        input.clear();
        if(src.remaining()!=input.capacity())throw new IllegalArgumentException();
        input.put(src);input.flip();
        try(OnnxTensor in=OnnxTensor.createTensor(env,input,new long[]{1,480,480,3},OnnxJavaType.UINT8);
            OrtSession.Result out=session.run(Collections.singletonMap("images",in))){
            float[] z=((float[][])out.get(0).getValue())[0];
            if(z.length!=2498||Votes.top(z)<0)throw new IllegalStateException();
            return z;
        }
    }
    public void close(){
        try{if(session!=null)session.close();}catch(Exception ignored){}
        session=null;
        if(options!=null)options.close();
        options=null;input=null;
    }
}
