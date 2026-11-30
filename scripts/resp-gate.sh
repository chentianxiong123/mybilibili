#!/usr/bin/env bash
# 响应规范化门禁：统计"手写 error map"数量，只许降不许升。
#
# 背景：项目原有 800+ 处手写 map[string]any{"code":X,"message":Y,...}
# 绕过 httputil.WriteOK/WriteError 统一出口。已批量收敛到 ~35 处，
# 剩余多为本地 writeJSON(w, map)（HTTP 200 + code 400/500 的历史形态），
# 修改 HTTP status 属破坏性变更，需逐接口评估，故用门禁锁住基线。
set -euo pipefail
cd "$(dirname "$0")/.."

BASELINE=0

count() {
  python3 - <<'PY'
import re, glob
pat = re.compile(r'map\[string\](?:any|interface\{\})\{"code":\s*[^,}\s]+')
n = 0
for f in glob.glob('services/**/*.go', recursive=True):
    if f.endswith('_test.go'):
        continue
    with open(f, errors='ignore') as fh:
        n += sum(1 for line in fh if pat.search(line))
print(n)
PY
}

cur=$(count)
echo "=============================="
echo " 响应规范化门禁"
echo "  手写 error map: $cur ≤ $BASELINE"
if [ "$cur" -gt "$BASELINE" ]; then
  echo "✗ 新增了手写 error map，请改用 httputil.WriteOK/WriteError"
  exit 1
fi
echo "✓ 响应规范化门禁通过"
echo "=============================="
