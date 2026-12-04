#!/bin/sh
# 开发模式 entrypoint — 用 air 热重载
# 根据 SERVICE 生成容器内部的 Air 配置，避免启动时改写源码目录中的配置。

set -eu

# 从 SERVICE 环境变量获取目录名（与 services/<name>/ 一致）
SVC="${SERVICE:?请设置 SERVICE，选择需要运行的后端服务}"
CMD_DIR="${CMD_DIR:-$SVC}"
AIR_DIR="/tmp/mybilibili-air"
AIR_FILE="${AIR_DIR}/${SVC}.toml"
TMP_DIR="tmp-${SVC}"

if [ -d "/app/services/${SVC}" ]; then
  SOURCE_DIR="services/${SVC}"
elif [ -d "/app/external/${SVC}" ]; then
  SOURCE_DIR="external/${SVC}"
else
  echo "未知服务目录: ${SVC}" >&2
  exit 1
fi

# 确保目录存在
mkdir -p "/app/${TMP_DIR}" "${AIR_DIR}"

# 动态生成专属 .air.toml
cat > "${AIR_FILE}" << EOF
root = "."
tmp_dir = "${TMP_DIR}"

[build]
  bin = "./${TMP_DIR}/main"
  cmd = "PLACEHOLDER_CMD"
  delay = 1000
  exclude_dir = ["tmp", "tmp-core", "tmp-search", "tmp-messaging", "tmp-live", "tmp-ai", "tmp-studio", "tmp-work", "tmp-bili-proxy", "vendor", "node_modules", "old", "web", "mobile", "scripts", "deploy", "docs", "sql", ".git", "proto"]
  exclude_regex = ["_test.go$"]
  include_dir = ["${SOURCE_DIR}", "shared/pkg"]
  include_ext = ["go", "mod", "sum", "toml", "yaml", "yml"]
  kill_delay = "0s"
  send_interrupt = false
  stop_on_error = true

[color]
  build = "yellow"
  main = "magenta"
  runner = "green"
  watcher = "cyan"

[log]
  time = false

[misc]
  clean_on_exit = true

[screen]
  clear_on_rebuild = false
EOF

# 用 sed 替换 cmd 中的占位符。
sed -i "s|PLACEHOLDER_CMD|cd ${SOURCE_DIR} \&\& go build -buildvcs=false -o ../../${TMP_DIR}/main ./cmd/${CMD_DIR}|" "${AIR_FILE}"

echo "▶ Starting air for ${SERVICE} (cmd: ${CMD_DIR}, config: ${AIR_FILE})"
exec air -c "${AIR_FILE}"
