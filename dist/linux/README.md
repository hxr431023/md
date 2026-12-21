# MDRenderer v3.0 — Linux 构建（amd64）

同一份 Go 源码在 Linux 上编译出的可执行文件与共享库。与 Windows 版功能对齐，差别只在动态库后缀（`.dll` → `.so`）和加载方式。

## 1. 目录布局

```
linux/
├── md                     # 单文件版可执行程序（自带 selftest）
└── HDLL/                  # 动态库根目录，由环境变量 HDLL 指向
    ├── app/   controller.so
    ├── core/  core idp log logmain compress config file single
    ├── doc/   docpack doc markdown render convert-html convert-text convert-txt2md quicksort
    └── tools/ toolspack tmmf lerf cmd threadstat visualize
```

共 **23 个共享库、317 个 C 导出**，与 Windows 版同名同签名，调用方代码不需要改函数名。

## 2. 环境变量

```bash
export HDLL=/opt/MDRenderer/HDLL      # 指向 HDLL 目录本身
export LD_LIBRARY_PATH="$HDLL:$HDLL/app:$HDLL/core:$HDLL/doc:$HDLL/tools:$LD_LIBRARY_PATH"
```

- 查找顺序：`HDLL` → `HDLL_DIR` → `MD_HDLL`，每个根目录再依次查自身与 `app`、`core`、`doc`、`tools` 子目录；最后回退到可执行文件目录、当前工作目录。
- 控制层文件名：Linux 认 `controller.so`，其次 `libcontroller.so`（对应 Windows 的 `controller.dll`）。
- 叶子模块通过 `dlopen` 找到控制层，全进程仍只有一个 IDP 栈。

## 3. 依赖

| 项 | 要求 |
|----|------|
| 架构 | x86-64（amd64） |
| libc | glibc ≥ 2.35（Ubuntu 22.04 基线）；`ldd` 显示仅依赖 `libc.so.6` 与 `ld-linux-x86-64.so.2` |
| 其它库 | 无。Go 静态链接运行时，不需要 Go 环境、不需要 libgo、不需要 mingw |
| 编译期 | Go ≥ 1.26（go.mod 要求）、gcc、libc 头文件、`-ldl` |

## 4. 使用

```bash
./md version              # MDRenderer v3.0 (go)
./md selftest             # 59 项自检
./md --convert in.md out.html
./md file.md
```

共享库供外部程序（C/C++/C#/Python/Rust）通过 `dlopen` + `dlsym` 调用，导出签名与 Windows 版一致；语言文件读写见 `HDLL/tools/LERF-使用说明.md`。

## 5. 重新编译

```bash
cd go
export GOTOOLCHAIN=go1.27.5        # 或用发行版自带的 Go ≥ 1.26
./tools/build-so.sh                # 输出 build/linux/so/*.so 与 build/linux/md
```

`build-so.sh` 逐个模块执行：

```bash
go build -buildmode=c-shared -trimpath -ldflags "-s -w" -o build/linux/so/<模块>.so ./dll/<模块>
go build -trimpath -ldflags "-s -w" -o build/linux/md ./single
```

## 6. 验证结果（本构建实测）

| 项 | 结果 |
|----|------|
| `md selftest` | 59 通过 / 0 失败 |
| `md version` | `MDRenderer v3.0 (go)` |
| 导出核对 | 23 个 `.so`、317 个符号，逐个 `dlsym` 命中 |
| `tools/tests/test_linux.py` | 16 项全通过（含跨目录 IDP、标签 XML 往返、LERF、selftest） |
| 依赖检查 | 单文件与 `.so` 均只链 `libc` |

## 7. 与 Windows 版的差异点

| 项 | Windows | Linux |
|----|---------|-------|
| 动态库 | `.dll`（MinGW 交叉 gcc） | `.so`（系统 gcc） |
| 定位机制 | `LoadLibrary` + `%HDLL%` | `dlopen` + `$HDLL` |
| 控制层文件名 | `controller.dll` | `controller.so` |
| 平台无关性实现 | `internal/idpclient/idpclient_windows.go` | `internal/idpclient/idpclient_unix.go` |

编译期按构建标签自动选择；上层 `Push/Process/PopJSON/StackSize/Call` 接口两边完全一致。

## 8. 已知限制

- 仅提供 amd64 构建，未交叉编译 arm64。
- 前端（`pyfrontend` / `rust_frontend`）仍是 Windows 侧的 GUI 程序，Linux 包只含引擎与共享库，不含图形界面。
- `md_setup.iss` 安装器为 Windows 专用；Linux 直接用 tar 包解压即可，无需注册表。
