// Package idpclient 让叶子 DLL 通过 C 函数接口调用控制层 DLL 内的唯一 IDP 内存栈。
// 约定：全进程只有一个 IDP 栈，位于 controller（Windows: controller.dll，Linux: controller.so）；
// 叶子 DLL 不再各自持有栈。
//
// 本文件只放平台无关逻辑；动态库加载由 idpclient_windows.go / idpclient_unix.go 实现。
package idpclient

import (
	"os"
	"path/filepath"
	"sync"
)

// api 是控制层导出的四个 C 函数在进程内的绑定。
type api interface {
	Push(typ, source, data string) int
	Process() int
	PopJSON(buf []byte) int
	StackSize() int
}

var (
	once    sync.Once
	ctl     api
	loadErr error
)

// searchDirs 依次尝试：%HDLL% 及其子目录 / 当前进程目录 / 当前工作目录。
func searchDirs() []string {
	var dirs []string
	for _, k := range []string{"HDLL", "HDLL_DIR", "MD_HDLL"} {
		if v := os.Getenv(k); v != "" {
			dirs = append(dirs, v)
			for _, sub := range []string{"app", "core", "doc", "tools"} {
				dirs = append(dirs, filepath.Join(v, sub))
			}
		}
	}
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(exe))
	}
	if wd, err := os.Getwd(); err == nil {
		dirs = append(dirs, wd)
	}
	return dirs
}

func controllerPath() string {
	for _, d := range searchDirs() {
		for _, n := range libNames {
			p := filepath.Join(d, n)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	// 交给系统加载器按默认搜索路径再试一次
	return libNames[0]
}

func load() {
	ctl, loadErr = openController(controllerPath())
}

// Available 报告控制层动态库是否可用。
func Available() bool {
	once.Do(load)
	return loadErr == nil
}

// Push 压入请求包（队尾）。
func Push(typ, source, data string) int {
	once.Do(load)
	if loadErr != nil || ctl == nil {
		return -1
	}
	return ctl.Push(typ, source, data)
}

// Process 触发控制层处理最新请求。
func Process() int {
	once.Do(load)
	if loadErr != nil || ctl == nil {
		return -1
	}
	return ctl.Process()
}

// PopJSON 弹出队首结果 JSON。
func PopJSON() (string, bool) {
	once.Do(load)
	if loadErr != nil || ctl == nil {
		return "", false
	}
	buf := make([]byte, 1<<20)
	n := ctl.PopJSON(buf)
	if n <= 0 {
		return "", false
	}
	return string(buf[:n]), true
}

// StackSize 当前栈内包数量。
func StackSize() int {
	once.Do(load)
	if loadErr != nil || ctl == nil {
		return -1
	}
	return ctl.StackSize()
}

// Call 三段式：push → process → pop。
func Call(typ, data string) (string, bool) {
	if Push(typ, "leaf", data) != 0 {
		return "", false
	}
	Process()
	return PopJSON()
}
