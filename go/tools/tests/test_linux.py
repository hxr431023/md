#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Linux（.so）版 MDRenderer 部署验证。

用法：
    HDLL=/path/to/HDLL python3 test_linux.py [MDRenderer 可执行文件路径]

Windows 版对照脚本是 test_dist.py（.dll）；本脚本只跑 .so，且不依赖 graal 隔离线程。
"""
import ctypes
import json
import os
import subprocess
import sys
import tempfile

HD = os.environ.get("HDLL")
if not HD:
    sys.exit("请先设置 HDLL 指向 HDLL 目录")

fails = []


def check(name, cond, detail=""):
    print(("PASS " if cond else "FAIL ") + name + ((" :: " + str(detail)) if detail and not cond else ""))
    if not cond:
        fails.append(name)


def load(rel):
    return ctypes.CDLL(os.path.join(HD, rel))


buf = ctypes.create_string_buffer(1 << 20)
work = tempfile.mkdtemp(prefix="md_linux_")

# ---- 1. 控制层（app/controller.so）----
c = load("app/controller.so")
c.app_init.argtypes = [ctypes.c_void_p, ctypes.c_char_p]
c.app_init.restype = ctypes.c_int
check("app_init", c.app_init(None, work.encode()) == 0)

c.idp_stack_size.argtypes = [ctypes.c_void_p]
c.idp_stack_size.restype = ctypes.c_int
check("初始 IDP 栈为空", c.idp_stack_size(None) == 0)

c.idp_pop_json.argtypes = [ctypes.c_void_p, ctypes.c_char_p, ctypes.c_int]
c.idp_pop_json.restype = ctypes.c_int

# ---- 2. 叶子模块（tools/cmd.so）通过 dlopen 找到 controller.so ----
m = load("tools/cmd.so")
m.cmd_write_idp.argtypes = [ctypes.c_void_p, ctypes.c_char_p, ctypes.c_char_p, ctypes.c_char_p]
m.cmd_write_idp.restype = ctypes.c_int
check("cmd.so 经 HDLL 找到 app/controller.so", m.cmd_write_idp(None, b"", b"cmd_result", b'{"ok":1}') == 0)
check("IDP 栈由 controller 唯一持有", c.idp_stack_size(None) == 1, c.idp_stack_size(None))
c.idp_pop_json(None, buf, len(buf))
check("controller 能弹出叶子压入的包", b'{"ok":1}' in buf.value, buf.value)

m.cmd_exec.argtypes = [ctypes.c_void_p, ctypes.c_char_p, ctypes.c_char_p, ctypes.c_int]
m.cmd_exec.restype = ctypes.c_int
check("cmd_exec version", m.cmd_exec(None, b"version", buf, len(buf)) > 0)

# ---- 3. doc 组：Markdown → HTML ----
d = load("doc/docpack.so")
d.convert_html.argtypes = [ctypes.c_void_p, ctypes.c_char_p, ctypes.c_char_p, ctypes.c_int]
d.convert_html.restype = ctypes.c_int
n = d.convert_html(None, b"# \xe6\xa0\x87\xe9\xa2\x98\n\n**\xe7\xb2\x97**", buf, len(buf))
check("docpack 转换 HTML", n > 0 and b"<h1>" in buf.value, buf.value[:80])

# ---- 4. 标签 XML 双向 ----
x = load("doc/convert-html.so")
for fn in ("convert_tagxml", "convert_tagxml_to_md"):
    check("convert-html 导出 " + fn, hasattr(x, fn))
src = os.path.join(work, "a.md")
open(src, "w", encoding="utf-8").write("普通 **粗体** 与 `代码`\n")
out = os.path.join(work, "a.xml")
x.convert_tagxml_to_md.restype = ctypes.c_int
rc = x.convert_tagxml_file(None, src.encode(), out.encode())
check("MD→XML 文件转换", rc == 0 and os.path.exists(out), rc)
back = os.path.join(work, "b.md")
rc2 = x.convert_tagxml_to_md_file(None, out.encode(), back.encode())
check("XML→MD 文件转换", rc2 == 0 and os.path.exists(back), rc2)

# ---- 5. 工具组：LERF / TMMF ----
l = load("tools/lerf.so")
lerf = os.path.join(work, "t.lerf")
open(lerf, "w", encoding="utf-8").write("LERF.;utf8\nicon\n \n0\n<\\1>打开<1/>\n<\\2>保存<2/>\n…\n")
l.lerf_key_count.argtypes = [ctypes.c_void_p, ctypes.c_char_p]
l.lerf_key_count.restype = ctypes.c_int
l.lerf_validate.argtypes = [ctypes.c_void_p, ctypes.c_char_p]
l.lerf_validate.restype = ctypes.c_int
l.lerf_get_from_file.argtypes = [ctypes.c_void_p, ctypes.c_char_p, ctypes.c_char_p, ctypes.c_char_p, ctypes.c_int]
l.lerf_get_from_file.restype = ctypes.c_int
check("lerf 键数", l.lerf_key_count(None, lerf.encode()) == 2, l.lerf_key_count(None, lerf.encode()))
check("lerf 校验", l.lerf_validate(None, lerf.encode()) == 1)
check("lerf 取值", l.lerf_get_from_file(None, lerf.encode(), b"2", buf, len(buf)) == 6 and buf.value.decode() == "保存", buf.value)

# ---- 6. 单文件二进制 ----
exe = sys.argv[1] if len(sys.argv) > 1 else os.path.join(os.path.dirname(HD), "md")
if os.path.exists(exe):
    v = subprocess.run([exe, "version"], capture_output=True, text=True).stdout.strip()
    check("md version", "3.0" in v, v)
    st = subprocess.run([exe, "selftest"], capture_output=True, text=True).stdout
    check("md selftest 59/0", "59 通过，0 失败" in st, st[-200:])
else:
    check("md 二进制存在", False, exe)

print("\nFAILS:", fails if fails else "none")
sys.exit(1 if fails else 0)
