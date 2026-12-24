"""Offline package for a prebuilt linux/amd64 binary. Native Arch builds should use makepkg."""
import gzip, hashlib, io, os, sys, tarfile, time
from pathlib import Path
import zstandard
base=Path(__file__).resolve().parent
out=Path(sys.argv[1]).resolve() if len(sys.argv)>1 else base/"dist"
binary=out/"flow"
files={"usr/bin/flow":binary,"usr/share/applications/flow.desktop":base/"flow.desktop",
       "usr/share/icons/hicolor/256x256/apps/flow.png":base/"flow.png",
       "usr/share/licenses/flow-desktop/THIRD_PARTY.txt":base/"THIRD_PARTY.txt",
       "usr/share/doc/flow-desktop/README.md":base/"README.md"}
for fname,src in (("CHANGELOG.md","CHANGELOG.md"),("RELEASE.md","docs/RELEASE.md")):
    files["usr/share/doc/flow-desktop/"+fname]=base/src
data={k:v.read_bytes() for k,v in files.items()}
hdr=data["usr/bin/flow"][:20]
if not(hdr[:6]==b"\x7fELF\x02\x01" and hdr[18:20]==b"\x3e\x00"):
    sys.exit("Expected a 64-bit little-endian x86_64 Linux ELF")
stamp=int(os.environ.get("SOURCE_DATE_EPOCH",time.time()))
pkgbuild=(base/"PKGBUILD").read_text()
import re,shlex
def field(key):
    return re.search("^"+key+r"=(.+)$",pkgbuild,re.M)[1]
ver=field("pkgver")+"-"+field("pkgrel")
outpath=out/("flow-desktop-"+ver+"-x86_64.pkg.tar.zst")
total=sum(map(len,data.values()))
lines=["pkgname = flow-desktop","pkgbase = flow-desktop","pkgver = "+ver,"pkgdesc = Flow desktop panel and network diagnostics",
       "builddate = "+str(stamp),"packager = Flow local build","size = "+str(total),"arch = x86_64","license = LicenseRef-Flow"]
for key,which in (("depends","depend"),("optdepends","optdepend")):
    lines.extend(which+" = "+v for v in shlex.split(field(key)[1:-1]))
data[".PKGINFO"]=("\n".join(lines)+"\n").encode()
buf=io.BytesIO();mtree=["#mtree"]
with tarfile.open(fileobj=buf,mode="w",format=tarfile.USTAR_FORMAT) as tar:
    def add(path,content,mode):
        meta=tarfile.TarInfo(path);meta.uid=meta.gid=0;meta.uname=meta.gname="root";meta.mode=mode;meta.mtime=stamp
        row=f"./{path} time={stamp}.0 uid=0 gid=0 mode={mode:o}"
        if content is None:
            meta.type=tarfile.DIRTYPE;tar.addfile(meta);row+=" type=dir"
        else:
            meta.size=len(content);tar.addfile(meta,io.BytesIO(content))
            row+=f" type=file size={len(content)} sha256digest={hashlib.sha256(content).hexdigest()}"
        mtree.append(row)
    add(".PKGINFO",data[".PKGINFO"],0o644)
    for d in sorted({str(p) for k in files for p in Path(k).parents if str(p)!="."}):add(d,None,0o755)
    for k in sorted(files):add(k,data[k],0o755 if k=="usr/bin/flow" else 0o644)
    add(".MTREE",gzip.compress(("\n".join(mtree)+"\n").encode(),mtime=0),0o644)
payload=zstandard.ZstdCompressor(level=12,write_checksum=True).compress(buf.getvalue())
with tarfile.open(fileobj=io.BytesIO(zstandard.ZstdDecompressor().decompress(payload))) as test:
    for k,v in data.items():assert test.extractfile(k).read()==v
    assert test.getmember("usr/bin/flow").mode==0o755 and "type=file" in gzip.decompress(test.extractfile(".MTREE").read()).decode()
outpath.write_bytes(payload)
digest=hashlib.sha256(payload).hexdigest()
(out/"SHA256SUMS.txt").write_text(digest+"  "+outpath.name+"\n")
print(outpath, len(payload),digest)

