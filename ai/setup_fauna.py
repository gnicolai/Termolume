# SPDX-License-Identifier: GPL-3.0-only
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
from urllib.request import Request, urlopen

repo = "NavidGh/BambiMot"
path = "yolo26-s/runs/train_yolo26-s/weights/best.pt"
base = Path(__file__).resolve().parent
target = base / "bambi.pt"
with urlopen(Request("https://huggingface.co/api/models/"+repo+"?blobs=true",
                     headers={"User-Agent": "Termolume/0.8"}), timeout=45) as f:
    record = json.load(f)
rev = record["sha"]
item = next((s for s in record["siblings"] if s["rfilename"] == path), None)
if not item or not re.fullmatch("[0-9a-f]{40}", rev):
    raise RuntimeError("Unknown BAMBI revision or missing YOLO26-s file")
digest = item.get("lfs", {}).get("sha256", "")
if not re.fullmatch("[0-9a-f]{64}", digest):
    raise RuntimeError("No LFS digest available")
print("BAMBI", rev, path, digest)
if not target.exists() or hashlib.sha256(target.read_bytes()).hexdigest() != digest:
    with urlopen(f"https://huggingface.co/{repo}/resolve/{rev}/{path}", timeout=180) as f:
        data = f.read(128*1024*1024)
    if hashlib.sha256(data).hexdigest() != digest:
        raise RuntimeError("Incomplete download or SHA256 mismatch")
    tmp = target.with_suffix(".part")
    tmp.write_bytes(data)
    os.replace(tmp, target)
(base/"bambi-version.txt").write_text(f"{repo}\n{rev}\n{path}\n{digest}\n", encoding="utf-8")
subprocess.run([sys.executable, "-I", str(base/"wildlife.py"), "--check"], check=True)
