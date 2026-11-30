#!/usr/bin/env bash
# 配置规范化门禁：服务启动配置必须走 config.String/Int/Bool，禁止裸 os.Getenv。
# 业务代码里的 os.Getenv（如按动态 key 读）暂不限制，仅管 cmd/*/main.go。
set -uo pipefail
cd "$(dirname "$0")/.."

n=$(grep -rn 'os.Getenv' services/*/cmd/ 2>/dev/null | grep -v _test | wc -l | tr -d ' ')
echo "=============================="
echo " 配置规范化门禁"
echo "  cmd 裸 os.Getenv: $n ≤ 0"
if [ "$n" -gt 0 ]; then
  echo "✗ 启动配置请改用 mybilibili/pkg/config"
  grep -rn 'os.Getenv' services/*/cmd/ 2>/dev/null | grep -v _test || true
  exit 1
fi
echo "✓ 配置规范化门禁通过"
echo "=============================="
