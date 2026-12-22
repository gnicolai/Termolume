# SPDX-License-Identifier: GPL-3.0-only
import sys
import unittest
from pathlib import Path
import numpy as np
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"ai"))
from wildlife import check_labels, parse_results, unpack


class CheckWildlife(unittest.TestCase):
    def test_labels(self):
        check_labels({0:"Wild boar",1:"Red deer",2:"Roe deer"})
        with self.assertRaises(ValueError):
            check_labels(["red deer", "wild boar", "roe deer"])

    def test_parse(self):
        rows = np.array([[0, .1, 1, .9, .8, i] for i in range(4)] + [[1, .1, 0, .9, .83, 1]])
        self.assertEqual([d["C"] for d in parse_results(rows)], [0, 1, 2])

    def test_unpack(self):
        raw = bytes([0,5,6,0,9,10,11,0])
        self.assertEqual(unpack(raw,1,2,False)[0,0].tolist(),[9,10,11])
        self.assertEqual(unpack(raw,1,2,True)[1,0].tolist(),[255,250,249])


if __name__=="__main__":
    unittest.main()
