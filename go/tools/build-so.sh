#!/usr/bin/env bash
# 构建 MDRenderer Go 版全部模块为 Linux 共享库（c-shared → .so）
# 用法：./tools/build-so.sh            （输出到 build/linux/so）
#       OUT=/tmp/so ./tools/build-so.sh（自定义输出目录）
# 依赖：Go >= 1.26（go.mod 要求）、gcc、libc 开发头文件
set -euo pipefail

cd "$(dirname "$0")/.."
OUT="${OUT:-build/linux/so}"
mkdir -p "$OUT"

export CGO_ENABLED=1
MODS="idp compress log config file single doc markdown render convert-html convert-text convert-txt2md \
quicksort tmmf lerf cmd threadstat visualize logmain core docpack toolspack controller"

fail=0
for m in $MODS; do
  printf 'building %-14s' "$m"
  if go build -buildmode=c-shared -trimpath -ldflags "-s -w" -o "$OUT/$m.so" "./dll/$m" 2>"$OUT/$m.err"; then
    printf ' ok %10s bytes\n' "$(stat -c%s "$OUT/$m.so")"
    rm -f "$OUT/$m.err"
  else
    printf ' FAILED\n'
    cat "$OUT/$m.err"
    fail=$((fail + 1))
  fi
done

# 单文件版
printf 'building %-14s' "md(single)"
go build -trimpath -ldflags "-s -w" -o build/linux/md ./single
printf ' ok %10s bytes\n' "$(stat -c%s build/linux/md)"

echo "DONE fail=$fail modules=$(echo $MODS | wc -w)"
exit $fail
