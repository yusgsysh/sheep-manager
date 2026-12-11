#!/usr/bin/env bash
# One-command installer for Sheep Manager using Podman Quadlet.
#
# Rootless (default):
#   ./deploy/install.sh
#
# System-wide:
#   sudo ./deploy/install.sh --root
#
# Run ./deploy/install.sh --help for all options.
set -euo pipefail

NAME=sheep-manager
IMAGE=${SHEEP_IMAGE:-ghcr.io/yusgsysh/sheep-manager:latest}
PORT=8080
MODE=rootless
DATA_DIR=
UNINSTALL=0
SCRIPT_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
TEMPLATE=$SCRIPT_DIR/../.env.example

bold() { [[ -t 1 ]] && printf '\033[1m%s\033[0m\n' "$*" || printf '%s\n' "$*"; }
log() { printf '  %s\n' "$*"; }
warn() { printf '警告: %s\n' "$*" >&2; }
die() { printf '错误: %s\n' "$*" >&2; exit 1; }

usage() {
	cat <<'EOF'
用法: deploy/install.sh [选项]

一键把 Sheep Manager 安装为 Podman Quadlet 服务（默认当前用户，无需 root）。

选项:
  --root               系统级安装（/etc/containers/systemd，需 root 或 sudo）
  --port PORT          宿主机端口，默认 8080
  --image IMAGE        容器镜像，默认 ghcr.io/yusgsysh/sheep-manager:latest
  --data-dir DIR       配置目录，默认 ~/sheep-manager（root 模式为 /etc/sheep-manager）
  --uninstall          停止并移除服务，保留数据卷和 .env
  -h, --help           显示本帮助

示例:
  ./deploy/install.sh
  ./deploy/install.sh --port 9000
  sudo ./deploy/install.sh --root

说明:
  - 首次运行会从 .env.example 生成 .env，并自动生成 AUTH_TOKEN_SECRET。
  - 管理员账号在首次打开页面时设置。
  - 重复运行会更新单元文件并重启服务，不会覆盖已有的 .env。
EOF
}

while (($#)); do
	case $1 in
	--root) MODE=root; shift ;;
	--port)
		PORT=${2:?--port 需要参数}
		shift 2
		;;
	--image)
		IMAGE=${2:?--image 需要参数}
		shift 2
		;;
	--data-dir)
		DATA_DIR=${2:?--data-dir 需要参数}
		shift 2
		;;
	--uninstall) UNINSTALL=1; shift ;;
	-h | --help)
		usage
		exit 0
		;;
	*) die "未知选项: $1（使用 --help 查看用法）" ;;
	esac
done

[[ $PORT =~ ^[0-9]+$ ]] && ((PORT > 0 && PORT < 65536)) || die "端口无效: $PORT"

if [[ $MODE == root ]]; then
	CONF_DIR=/etc/containers/systemd
	: "${DATA_DIR:=/etc/sheep-manager}"
	SYSTEMCTL=(systemctl)
	JOURNAL=(journalctl -u "$NAME")
	SYSTEMCTL_HINT='systemctl'
	JOURNAL_HINT='journalctl'
else
	((EUID != 0)) || die "无 root 模式下请不要用 root 运行；系统级安装请加 --root"
	CONF_DIR=${XDG_CONFIG_HOME:-$HOME/.config}/containers/systemd
	: "${DATA_DIR:=$HOME/sheep-manager}"
	SYSTEMCTL=(systemctl --user)
	JOURNAL=(journalctl --user -u "$NAME")
	SYSTEMCTL_HINT='systemctl --user'
	JOURNAL_HINT='journalctl --user'
fi

