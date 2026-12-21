//go:build windows

package idpclient

import (
	"syscall"
	"unsafe"
)

// libNames 是 Windows 下的控制层动态库文件名。
var libNames = []string{"controller.dll"}

// winAPI 通过 LoadLibrary/GetProcAddress 绑定控制层导出。
type winAPI struct {
	dll     *syscall.LazyDLL
	push    *syscall.LazyProc
	process *syscall.LazyProc
	pop     *syscall.LazyProc
	size    *syscall.LazyProc
}

func openController(path string) (api, error) {
	dll := syscall.NewLazyDLL(path)
	if err := dll.Load(); err != nil {
		return nil, err
	}
	return &winAPI{
		dll:     dll,
		push:    dll.NewProc("idp_push"),
		process: dll.NewProc("app_idp_process"),
		pop:     dll.NewProc("idp_pop_json"),
		size:    dll.NewProc("idp_stack_size"),
	}, nil
}

func (w *winAPI) Push(typ, source, data string) int {
	t, _ := syscall.BytePtrFromString(typ)
	s, _ := syscall.BytePtrFromString(source)
	d, _ := syscall.BytePtrFromString(data)
	r, _, _ := w.push.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(d)))
	return int(r)
}

func (w *winAPI) Process() int {
	r, _, _ := w.process.Call(0)
	return int(r)
}

func (w *winAPI) PopJSON(buf []byte) int {
	if len(buf) == 0 {
		return 0
	}
	n, _, _ := w.pop.Call(0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return int(n)
}

func (w *winAPI) StackSize() int {
	r, _, _ := w.size.Call(0)
	return int(r)
}
