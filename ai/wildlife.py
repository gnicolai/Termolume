# SPDX-License-Identifier: GPL-3.0-only
"""Separate, offline BAMBI detector. Never use stdout for diagnostics."""
import contextlib
import json
import os
from pathlib import Path
import struct
import sys
import time
import numpy as np

ROOT = Path(__file__).resolve().parent
MODEL = ROOT / "bambi.pt"


def parse_results(boxes):
    result = []
    for row in boxes:
        x1, y1, x2, y2, score, label = map(float, row[:6])
        if not np.isfinite(row).all() or label not in (0, 1, 2) or not .25 <= score <= 1:
            continue
        x1, y1, x2, y2 = max(x1, 0), max(y1, 0), min(x2, 1), min(y2, 1)
        if x1 < x2 and y1 < y2:
            result.append(dict(C=int(label), S=score, L=x1, T=y1, R=x2, B=y2))
    return result[:32]


def unpack(buf, w, h, inverse):
    image = np.frombuffer(buf, np.uint8).reshape(h, (w*3+3) & ~3)[:, :w*3].reshape(h, w, 3)
    bgr = np.ascontiguousarray(image[::-1])
    return 255-bgr if inverse else bgr


def check_labels(names):
    if len(names) != 3:
        raise ValueError(f"Expected BAMBI three-class weights, found {names}")
    for i, choices in enumerate((("wildboar", "boar"), ("reddeer",), ("roedeer",))):
        text = "".join(c for c in str(names[i]).lower() if c.isalpha())
        if text not in choices:
            raise ValueError(f"Unexpected BAMBI class order: {names}")


class Wildlife:
    def __init__(self):
        os.environ.update(YOLO_OFFLINE="true", YOLO_AUTOINSTALL="false", YOLO_VERBOSE="false",
                          YOLO_CONFIG_DIR=str(ROOT / "fauna_config"), YOLO_TELEMETRY="false")
        if not MODEL.is_file():
            raise FileNotFoundError("Run Setup-Fauna.cmd")
        import torch
        torch.set_num_threads(3)
        from ultralytics import YOLO, settings
        settings.update({"sync": False})
        self.net = YOLO(str(MODEL), task="detect")
        check_labels(self.net.names)

    def detect(self, image):
        result = self.net.predict(source=image, imgsz=640, conf=.25, iou=.45, max_det=32,
                                  device="cpu", verbose=False, save=False)[0]
        boxes = result.boxes
        if not len(boxes):
            return []
        rows = np.column_stack((boxes.xyxyn.cpu().numpy(), boxes.conf.cpu().numpy(), boxes.cls.cpu().numpy()))
        return parse_results(rows)


def run():
    output = sys.stdout
    with contextlib.redirect_stdout(sys.stderr):
        net = Wildlife()
        start = time.monotonic()
        net.detect(np.zeros((480, 640, 3), dtype=np.uint8))
        if "--check" in sys.argv:
            print("BAMBI OK", net.net.names, "CPU warmup %.0f ms" % ((time.monotonic()-start)*1000), file=output)
            return
        print("READY", file=output, flush=True)
        stream = sys.stdin.buffer
        while header := stream.read(9):
            w, h, inv = struct.unpack("<IIB", header)
            if not (1 <= w <= 4096 and 1 <= h <= 4096):
                raise ValueError("Invalid image size")
            image = unpack(stream.read(((w*3+3) & ~3)*h), w, h, inv)
            print(json.dumps(net.detect(image), allow_nan=False), file=output, flush=True)


if __name__ == "__main__":
    run()
