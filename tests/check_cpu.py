# SPDX-License-Identifier: GPL-3.0-only
"""Run from source with numpy installed. No camera or model needed."""
import unittest
from pathlib import Path
import sys
import numpy as np
sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "ai"))
from detect import Detector, decode


class Check(unittest.TestCase):
    def test_normalized_and_nms(self):
        rows = np.array([[.4,.4,.2,.3,.8,.1,.1,.2],
                         [.4,.4,.2,.3,.9,.1,.1,.2],
                         [.4,.4,.2,.3,.1,.9,.1,.2],
                         [.7,.7,.2,.3,.1,.1,.1,.24],
                         [.2,.2,.2,.2,.1,.1,.1,np.nan]])
        for a in [rows, rows.T]:
            out = decode(a[None])
            self.assertEqual(sorted(b["C"] for b in out), [0,1])
            self.assertAlmostEqual(out[0]["L"], .3)
            self.assertAlmostEqual(out[0]["S"], .9)

    def test_bgr_padding_orientation_inversion(self):
        class Probe:
            def set_tensor(self, idx, value):
                self.tensor = value
            def invoke(self):
                pass
            def get_tensor(self, idx):
                return np.zeros((1,8,2))
        d = Detector.__new__(Detector)
        d.src = d.dst = dict(index=0)
        d.net = Probe()
        for flip in [False, True]:
            d.detect(bytes([255,0,0,99,0,0,255,99]), 1, 2, flip)
            v = d.net.tensor
            self.assertEqual(v.dtype, np.float32)
            self.assertEqual(v.shape, (1,640,640,3))
            self.assertEqual(v[0,0,0].tolist(), [0,1,1] if flip else [1,0,0])
            self.assertEqual(v[0,-1,-1].tolist(), [1,1,0] if flip else [0,0,1])


if __name__ == "__main__":
    unittest.main()
