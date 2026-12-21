//go:build linux || darwin

package idpclient

/*
#cgo linux LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdlib.h>

static void* md_dlopen(const char* p) {
    return dlopen(p, RTLD_NOW | RTLD_GLOBAL);
}
static void* md_dlsym(void* h, const char* n) {
    return dlsym(h, n);
}
static const char* md_dlerror(void) {
    return dlerror();
}
// 控制层导出的四个函数首参都是历史保留位（GraalVM isolate 句柄），Go 版忽略，传 0。
static int md_call_push(void* f, char* t, char* s, char* d) {
    return ((int (*)(void*, char*, char*, char*))f)(0, t, s, d);
}
static int md_call_noarg(void* f) {
    return ((int (*)(void*))f)(0);
}
static int md_call_pop(void* f, char* buf, int n) {
    return ((int (*)(void*, char*, int))f)(0, buf, n);
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// libNames 是类 Unix 下的控制层动态库文件名（按优先级）。
var libNames = []string{"controller.so", "libcontroller.so"}

// unixAPI 通过 dlopen/dlsym 绑定控制层导出。
type unixAPI struct {
	h       unsafe.Pointer
	push    unsafe.Pointer
	process unsafe.Pointer
	pop     unsafe.Pointer
	size    unsafe.Pointer
}

func openController(path string) (api, error) {
	cp := C.CString(path)
	h := C.md_dlopen(cp)
	C.free(unsafe.Pointer(cp))
	if h == nil {
		return nil, fmt.Errorf("dlopen %s: %s", path, C.GoString(C.md_dlerror()))
	}
	u := &unixAPI{h: h}
	for _, s := range []struct {
		name string
		dst  *unsafe.Pointer
	}{
		{"idp_push", &u.push},
		{"app_idp_process", &u.process},
		{"idp_pop_json", &u.pop},
		{"idp_stack_size", &u.size},
	} {
		cs := C.CString(s.name)
		p := C.md_dlsym(h, cs)
		C.free(unsafe.Pointer(cs))
		if p == nil {
			return nil, fmt.Errorf("%s: 缺少导出 %s", path, s.name)
		}
		*s.dst = p
	}
	return u, nil
}

func (u *unixAPI) Push(typ, source, data string) int {
	t := C.CString(typ)
	s := C.CString(source)
	d := C.CString(data)
	defer func() {
		C.free(unsafe.Pointer(t))
		C.free(unsafe.Pointer(s))
		C.free(unsafe.Pointer(d))
	}()
	return int(C.md_call_push(u.push, t, s, d))
}

func (u *unixAPI) Process() int {
	return int(C.md_call_noarg(u.process))
}

func (u *unixAPI) PopJSON(buf []byte) int {
	if len(buf) == 0 {
		return 0
	}
	return int(C.md_call_pop(u.pop, (*C.char)(unsafe.Pointer(&buf[0])), C.int(len(buf))))
}

func (u *unixAPI) StackSize() int {
	return int(C.md_call_noarg(u.size))
}
