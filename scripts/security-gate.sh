#!/usr/bin/env bash
# 安全门禁：用「静态扫描 + 攻击回归测试」证明漏洞已修且不会回归。
# 比字符串匹配可靠：直接执行攻击载荷，验证系统拒绝。
#
# 关键：工具缺失 / 扫描失败必须让门禁失败，禁止 2>/dev/null || true 假绿。
set -euo pipefail
cd "$(dirname "$0")/.."

# 不硬编码开发机路径：gosec 由 go install 装到 GOBIN/GOPATH/bin；
# CI 在 test job 里显式 go install，本地用 devbase 镜像已预装。
GOBIN_DIR="$(go env GOBIN)"
[ -n "$GOBIN_DIR" ] || GOBIN_DIR="$(go env GOPATH)/bin"
export PATH="$PATH:$GOBIN_DIR"

command -v gosec >/dev/null 2>&1 || {
  echo "✗ 缺少 gosec：请先 go install github.com/securego/gosec/v2/cmd/gosec@v2.22.10"
  exit 1
}

# ---- 1. gosec 高危计数（只许降不许升）----
BASELINE=13
total=0
for d in shared/pkg services/*/; do
  [ -f "$d/go.mod" ] || continue
  # 用临时文件保留诊断；gosec 退出码 1 表示发现问题（正常），>1 才是真错误。
  report="$(mktemp)"
  set +e
  (cd "$d" && gosec -quiet -severity high -fmt=json -out="$report" ./...) >/dev/null 2>&1
  rc=$?
  set -e
  [ "$rc" -le 1 ] || { echo "✗ gosec 在 $d 执行失败(rc=$rc)"; cat "$report"; rm -f "$report"; exit 1; }
  n=$(python3 - "$report" <<'PY'
import json, sys, os
path = sys.argv[1]
# gosec 无问题时可能不写文件；空文件视为 0 issues。
if not os.path.exists(path) or os.path.getsize(path) == 0:
    print(0)
    sys.exit(0)
try:
    with open(path) as f:
        data = json.load(f)
    print(sum(1 for i in (data or {}).get("Issues", []) if i.get("severity") == "HIGH"))
except Exception as e:
    print(f"PARSE_ERROR:{e}", file=sys.stderr)
    sys.exit(2)
PY
)
  rm -f "$report"
  total=$((total + n))
done
printf '  gosec 高危: %d ≤ %d\n' "$total" "$BASELINE"
if [ "$total" -gt "$BASELINE" ]; then
  echo '  ✗ 高危超基线'
  exit 1
fi

# ---- 2. 攻击回归测试：每个已修漏洞都有对应攻击载荷 ----
run_security_tests() {
  local name="$1" dir="$2" pattern="$3"
  local out n f
  set +e
  out=$(cd "$dir" && go test -count=1 ./... -run "$pattern" 2>&1)
  rc=$?
  set -e
  [ "$rc" -eq 0 ] || { echo "  $name FAIL (rc=$rc)"; echo "$out" | tail -20; FAIL=1; return; }
  n=$(printf '%s\n' "$out" | grep -c '^ok' || true)
  [ "$n" -gt 0 ] || { echo "  $name FAIL (无测试命中)"; FAIL=1; return; }
  printf '  %-30s PASS\n' "$name"
}

echo "  攻击回归测试:"
FAIL=0
run_security_tests "密码重置/SQL注入/bcrypt" services/core 'TestSecurity_'
run_security_tests "CORS 通配+凭证"         shared/pkg     'TestCORS_'
run_security_tests "studio 任务越权"        services/studio 'Anonymous|OtherUser|Unauthorized'
run_security_tests "ai 客服越权"            services/ai    'CustomerReplyAuth|Reply.*Unauthorized|Anonymous'
run_security_tests "search 热搜刷量"        services/search 'HotIncrement_Anonymous|AuthGap'

echo "=============================="
if [ "$FAIL" -ne 0 ]; then
  echo "✗ 安全门禁失败"
  exit 1
fi
echo "✓ 安全门禁通过（静态扫描 + 攻击载荷均通过）"
echo "=============================="
