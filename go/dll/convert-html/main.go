package main

// 本文件由 tools/gen_dlls.py 生成，请勿手改；改 engine/api.go 后重新生成。
// MDRenderer Go DLL：薄 cgo 适配层。业务实现统一在 internal/engine。

/*
#include <stdlib.h>
#include <stdint.h>
*/
import "C"

import (
	"unsafe"

	"github.com/hxr431023/md/go/internal/engine"
)

func cstr(p *C.char) string {
	if p == nil {
		return ""
	}
	return C.GoString(p)
}

// writeBuf 写入 UTF-8 字节并返回实际字节数（不是字符数），缓冲区不足时按 rune 边界截断。
func writeBuf(buf *C.char, size C.int, s string) C.int {
	if buf == nil || size <= 0 {
		return 0
	}
	max := int(size) - 1
	b := []byte(s)
	if len(b) > max {
		cut := max
		for cut > 0 && b[cut]&0xC0 == 0x80 {
			cut--
		}
		b = b[:cut]
	}
	if len(b) > 0 {
		dest := unsafe.Slice((*byte)(unsafe.Pointer(buf)), int(size))
		copy(dest, b)
		dest[len(b)] = 0
	} else {
		*(*byte)(unsafe.Pointer(buf)) = 0
	}
	return C.int(len(b))
}

//export convert_html
func convert_html(t unsafe.Pointer, md, buf *C.char, size C.int) C.int {
	return writeBuf(buf, size, engine.ConvertHTML(cstr(md)))
}

//export convert_html_file
func convert_html_file(t unsafe.Pointer, in, out *C.char) C.int {
	return C.int(engine.ConvertHTMLFile(cstr(in), cstr(out)))
}

//export convert_tagxml
func convert_tagxml(t unsafe.Pointer, md, buf *C.char, size C.int) C.int {
	return writeBuf(buf, size, engine.ConvertTagXML(cstr(md)))
}

//export convert_tagxml_file
func convert_tagxml_file(t unsafe.Pointer, in, out *C.char) C.int {
	return C.int(engine.ConvertTagXMLFile(cstr(in), cstr(out)))
}

//export convert_tagxml_to_md
func convert_tagxml_to_md(t unsafe.Pointer, xmlText, buf *C.char, size C.int) C.int {
	return writeBuf(buf, size, engine.ConvertTagXMLToMD(cstr(xmlText)))
}

//export convert_tagxml_to_md_file
func convert_tagxml_to_md_file(t unsafe.Pointer, in, out *C.char) C.int {
	return C.int(engine.ConvertTagXMLToMDFile(cstr(in), cstr(out)))
}

func main() {}
