// SPDX-License-Identifier: GPL-3.0-only
package it.giulionicolai.termolume.test04;
import java.nio.*;
import java.util.*;
import ai.onnxruntime.*;

final class HomeNet implements AutoCloseable {
    private final OrtEnvironment env=OrtEnvironment.getEnvironment();
    private final OrtSession.SessionOptions options=new OrtSession.SessionOptions();
    private final OrtSession session;
    private final FloatBuffer input=ByteBuffer.allocateDirect(640*640*12).order(ByteOrder.nativeOrder()).asFloatBuffer();
    HomeNet(byte[] bytes)throws Exception{
        options.setIntraOpNumThreads(3);
        options.setInterOpNumThreads(1);
        options.setOptimizationLevel(OrtSession.SessionOptions.OptLevel.BASIC_OPT);
        session=env.createSession(bytes,options);
    }
    float[] run(ByteBuffer mono)throws Exception{
        if(mono.remaining()!=640*640)throw new IllegalArgumentException();
        input.clear();
        while(mono.hasRemaining())input.put((mono.get()&255)/255f);
        FloatBuffer plane=input.duplicate();plane.flip();
        input.put(plane);plane.rewind();input.put(plane);input.flip();
        try(OnnxTensor in=OnnxTensor.createTensor(env,input,new long[]{1,3,640,640});
            OrtSession.Result out=session.run(Collections.singletonMap("images",in))){
            FloatBuffer f=((OnnxTensor)out.get(0)).getFloatBuffer();
            if(f.remaining()!=1800)throw new IllegalStateException();
            float[] z=new float[1800];f.get(z);return z;
        }
    }
    public void close(){
        try{session.close();}catch(Exception ignored){}
        options.close();
    }
}
