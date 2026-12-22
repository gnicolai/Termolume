# SPDX-License-Identifier: GPL-3.0-only
# Pack the logo DIB into a COFF resource for Go's Windows linker.
from struct import pack
from pathlib import Path
import subprocess
png=subprocess.check_output(['go','run','iconbitmap.go'])
group=pack('<HHHBBBBHHIH',0,1,1,128,128,0,0,1,32,len(png),1)
def tree(*entries):
    return pack('<IIHHHH',0,0,0,0,0,len(entries))+b''.join(pack('<II',k,v) for k,v in entries)
dirbit=1<<31
data=tree((3,dirbit+32),(14,dirbit+80))
for offset,leaf in [(56,128),(104,144)]:
    data+=tree((1,dirbit+offset))+tree((0,leaf))
data+=pack('<8I',180,len(png),0,0,160,len(group),0,0)+group+png
data+=bytes(-len(data)%4)
relocs=b''.join(pack('<IIH',v,0,3) for v in (128,144))
head=pack('<HHIIIHH',0x8664,1,0,60+len(data)+20,1,0,0)
section=pack('<8sIIIIIIHHI',b'.rsrc',0,0,len(data),60,60+len(data),0,2,0,0x40000040)
sym=pack('<8sIhHBBI',b'.rsrc',0,1,0,3,0,4)
Path('icon_windows_amd64.syso').write_bytes(head+section+data+relocs+sym)
