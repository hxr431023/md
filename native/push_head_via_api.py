"""通过 GitHub Git Data API 推送“当前索引树”，用于 github.com:443 被重置的环境。
- 父提交取远端分支 HEAD；不移动任何 tag。
- 只读本地 git 索引，不读工作区，保证与本地提交内容一致。
用法（Windows）：set GH_TOKEN=... && python push_head_via_api.py "commit message"
用法（Linux）：GH_TOKEN=... python3 push_head_via_api.py "commit message"
"""
import base64
import http.client
import json
import os
import subprocess
import sys
import time
import urllib.error
import urllib.request

TOKEN = os.environ["GH_TOKEN"]
OWNER = "hxr431023"
REPO = "md"
ROOT = os.environ.get("MD_ROOT") or os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
BRANCH = "main"
GIT = os.environ.get("GIT_BIN", "git")
MSG = sys.argv[1] if len(sys.argv) > 1 else "chore: sync"


def api(method, path, data=None, allow_empty=False, attempt=1):
    url = "https://api.github.com" + path
    body = json.dumps(data).encode("utf-8") if data is not None else None
    req = urllib.request.Request(url, data=body, method=method, headers={
        "Authorization": "Bearer " + TOKEN,
        "Accept": "application/vnd.github+json",
        "Content-Type": "application/json",
        "User-Agent": "md-repo-push",
    })
    try:
        with urllib.request.urlopen(req, timeout=90) as r:
            return json.loads(r.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        if allow_empty and e.code in (404, 409):
            return None
        raise SystemExit(f"HTTP {e.code} {method} {path}: {e.read().decode('utf-8', 'replace')[:400]}")
    except (urllib.error.URLError, http.client.RemoteDisconnected, TimeoutError, ConnectionError) as e:
        if attempt >= 3:
            raise SystemExit(f"NETWORK {method} {path}: {type(e).__name__}: {e}")
        time.sleep(2 * attempt)
        return api(method, path, data, allow_empty)


ref = api("GET", f"/repos/{OWNER}/{REPO}/git/ref/heads/{BRANCH}", allow_empty=True)
parent = ref["object"]["sha"] if ref else None
print("remote parent=" + str(parent))

raw = subprocess.check_output(
    [GIT, "-C", ROOT, "-c", "core.quotepath=false", "ls-files", "-s", "-z"]
).decode("utf-8")
items = []
for rec in raw.split("\0"):
    if not rec:
        continue
    meta, path = rec.split("\t", 1)
    mode, sha, stage = meta.split()
    items.append((path, sha))
print(f"files={len(items)}")

entries = []
seen = set()
for i, (path, sha) in enumerate(items, 1):
    if path in seen:
        continue
    seen.add(path)
    content = subprocess.check_output([GIT, "-C", ROOT, "cat-file", "blob", sha])
    blob = api("POST", f"/repos/{OWNER}/{REPO}/git/blobs",
               {"content": base64.b64encode(content).decode("ascii"), "encoding": "base64"})["sha"]
    entries.append({"path": path, "mode": "100644", "type": "blob", "sha": blob})
    if i % 25 == 0:
        print(f"blobs {i}/{len(items)}")

tree_sha = api("POST", f"/repos/{OWNER}/{REPO}/git/trees", {"tree": entries})["sha"]
print("tree=" + tree_sha)

commit_sha = api("POST", f"/repos/{OWNER}/{REPO}/git/commits",
                 {"message": MSG, "tree": tree_sha, "parents": [parent] if parent else []})["sha"]
print("commit=" + commit_sha)

api("PATCH", f"/repos/{OWNER}/{REPO}/git/refs/heads/{BRANCH}",
    {"sha": commit_sha, "force": False})
print("ref updated")
print("PUSH_OK")
