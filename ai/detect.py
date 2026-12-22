# SPDX-License-Identifier: GPL-3.0-only
"""Local LiteRT worker. Binary BGR input, newline JSON output."""
import json
from pathlib import Path
import struct
import sys
import time
import numpy as np

MODEL = Path(__file__).with_name("detect.tflite")
LABELS = ["car", "cat", "dog", "person"]


def decode(raw):
    a = np.asarray(raw).squeeze()
    if a.ndim != 2 or 8 not in a.shape:
        raise ValueError(f"Unexpected detector shape {a.shape}")
    if a.shape[0] == 8:
        a = a.T
    valid = np.isfinite(a).all(axis=1)
    scores = a[:, 4:].max(axis=1)
    order = np.flatnonzero(valid & (scores >= .25) & (scores <= 1))
    order = order[np.argsort(-scores[order])[:300]]
    scale = 640 if np.any(a[valid, :2] > 2) else 1
    result = []
    for i in order:
        x, y, w, h = (a[i, :4] / scale).tolist()
        c = int(a[i, 4:].argmax())
        l, t, r, b = max(0., x-w/2), max(0., y-h/2), min(1., x+w/2), min(1., y+h/2)
        if r-l < .01 or b-t < .01:
            continue
        def overlaps(d):
            if d["C"] != c:
                return False
            inter = max(0, min(d["R"], r)-max(d["L"], l))*max(0, min(d["B"], b)-max(d["T"], t))
            union = (r-l)*(b-t)+(d["R"]-d["L"])*(d["B"]-d["T"])-inter
            return inter > .45*union
        if not any(map(overlaps, result)):
            result.append(dict(C=c, S=float(scores[i]), L=l, T=t, R=r, B=b))
        if len(result) == 32:
            break
    return result


class Detector:
    def __init__(self, path):
        from ai_edge_litert.interpreter import Interpreter
        self.net = Interpreter(model_path=str(path), num_threads=2)
        self.net.allocate_tensors()
        self.src, = self.net.get_input_details()
        self.dst, = self.net.get_output_details()
        if tuple(self.src["shape"]) != (1, 640, 640, 3) or self.src["dtype"] != np.float32:
            raise ValueError("Expected float32 RGB 640x640")

    def detect(self, buf, w, h, inverse=False):
        image = np.frombuffer(buf, np.uint8).reshape(h, (w*3+3) & ~3)[:, :w*3].reshape(h, w, 3)
        idx = np.arange(640) + .5
        rgb = image[h-1-(idx*h/640).astype(int)[:, None], (idx*w/640).astype(int), ::-1].astype(np.float32)
        if inverse:
            rgb = 255-rgb
        rgb = np.clip((rgb-128)*1.3+128, 0, 255) / 255
        self.net.set_tensor(self.src["index"], rgb[None])
        self.net.invoke()
        return decode(self.net.get_tensor(self.dst["index"]))


def run():
    net = Detector(MODEL)
    if "--check" in sys.argv:
        start = time.monotonic()
        net.detect(bytes(640*480*3), 640, 480)
        print("LiteRT OK, CPU, first frame %.0f ms" % ((time.monotonic()-start)*1000))
        return
    print("READY", flush=True)
    stream = sys.stdin.buffer
    while header := stream.read(9):
        w, h, inv = struct.unpack("<IIB", header)
        if not (1 <= w <= 4096 and 1 <= h <= 4096):
            raise ValueError("Invalid image size")
        buf = stream.read(((w*3+3) & ~3)*h)
        print(json.dumps(net.detect(buf, w, h, inv), allow_nan=False), flush=True)


if __name__ == "__main__":
    run()
