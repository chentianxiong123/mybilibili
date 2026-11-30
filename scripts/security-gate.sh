#!/usr/bin/env bash
# 安全门禁：用「静态扫描 + 攻击回归测试」证明漏洞已修且不会回归。
# 比字符串匹配可靠：直接执行攻击载荷，验证系统拒绝。
set -uo pipefail
cd "$(dirname "$0")/.."
PATH="$PATH:/home/a1/go/bin"
export PATH

FAIL=0

# ---- 1. gosec 高危计数（只许降不许升）----
BASELINE=13
total=0
for d in shared/pkg services/*/; do
  [ -f "$d/go.mod" ] || continue
  n=$(cd "$d" && timeout 300 gosec -quiet -severity high ./... 2>/dev/null | grep -c 'Severity: HIGH' || true)
  total=$((total + n))
done
printf '  gosec 高危: %d ≤ %d\n' "$total" "$BASELINE"
[ "$total" -gt "$BASELINE" ] && { echo '  ✗ 超基线'; FAIL=1; }

# ---- 2. 攻击回归测试：每个已修漏洞都有对应攻击载荷 ----
run_security_tests() {
  local name="$1" dir="$2" pattern="$3"
  local out n
  out=$(cd "$dir" && timeout 600 go test -count=1 ./... -run "$pattern" 2>&1)
  n=$(echo "$out" | grep -c '^ok' || true)
  f=$(echo "$out" | grep -c '^FAIL' || true)
  printf '  %-30s %s\n' "$name" "$([ "$f" -eq 0 ] && echo PASS || echo FAIL)"
  if [ "$f" -gt 0 ] || [ "$n" -eq 0 ]; then
    echo "$out" | grep -E '^(--- FAIL|FAIL|\s+.*Error:)' | head -5
    FAIL=1
  fi
}

echo "  攻击回归测试:"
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
