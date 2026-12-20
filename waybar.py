"""Make a reversible edit to a single top-level Waybar JSONC object."""
import json
import os
import re
import sys
import tempfile
from pathlib import Path

MODULE = "custom/flow"
OPTIONS = {"format": "∵  Flow", "tooltip-format": "Flow", "on-click": "/usr/bin/flow --panel", "on-click-right": "/usr/bin/flow"}
TOKEN = re.compile(r'"(?:[^"\\]|\\.)*"|//[^\n]*|/\*.*?\*/', re.S)

def patch(text):
    clean = TOKEN.sub(lambda m: m[0] if m[0].startswith('"') else ' '*len(m[0]),text)
    def parse(s):
        s = re.sub(r'("(?:[^"\\]|\\.)*")|,(?=\s*[]}])', lambda m: m[1] or " ",s)
        return json.loads(s)
    old = parse(clean)
    if not isinstance(old,dict) or MODULE in old or MODULE in clean:
        raise ValueError("manual")
    right = old.get("modules-right")
    if not isinstance(right,list) or not all(isinstance(v,str) for v in right):
        raise ValueError("modules-right")
    matches = list(re.finditer(r'"modules-right"\s*:\s*\[',clean))
    if len(matches)!=1:
        raise ValueError("multiple")
    pos = matches[0].end()
    end = re.match(r'(?:\s*"(?:[^"\\]|\\.)*"\s*,?)*\s*\]',clean[pos:])
    if not end:
        raise ValueError("unexpected")
    offset = pos+end.end()-1
    prefix = "" if clean[:offset].rstrip().endswith(("[",",")) else ", "
    addition = prefix+json.dumps(MODULE)
    start = clean.index("{")+1
    definition = '\n  "custom/flow": '+json.dumps(OPTIONS,ensure_ascii=False)+','
    def insert(s):
        return s[:start]+definition+s[start:offset]+addition+s[offset:]
    if parse(insert(clean)) != {**old, MODULE:OPTIONS, "modules-right":right+[MODULE]}:
        raise ValueError("invalid output")
    return insert(text)

def change(folder, action):
    path = next(p for p in (folder/"config",folder/"config.jsonc") if p.is_file())
    if path.is_symlink():
        raise ValueError("symlink")
    backup = path.with_suffix(path.suffix+".flow-backup")
    data = path.read_bytes()
    if action=="pin":
        result = patch(data.decode()).encode()
        with backup.open("xb") as copy:
            os.fchmod(copy.fileno(),0o600)
            copy.write(data)
    elif action=="unpin":
        if backup.is_symlink():
            raise ValueError("symlink")
        result = backup.read_bytes()
        if patch(result.decode()).encode()!=data:
            raise ValueError("edited")
    else:
        raise ValueError("action")
    with tempfile.NamedTemporaryFile(dir=folder,delete=False) as tmp:
        tmp.write(result)
        os.fchmod(tmp.fileno(),path.stat().st_mode & 0o777)
    try:
        if path.read_bytes()!=data:
            raise ValueError("edited")
        os.replace(tmp.name,path)
        if action=="unpin":
            backup.unlink()
    finally:
        Path(tmp.name).unlink(missing_ok=True)

if __name__=="__main__":
    change(Path(os.environ.get("XDG_CONFIG_HOME") or Path.home()/".config")/"waybar",sys.argv[1])
