# -*- coding: utf-8 -*-
"""convert-html.dll 标签 XML 导出验证。"""
import ctypes
import os
import sys

DLL = os.path.join(os.path.dirname(os.path.abspath(__file__)), "convert-html.dll")
if not os.path.exists(DLL):
    DLL = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "build", "dll", "convert-html.dll")
lib = ctypes.CDLL(DLL)


def call_text(fn, text):
    f = getattr(lib, fn)
    f.restype = ctypes.c_int
    buf = ctypes.create_string_buffer(1 << 20)
    n = f(ctypes.c_void_p(None), text.encode("utf-8"), buf, ctypes.c_int(len(buf)))
    assert n > 0, (fn, n)
    return buf.raw[:n].decode("utf-8")


ok = 0
fail = 0


def check(name, cond, detail=""):
    global ok, fail
    if cond:
        ok += 1
        print("PASS", name)
    else:
        fail += 1
        print("FAIL", name, detail)


xml = call_text("convert_tagxml", "# 标题\n\n**粗体** 与 [链接](https://example.com)")
check("MD→XML 标题", "<h1>标题</h1>" in xml, xml)
check("MD→XML 粗体", "§bold@1 粗体§/bold" in xml, xml)
check("MD→XML 链接", "§link@https://example.com 链接§/link" in xml, xml)

md = call_text("convert_tagxml_to_md", "<document><p>§font@12 字体§/font</p></document>")
check("XML→MD 字体", '<span style="font-size:12px">字体</span>' in md, md)
check("XML→MD 无 § 残留", "§" not in md, md)

roundtrip = call_text("convert_tagxml", '<span style="font-size:12px">字体</span>')
check("字体往返", "§font@12 字体§/font" in roundtrip, roundtrip)

print(f"结果：{ok} 通过，{fail} 失败")
sys.exit(1 if fail else 0)
