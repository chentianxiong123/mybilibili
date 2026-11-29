#!/usr/bin/env bash
# 架构门禁 — 锁死「只许降不许升」的耦合指标。
#
# 背景：审计发现 98 处 handler 穿透 repository 私有字段（.repo.db.）、
# 187 处裸 http.Error 绕过统一错误出口。这些数字只能降，不能升。
#
# 用法：
#   bash scripts/arch-gate.sh            # 检查（超阈值 FAIL）
#   bash scripts/arch-gate.sh --update   # 更新基线（修好后收紧）
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

# ---- 基线（只允许 ≤）----
REPO_DB_MAX=98
HTTP_ERROR_MAX=187

fail=0

count_repo_db() {
  grep -rn '\.repo\.db\.' --include='*.go' services/ shared/ 2>/dev/null \
    | grep -v '_test\.go' | wc -l | tr -d ' '
}

count_http_error() {
  grep -rn 'http\.Error(' --include='*.go' services/ 2>/dev/null \
    | grep -v '_test\.go' | wc -l | tr -d ' '
}

check() {
  local name="$1" actual="$2" max="$3"
  if [ "$actual" -gt "$max" ]; then
    printf '  ✗ %-28s %4d > %4d  (超基线 %d)\n' "$name" "$actual" "$max" "$((actual-max))"
    fail=1
  else
    printf '  ✓ %-28s %4d ≤ %4d\n' "$name" "$actual" "$max"
  fi
}

echo "========== 架构门禁 =========="
repo_db=$(count_repo_db)
http_error=$(count_http_error)
check "handler 穿透 .repo.db." "$repo_db" "$REPO_DB_MAX"
check "裸 http.Error" "$http_error" "$HTTP_ERROR_MAX"

if [ "${1:-}" = "--update" ]; then
  echo "  更新基线: REPO_DB_MAX=$repo_db HTTP_ERROR_MAX=$http_error"
  sed -i "s/^REPO_DB_MAX=.*/REPO_DB_MAX=$repo_db/; s/^HTTP_ERROR_MAX=.*/HTTP_ERROR_MAX=$http_error/" "${BASH_SOURCE[0]}"
  echo "✓ 基线已更新"
  exit 0
fi

if [ "$fail" -ne 0 ]; then
  echo "✗ 架构门禁失败：耦合指标上升。请先重构，勿上调基线。"
  exit 1
fi
echo "✓ 架构门禁通过"
echo "=============================="