import json
import os
import urllib.error
import urllib.request

TOKEN = os.environ["GH_TOKEN"]
OWNER = "hxr431023"
REPO = "md"
TAG = "v0.2.1"

BODY = """## MDRenderer v0.2.1 — Go rewrite, single binary + modular DLLs

This release replaces the GraalVM Java kernel with a pure Go implementation, keeping the existing C ABI so current frontends and math-library integrations keep working.

### What changed

- **Single-file edition**: the whole engine now builds as one `md.exe` (`go/single/md.go`), with a built-in `selftest` command (55 checks).
- **23 DLLs / 273 exports**: the same logic is split into `app`, `core`, `doc`, `tools` groups; every folder has one controller, and callers only talk to the controller.
- **Tag XML conversion**: `convert_tagxml` / `convert_tagxml_to_md` convert Markdown to and from wrapper tags such as `§font@12 text§/font`, with `<document>` blocks and lossless `<span>` round-trips.
- **`HDLL` environment variable**: DLLs are located through `%HDLL%` (also accepts `HDLL_DIR` / `MD_HDLL`), searching the root plus `app`, `core`, `doc`, `tools` subfolders.
- **One IDP stack per process**: rendering and CMD keep using `idp_push -> app_idp_process -> idp_pop_json`; all other modules expose plain C functions.
- **Log-driven cache preserved**: render/find/replace/insert/paged/visualize results are cached in FLF `CACHE` lines; a hit appends `"cached":true`.
- **Installer registers `HKCU\\Environment\\HDLL`** and installs the DLL tree into `{app}\\HDLL`.

### Verification

- `md.exe selftest`: **59 passed / 0 failed**
- DLL export check: **23 DLLs, 273 symbols**, all resolvable via `GetProcAddress`
- Integration tests: **33 passed / 0 failed** (UTF-8 byte counts, cache hits, zlib round-trip, TMMF/LERF, cross-DLL IDP)
- Cross-directory loading with `%HDLL%`: 14/14 checks passed

### Binary layout

```
HDLL/
  app/    controller.dll
  core/   core idp log compress config file single logmain
  doc/    docpack doc markdown render convert-html convert-text convert-txt2md quicksort
  tools/  toolspack tmmf lerf cmd threadstat visualize
```

> DLL and EXE binaries are intentionally excluded from git; use this installer or build them with `go/tools/build-dlls.ps1`. The `compress` module uses zlib/DEFLATE while keeping the historical `.zst` suffix.

---

## MDRenderer v0.2.1 — Go 重写，单文件 + 模块化 DLL

本版把 GraalVM Java 内核整体换成纯 Go 实现，C ABI 保持不变，现有前端和数学库对接无需改动。

### 主要变化

- **单文件版**：整套引擎可编译为一个 `md.exe`（`go/single/md.go`），自带 `selftest`，55 项自检。
- **23 个 DLL / 273 个导出**：按 `app`、`core`、`doc`、`tools` 四组拆分；每个目录一个主控，调用方只跟主控打交道。
- **标签 XML 转换**：`convert_tagxml` / `convert_tagxml_to_md` 在 Markdown 与 `§font@12 正文§/font` 这类包含标签之间互转，支持 `<document>` 块结构和 `<span>` 无损往返。
- **`HDLL` 环境变量**：DLL 统一从 `%HDLL%` 查找（兼容 `HDLL_DIR`、`MD_HDLL`），先查根目录，再查 `app`、`core`、`doc`、`tools` 子目录。
- **进程内唯一 IDP 栈**：渲染与 CMD 仍走 `idp_push → app_idp_process → idp_pop_json`，其余模块走普通 C 函数接口。
- **日志缓存保留**：渲染/查找/替换/插入/分页/可视化结果写入 FLF 的 `CACHE` 行，命中时在 JSON 末尾追加 `"cached":true`。
- **安装器写入 `HKCU\\Environment\\HDLL`**，DLL 树安装到 `{app}\\HDLL`。

### 验证结果

- `md.exe selftest`：**59 通过 / 0 失败**
- DLL 导出核对：**23 个 DLL、273 个符号**，逐个 `GetProcAddress` 通过
- 集成测试：**33 通过 / 0 失败**（UTF-8 字节数、缓存命中、zlib 往返、TMMF/LERF、跨 DLL IDP）
- `%HDLL%` 跨目录加载：14/14 通过

### 目录布局

```
HDLL/
  app/    controller.dll
  core/   core idp log compress config file single logmain
  doc/    docpack doc markdown render convert-html convert-text convert-txt2md quicksort
  tools/  toolspack tmmf lerf cmd threadstat visualize
```

> DLL 与 EXE 按约定不入库；请用本安装包，或按 `go/tools/build-dlls.ps1` 自行构建。`compress` 模块实际使用 zlib/DEFLATE，但保留历史 `.zst` 后缀。
"""


def api(method, path, data=None, allow_empty=False):
    url = "https://api.github.com" + path
    body = json.dumps(data).encode("utf-8") if data is not None else None
    req = urllib.request.Request(url, data=body, method=method, headers={
        "Authorization": "Bearer " + TOKEN,
        "Accept": "application/vnd.github+json",
        "Content-Type": "application/json",
        "User-Agent": "md-release",
    })
    try:
        with urllib.request.urlopen(req, timeout=90) as r:
            return json.loads(r.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        if allow_empty and e.code in (404, 409, 422):
            return None
        raise SystemExit(f"HTTP {e.code} {method} {path}: {e.read().decode('utf-8', 'replace')[:400]}")


ref = api("GET", f"/repos/{OWNER}/{REPO}/git/ref/heads/main")
TARGET = ref["object"]["sha"]

tagref = api("POST", f"/repos/{OWNER}/{REPO}/git/refs",
             {"ref": f"refs/tags/{TAG}", "sha": TARGET}, allow_empty=True)
print("tag=" + (tagref["ref"] if tagref else "already exists"))

rel = api("POST", f"/repos/{OWNER}/{REPO}/releases", {
    "tag_name": TAG,
    "target_commitish": TARGET,
    "name": "MDRenderer v0.2.1 (Go)",
    "body": BODY,
    "draft": False,
    "prerelease": False,
}, allow_empty=True)
if rel is None:
    raise SystemExit("release create returned empty (already exists?)")
print("release_id=" + str(rel["id"]))
print("release_url=" + rel["html_url"])

asset_path = r"C:\wpjc\md\installer\MDRenderer-Setup.exe"
if os.path.exists(asset_path):
    with open(asset_path, "rb") as f:
        raw = f.read()
    url = (f"https://uploads.github.com/repos/{OWNER}/{REPO}/releases/{rel['id']}"
           "/assets?name=MDRenderer-Setup.exe")
    req = urllib.request.Request(url, data=raw, method="POST", headers={
        "Authorization": "Bearer " + TOKEN,
        "Content-Type": "application/octet-stream",
        "User-Agent": "md-release",
    })
    try:
        with urllib.request.urlopen(req, timeout=600) as r:
            a = json.loads(r.read().decode("utf-8"))
        print("asset_size=" + str(a["size"]))
        print("asset_url=" + a["browser_download_url"])
    except Exception as e:
        print("asset_failed=" + type(e).__name__ + ": " + str(e)[:300])
else:
    print("asset_missing")

print("RELEASE_OK")