[[ $DATA_DIR == /* ]] || DATA_DIR=$PWD/$DATA_DIR
ENV_FILE=$DATA_DIR/.env
UNIT_FILE=$CONF_DIR/$NAME.container
VOLUME=$NAME-data

[[ $DATA_DIR != *" "* ]] || die "路径不能包含空格: $DATA_DIR"

# Run a command as root only in --root mode; rootless units run as the current user.
as_root() {
	if [[ $MODE == root ]] && ((EUID != 0)); then
		sudo "$@"
	else
		"$@"
	fi
}

# --- uninstall ---------------------------------------------------------------
if ((UNINSTALL)); then
	bold "停止并移除 Sheep Manager"
	as_root "${SYSTEMCTL[@]}" stop "$NAME" 2>/dev/null || true
	as_root rm -f "$UNIT_FILE"
	as_root "${SYSTEMCTL[@]}" daemon-reload
	log "已移除单元文件: $UNIT_FILE"
	log "已保留配置: $ENV_FILE"
	log "已保留数据卷: $VOLUME"
	if [[ $MODE == root ]] && ((EUID != 0)); then
		log "如需删除数据: sudo podman volume rm $VOLUME"
	else
		log "如需删除数据: podman volume rm $VOLUME"
	fi
	exit 0
fi

# --- prerequisites -----------------------------------------------------------
command -v podman >/dev/null || die "未找到 podman，请先安装: https://podman.io/docs/installation"
command -v systemctl >/dev/null || die "未找到 systemctl（需要 systemd）"
[[ $MODE == root ]] || "${SYSTEMCTL[@]}" show-environment >/dev/null 2>&1 ||
	die "当前没有 systemd 用户会话，可在登录会话中运行，或使用 sudo ./deploy/install.sh --root"

podman_version=$(podman --version | awk '{print $3}')
major=${podman_version%%.*}
minor=${podman_version#*.}
minor=${minor%%.*}
if ((${major:-0} < 4 || (${major:-0} == 4 && ${minor:-0} < 5))); then
	die "需要 Podman >= 4.5（Quadlet 健康检查），当前为 $podman_version"
fi

[[ -f $SCRIPT_DIR/sheep-manager.container ]] || die "缺少单元模板: $SCRIPT_DIR/sheep-manager.container"

if [[ $MODE == root ]] && ((EUID != 0)); then
	sudo -v || die "需要 sudo 权限进行系统级安装"
fi

workdir=$(mktemp -d)
trap 'rm -rf "$workdir"' EXIT

rand_secret() {
	if command -v openssl >/dev/null; then
		openssl rand -base64 48 | tr -d '\n'
	else
		head -c 48 /dev/urandom | base64 | tr -d '\n'
	fi
}

set_kv() { # set_kv FILE KEY VALUE
	local file=$1 key=$2 value=$3
	if grep -q "^$key=" "$file"; then
		sed -i "s|^$key=.*|$key=$value|" "$file"
	else
		printf '%s=%s\n' "$key" "$value" >>"$file"
	fi
}

env_has() { # env_has PATTERN
	as_root grep -q "$1" "$ENV_FILE" 2>/dev/null
}

env_value() { # env_value KEY — read a value without exposing the rest of the file
	as_root sed -n "s/^$1=//p" "$ENV_FILE" 2>/dev/null | head -n1
}

# --- configuration -----------------------------------------------------------
if [[ ! -f $ENV_FILE ]]; then
	bold "生成配置文件 $ENV_FILE"
	[[ -f $TEMPLATE ]] || die "缺少 .env.example: $TEMPLATE"

	cp "$TEMPLATE" "$workdir/env"
	set_kv "$workdir/env" AUTH_TOKEN_SECRET "$(rand_secret)"
	set_kv "$workdir/env" ADMIN_PASSWORD ""
	as_root install -D -m 600 "$workdir/env" "$ENV_FILE"
	log "已生成 AUTH_TOKEN_SECRET；管理员账号请在首次打开页面时设置"
else
	bold "沿用已有配置 $ENV_FILE"
	as_root chmod 600 "$ENV_FILE"
	if env_has '^ADMIN_PASSWORD=replace-with-a-strong-password'; then
		warn "ADMIN_PASSWORD 仍是旧示例值，容易被人猜到。若尚未创建管理员，请清空它以使用初始化页面；否则请改成强密码并重启服务"
	fi
fi

# Fail fast instead of waiting for the container to crash on a bad secret.
secret=$(env_value AUTH_TOKEN_SECRET || true)
if ((${#secret} < 32)); then
	die "AUTH_TOKEN_SECRET 缺失或不足 32 个字符，请修改 $ENV_FILE 后重新运行（生成: openssl rand -base64 48）"
fi
if [[ -f $TEMPLATE ]]; then
	example_secret=$(sed -n 's/^AUTH_TOKEN_SECRET=//p' "$TEMPLATE" | head -n1)
	if [[ -n $example_secret && $secret == "$example_secret" ]]; then
		warn "AUTH_TOKEN_SECRET 仍是 .env.example 中的公开示例值，建议替换为: openssl rand -base64 48"
	fi
fi
admin_password=$(env_value ADMIN_PASSWORD || true)
if [[ -n $admin_password ]] && ((${#admin_password} < 8)); then
	die "ADMIN_PASSWORD 至少需要 8 个字符，请修改 $ENV_FILE 后重新运行（或清空以使用初始化页面）"
fi

# --- install unit ------------------------------------------------------------
bold "拉取镜像 $IMAGE"
as_root podman pull "$IMAGE"

bold "安装 Quadlet 单元 $UNIT_FILE"
sed -e "s|^EnvironmentFile=.*|EnvironmentFile=$ENV_FILE|" \
	-e "s|^PublishPort=.*|PublishPort=$PORT:8080|" \
	-e "s|^Image=.*|Image=$IMAGE|" \
	"$SCRIPT_DIR/sheep-manager.container" >"$workdir/unit"
as_root install -D -m 644 "$workdir/unit" "$UNIT_FILE"

bold "启动服务"
as_root "${SYSTEMCTL[@]}" daemon-reload
as_root "${SYSTEMCTL[@]}" restart "$NAME"

# Keep the user service running after logout / at boot (rootless only).
if [[ $MODE == rootless ]]; then
	linger=$(loginctl show-user "$USER" -p Linger --value 2>/dev/null || true)
	if [[ $linger != yes ]] && command -v sudo >/dev/null; then
		if sudo -n loginctl enable-linger "$USER" 2>/dev/null; then
			log "已启用 linger，注销后仍然运行"
		else
			warn "未启用 linger；开机自启需要执行: sudo loginctl enable-linger $USER"
		fi
	fi
fi

# --- health check ------------------------------------------------------------
http_ok() {
	if command -v curl >/dev/null; then
		curl -fsS --max-time 2 "$1" >/dev/null 2>&1
	elif command -v wget >/dev/null; then
		wget -qO- --timeout=2 "$1" >/dev/null 2>&1
	else
		return 1
	fi
}

url=http://127.0.0.1:$PORT/healthz
healthy=0
if command -v curl >/dev/null || command -v wget >/dev/null; then
	for _ in {1..60}; do
		if http_ok "$url"; then
			healthy=1
			break
		fi
		# Keep waiting while the unit starts or auto-restarts; give up on failed.
		if "${SYSTEMCTL[@]}" is-failed --quiet "$NAME"; then
			break
		fi
		sleep 2
	done
	if ((!healthy)); then
		printf '\n' >&2
		warn "服务未在预期时间内通过健康检查，最近日志："
		"${JOURNAL[@]}" -n 50 --no-pager >&2 || true
		die "启动失败，可运行 '$SYSTEMCTL_HINT status $NAME' 进一步排查"
	fi
else
	warn "未找到 curl/wget，跳过健康检查"
fi

# --- first-run status --------------------------------------------------------
setup_known=0
setup_required=0
if ((healthy)); then
	response=
	if command -v curl >/dev/null; then
		response=$(curl -fsS --max-time 2 "http://127.0.0.1:$PORT/api/v1/auth/setup" 2>/dev/null || true)
	elif command -v wget >/dev/null; then
		response=$(wget -qO- --timeout=2 "http://127.0.0.1:$PORT/api/v1/auth/setup" 2>/dev/null || true)
	fi
	if [[ -n $response ]]; then
		setup_known=1
		response=${response//[[:space:]]/}
		if [[ $response == *'"required":true'* ]]; then
			setup_required=1
		fi
	fi
fi

# --- summary -----------------------------------------------------------------
host_ip=$(hostname -I 2>/dev/null | awk '{print $1}' || true)
host_ip=${host_ip:-<服务器地址>}

printf '\n'
bold "Sheep Manager 已启动"
if ((healthy)); then log "健康检查: OK"; fi
log "访问地址: http://$host_ip:$PORT"
log "单元文件: $UNIT_FILE"
log "配置文件: $ENV_FILE"
log "数据卷:   $VOLUME"
if ((setup_known)); then
	if ((setup_required)); then
		log "管理员:   尚未初始化，打开页面完成创建"
	else
		log "管理员:   已初始化"
	fi
else
	log "管理员:   首次打开页面时设置"
fi
printf '\n'
log "常用命令:"
log "  $SYSTEMCTL_HINT status $NAME"
log "  $JOURNAL_HINT -u $NAME -f"
log "  自动更新: $SYSTEMCTL_HINT enable --now podman-auto-update.timer"
if [[ $MODE == root ]]; then
	log "  卸载:     sudo $SCRIPT_DIR/install.sh --uninstall --root"
else
	log "  卸载:     $SCRIPT_DIR/install.sh --uninstall"
fi
if [[ $MODE == rootless ]]; then
	log "对外访问记得在防火墙放行 TCP $PORT"
fi
