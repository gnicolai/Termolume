# SPDX-License-Identifier: GPL-3.0-only
from pathlib import Path
import sys,unittest
import numpy as np
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'ai'))
from ground import unpack,prepare,decode

class GroundTest(unittest.TestCase):
    def test_adaptive(self):
        from ground import Adaptive
        a=Adaptive()
        sizes=[]
        for boxes in [[],[dict(C=0,S=.4,L=.1,T=.1,R=.3,B=.3)],[],[],[],[],[],[],[]]:
            sizes.append(a.size())
            a.observe(boxes)
        self.assertEqual(sizes,[640,320,640,640,640,320,320,320,640])
    def test_padding_and_rgb(self):
        image=unpack(bytes([0,0,255,0,255,0,0,0]),2,1)
        data,geo=prepare(image,2)
        self.assertEqual(geo,(0,0,1,.5))
        np.testing.assert_equal(data[0,:,0,0],[1,0,0])
        self.assertAlmostEqual(float(data[0,0,1,1]),114/255)
    def test_mapping_and_nms(self):
        raw=np.array([[.5,.5,.5,.25,.9,0,0],[.5,.5,.5,.25,.8,0,0],[.5,.5,.5,.25,0,.7,0],[.5,.1,.2,.1,0,0,.6],[.2,.5,.1,.1,0,0,.1]]).T[None]
        out=decode(raw,(0,.25,1,.5),.25,32)
        self.assertEqual([x['C'] for x in out],[0,1])
        self.assertEqual([out[0][k] for k in 'LTRB'],[.25,.25,.75,.75])
if __name__=='__main__': unittest.main()
