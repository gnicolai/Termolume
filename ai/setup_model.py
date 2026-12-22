# SPDX-License-Identifier: GPL-3.0-only
from pathlib import Path
from urllib.request import urlopen
import hashlib
import subprocess
import sys

REV = "dc446b5c121a3cd8341cc8f003415828b26feafa"
ROOT = "https://raw.githubusercontent.com/nacl-dev/NoxVision/" + REV + "/app/src/main/assets/"
base = Path(__file__).resolve().parent
dst = base / "detect.tflite"
if not dst.exists():
    print("NoxVision / detect.tflite / " + REV, flush=True)
    with urlopen(ROOT+"labelmap.txt", timeout=30) as f:
        if f.read(2048).decode("utf-8-sig").split() != ["car", "cat", "dog", "person"]:
            raise ValueError("Model label order mismatch")
    with urlopen(ROOT+"detect.tflite", timeout=120) as f:
        data = f.read(128*1024*1024)
    if data[4:8] != b"TFL3" or len(data) >= 128*1024*1024:
        raise ValueError("Expected a complete TFLite model")
    tmp = dst.with_suffix(".tmp")
    tmp.write_bytes(data)
    tmp.replace(dst)
print("Model SHA256", hashlib.sha256(dst.read_bytes()).hexdigest())
subprocess.run([sys.executable, "-I", str(base/"detect.py"), "--check"], check=True)
