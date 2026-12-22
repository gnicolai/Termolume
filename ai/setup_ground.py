# SPDX-License-Identifier: GPL-3.0-only
import hashlib,os,sys,subprocess
from pathlib import Path
from urllib.request import urlopen
root=Path(__file__).resolve().parent
url='https://huggingface.co/Valen-Peregrine/mdv6-tflite/resolve/b3f30dd3b6953216f7cc311d5aea11a5400eacde/'
for n,digest in [(640,'330c828a19b6521b15cb162248a3fff172a3f4b47d3e8fd54fe8a758f8314751'),(320,'ad4ddf42a41e7fb893a5189ec2aee45bd704ea324ccf01511324cf071a3639ef')]:
    p=root/f'mdv6-yolov10c_{n}_fp16.tflite'
    if p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==digest: continue
    print('Download',p.name,flush=True)
    with urlopen(url+p.name,timeout=120) as f: data=f.read(6000000)
    if hashlib.sha256(data).hexdigest()!=digest: raise ValueError('SHA256 mismatch: '+p.name)
    tmp=p.with_suffix('.part')
    tmp.write_bytes(data)
    os.replace(tmp,p)
subprocess.run([sys.executable,'-I',str(root/'ground.py'),'--check'],check=True)
