#!/bin/sh
set -eu

fatal() {
	printf '错误：%s\n' "$*" >&2
	exit 1
}

step() {
	printf '\n==> %s\n' "$*"
}

warn() {
	printf '警告：%s\n' "$*" >&2
}

usage() {
	cat <<'USAGE'
FragPanel 一键安装脚本（Linux，amd64 / arm64，需要 root 或 sudo）

用法：
  curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo sh
  sudo sh install.sh [--help]

可选环境变量（管道运行时写在 sudo 后面，如 sudo FRAGPANEL_PORT=9090 sh）：
  FRAGPANEL_VERSION=vX.Y.Z     指定 release 版本（默认 latest）
  FRAGPANEL_PORT=8080          面板端口（默认 8080）
  FRAGPANEL_OPEN_FIREWALL=1    自动添加 ufw / firewalld 规则（默认只打印端口）
  FRAGPANEL_CREATE_INSTANCE=1  装完自动创建首个实例（交互终端下会先询问，
                               非交互默认跳过；失败只警告，不影响安装结果）
  FRAGPANEL_SKIP_INSTANCE=1    明确跳过自动创建实例（优先于上面一项）
  FRAGPANEL_INSTANCE_NAME=match-1  自动创建的实例名（默认 match-1）
  FRAGPANEL_INSTANCE_DIR=/var/lib/fragpanel/instances/match-1
                               自动创建的实例目录（默认如左）
  FRAGPANEL_INSTANCE_PORT=27015   自动创建的实例游戏端口（默认 27015）
  FRAGPANEL_RCON_PASSWORD=...  实例 RCON 密码（默认随机生成并打印）
  FRAGPANEL_GSLT=...           实例的 GSLT（可选，之后也能在面板里填）
  FRAGPANEL_HTTPS=1            用 Caddy 自动配置 HTTPS（需要同时给域名）
  FRAGPANEL_DOMAIN=panel.example.com
                               HTTPS 域名，DNS 需先解析到本机

升级 / 回滚请用 deploy/upgrade.sh，见 docs/deployment.md「升级与回滚」。
USAGE
}

for arg in "$@"; do
	case "$arg" in
		-h|--help)
			usage
			exit 0
			;;
		*)
			printf '错误：未知参数：%s\n\n' "$arg" >&2
			usage >&2
			exit 1
			;;
	esac
done

if [ "$(uname -s)" != "Linux" ]; then
	fatal "此安装脚本仅支持 Linux。"
fi

case "$(uname -m)" in
	x86_64) arch=amd64 ;;
	aarch64|arm64) arch=arm64 ;;
	*) fatal "不支持的 CPU 架构：$(uname -m)（仅支持 x86_64/amd64 与 aarch64/arm64）。" ;;
esac

if [ "$(id -u)" -ne 0 ]; then
	if [ -f "$0" ] && command -v sudo >/dev/null 2>&1; then
		set --
		for var_name in FRAGPANEL_VERSION FRAGPANEL_PORT FRAGPANEL_OPEN_FIREWALL \
			FRAGPANEL_CREATE_INSTANCE FRAGPANEL_SKIP_INSTANCE \
			FRAGPANEL_INSTANCE_NAME FRAGPANEL_INSTANCE_DIR FRAGPANEL_INSTANCE_PORT \
			FRAGPANEL_RCON_PASSWORD FRAGPANEL_GSLT FRAGPANEL_HTTPS FRAGPANEL_DOMAIN; do
			eval "var_set=\${$var_name+x}"
			if [ "$var_set" = x ]; then
				eval "var_value=\$$var_name"
				set -- "$@" "$var_name=$var_value"
			fi
		done
		if sudo env "$@" sh "$0"; then
			exit 0
		fi
		fatal "sudo 提权并重新运行安装脚本失败。"
	fi
	if [ ! -f "$0" ]; then
		printf '错误：通过管道运行时需要 root。请使用：\n  curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo sh\n' >&2
		exit 1
	fi
	fatal "请以 root 运行，或使用 sudo sh install.sh。"
fi

FRAGPANEL_VERSION=${FRAGPANEL_VERSION:-latest}
case "$FRAGPANEL_VERSION" in
	[0-9]*) FRAGPANEL_VERSION=v$FRAGPANEL_VERSION ;;
esac
case "$FRAGPANEL_VERSION" in
	''|*[!A-Za-z0-9._-]*) fatal "FRAGPANEL_VERSION 格式不正确（应为 vX.Y.Z 或 latest）。" ;;
esac
FRAGPANEL_PORT=${FRAGPANEL_PORT:-8080}
FRAGPANEL_OPEN_FIREWALL=${FRAGPANEL_OPEN_FIREWALL:-0}
FRAGPANEL_CREATE_INSTANCE=${FRAGPANEL_CREATE_INSTANCE:-0}
FRAGPANEL_SKIP_INSTANCE=${FRAGPANEL_SKIP_INSTANCE:-0}
FRAGPANEL_INSTANCE_NAME=${FRAGPANEL_INSTANCE_NAME:-match-1}
FRAGPANEL_INSTANCE_DIR=${FRAGPANEL_INSTANCE_DIR:-/var/lib/fragpanel/instances/match-1}
FRAGPANEL_INSTANCE_PORT=${FRAGPANEL_INSTANCE_PORT:-27015}
FRAGPANEL_RCON_PASSWORD=${FRAGPANEL_RCON_PASSWORD:-}
FRAGPANEL_GSLT=${FRAGPANEL_GSLT:-}
FRAGPANEL_HTTPS=${FRAGPANEL_HTTPS:-0}
FRAGPANEL_DOMAIN=${FRAGPANEL_DOMAIN:-}

case "$FRAGPANEL_PORT" in
	''|*[!0-9]*) fatal "FRAGPANEL_PORT 必须是 1 到 65535 之间的数字。" ;;
esac
port_number=$(printf '%s' "$FRAGPANEL_PORT" | sed 's/^0*//')
if [ -z "$port_number" ]; then
	port_number=0
fi
if [ "${#port_number}" -gt 5 ] || [ "$port_number" -lt 1 ] || [ "$port_number" -gt 65535 ]; then
	fatal "FRAGPANEL_PORT 必须是 1 到 65535 之间的数字。"
fi
FRAGPANEL_PORT=$port_number

case "$FRAGPANEL_INSTANCE_PORT" in
	''|*[!0-9]*) fatal "FRAGPANEL_INSTANCE_PORT 必须是 1 到 65535 之间的数字。" ;;
esac
instance_port_number=$(printf '%s' "$FRAGPANEL_INSTANCE_PORT" | sed 's/^0*//')
if [ -z "$instance_port_number" ]; then
	instance_port_number=0
fi
if [ "${#instance_port_number}" -gt 5 ] || [ "$instance_port_number" -lt 1 ] || [ "$instance_port_number" -gt 65535 ]; then
	fatal "FRAGPANEL_INSTANCE_PORT 必须是 1 到 65535 之间的数字。"
fi
FRAGPANEL_INSTANCE_PORT=$instance_port_number
if [ "$FRAGPANEL_INSTANCE_PORT" -eq "$FRAGPANEL_PORT" ]; then
	fatal "FRAGPANEL_INSTANCE_PORT 不能和面板端口 FRAGPANEL_PORT 相同（都是 $FRAGPANEL_PORT）。"
fi

ss_listener_status() {
	awk -v port="$FRAGPANEL_PORT" '
		function owner(line, rest, name, found_name, other_name, position, end_position) {
			if (index(line, "users:") == 0) return "unknown"
			rest = substr(line, index(line, "users:") + 6)
			while ((position = index(rest, "\"")) > 0) {
				rest = substr(rest, position + 1)
				end_position = index(rest, "\"")
				if (end_position == 0) break
				name = substr(rest, 1, end_position - 1)
				found_name = 1
				if (name != "fragpanel") other_name = 1
				rest = substr(rest, end_position + 1)
			}
			if (!found_name) return "unknown"
			if (other_name) return "other"
			return "fragpanel"
		}
		$1 == "LISTEN" {
			local_address = $4
			sub(/^.*:/, "", local_address)
			if (local_address == port) {
				found = 1
				state = owner($0)
				if (state == "other") other = 1
				if (state == "unknown") unknown = 1
			}
		}
		END {
			if (!found) print "free"
			else if (other) print "other"
			else if (unknown) print "unknown"
			else print "fragpanel"
		}
	'
}

netstat_listener_status() {
	awk -v port="$FRAGPANEL_PORT" '
		function owner(process, rest, item, name, slash, comma, found_name, other_name) {
			if (process == "" || process == "-") return "unknown"
			rest = process
			while (length(rest) > 0) {
				comma = index(rest, ",")
				if (comma == 0) {
					item = rest
					rest = ""
				} else {
					item = substr(rest, 1, comma - 1)
					rest = substr(rest, comma + 1)
				}
				slash = index(item, "/")
				if (slash == 0) return "unknown"
				name = substr(item, slash + 1)
				sub(/^.*\//, "", name)
				found_name = 1
				if (name != "fragpanel") other_name = 1
			}
			if (!found_name) return "unknown"
			if (other_name) return "other"
			return "fragpanel"
		}
		$1 ~ /^tcp/ && $6 == "LISTEN" {
			local_address = $4
			sub(/^.*:/, "", local_address)
			if (local_address == port) {
				found = 1
				state = owner($7)
				if (state == "other") other = 1
				if (state == "unknown") unknown = 1
			}
		}
		END {
			if (!found) print "free"
			else if (other) print "other"
			else if (unknown) print "unknown"
			else print "fragpanel"
		}
	'
}

# Detect a conflicting TCP listener before installing packages or downloading a release.
listener_status=free
if command -v ss >/dev/null 2>&1; then
	if ss_output=$(ss -tlnp 2>/dev/null); then
		listener_status=$(printf '%s\n' "$ss_output" | ss_listener_status)
	elif command -v netstat >/dev/null 2>&1 && netstat_output=$(netstat -tlnp 2>/dev/null); then
		listener_status=$(printf '%s\n' "$netstat_output" | netstat_listener_status)
	fi
elif command -v netstat >/dev/null 2>&1 && netstat_output=$(netstat -tlnp 2>/dev/null); then
	listener_status=$(printf '%s\n' "$netstat_output" | netstat_listener_status)
fi

if [ "$listener_status" = other ]; then
	fatal "TCP 端口 $FRAGPANEL_PORT 已被其他进程占用。请停止占用进程，或更换端口重新安装，例如：
  curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo env FRAGPANEL_PORT=9090 sh
查看占用进程：
  sudo ss -tlnp 'sport = :$FRAGPANEL_PORT'"
elif [ "$listener_status" = unknown ]; then
	service_state=
	if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
		service_state=$(systemctl is-active fragpanel 2>/dev/null || true)
	fi
	case "$service_state" in
		inactive|failed|unknown)
			fatal "TCP 端口 $FRAGPANEL_PORT 已被占用，且无法确认占用进程是 FragPanel。请停止占用进程，或更换端口重新安装，例如：
  curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo env FRAGPANEL_PORT=9090 sh
查看占用进程：
  sudo ss -tlnp 'sport = :$FRAGPANEL_PORT'"
			;;
	esac
fi

if ! command -v curl >/dev/null 2>&1 && ! command -v wget >/dev/null 2>&1; then
	fatal "需要 curl 或 wget 才能下载 FragPanel。先装一个再重跑安装脚本，例如：
  sudo apt-get update && sudo apt-get install -y curl        # Debian / Ubuntu
  sudo dnf install -y curl                                   # Fedora / RHEL
  sudo pacman -Sy --noconfirm curl                           # Arch"
fi

# Disk preflight: the panel itself is small, but a CS2 server is ~71 GB.
# Warn early (before downloading anything) instead of failing mid-install.
disk_check_path=/var/lib
if [ ! -d "$disk_check_path" ]; then
	disk_check_path=/
fi
disk_avail_kb=$(df -Pk "$disk_check_path" 2>/dev/null | awk 'NR == 2 { print $4 }')
case "$disk_avail_kb" in
	''|*[!0-9]*) disk_avail_kb= ;;
esac
if [ -n "$disk_avail_kb" ]; then
	disk_avail_gb=$((disk_avail_kb / 1024 / 1024))
	if [ "$disk_avail_kb" -lt 1048576 ]; then
		fatal "$disk_check_path 所在分区只剩约 ${disk_avail_gb} GB，连面板都装不下。先腾空间再重跑，例如：
  df -h $disk_check_path
  sudo du -sh /var/lib/* 2>/dev/null | sort -h | tail
  sudo journalctl --vacuum-size=200M
  sudo apt-get clean        # Debian / Ubuntu，清 apt 缓存"
	elif [ "$disk_avail_kb" -lt 83886080 ]; then
		warn "$disk_check_path 所在分区只剩约 ${disk_avail_gb} GB。面板本身可以装，但 CS2 服务端约 71 GB、更新时还要临时空间，实例所在分区建议至少 80 GB 空闲。空间不够时先扩容/挂数据盘，或把实例目录建到大盘上（见 docs/deployment.md「实例目录放在别处」），再在面板里点安装 CS2。"
	fi
fi

tmp_dir=$(mktemp -d) || fatal "无法创建临时目录。"
trap 'rm -rf "$tmp_dir"' 0
trap 'exit 1' HUP INT TERM

download_file() {
	url=$1
	destination=$2
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL -o "$destination" -- "$url"
	else
		wget -q -O "$destination" "$url"
	fi
}

# --- Optional first instance + HTTPS -------------------------------------
# Both are best-effort: any failure warns and prints the manual path, but
# never fails the install itself (the panel is already up by then).

instance_created=0
https_ok=0
api_base="http://127.0.0.1:$FRAGPANEL_PORT"
cookie_jar=$tmp_dir/cookies.txt
api_body=$tmp_dir/api-response.json

# http_post_json URL JSON_BODY ; body of the response lands in $api_body,
# session cookie is kept in $cookie_jar. Returns non-zero on HTTP errors.
http_post_json() {
	if command -v curl >/dev/null 2>&1; then
		http_code=$(printf '%s' "$2" | curl -sS -o "$api_body" -w '%{http_code}' \
			--max-time 15 -H 'Content-Type: application/json' \
			-b "$cookie_jar" -c "$cookie_jar" --data-binary @- "$1") || return 1
		case "$http_code" in
			2*) return 0 ;;
			*) return 1 ;;
		esac
	else
		wget -q -T 15 --header='Content-Type: application/json' \
			--load-cookies "$cookie_jar" --save-cookies "$cookie_jar" \
			--keep-session-cookies --post-data="$2" -O "$api_body" "$1"
	fi
}

http_get_auth() {
	if command -v curl >/dev/null 2>&1; then
		http_code=$(curl -sS -o "$api_body" -w '%{http_code}' --max-time 15 \
			-b "$cookie_jar" -c "$cookie_jar" "$1") || return 1
		case "$http_code" in
			2*) return 0 ;;
			*) return 1 ;;
		esac
	else
		wget -q -T 15 --load-cookies "$cookie_jar" --save-cookies "$cookie_jar" \
			--keep-session-cookies -O "$api_body" "$1"
	fi
}

print_instance_manual_hint() {
	printf '手动创建：在面板里用快速创建向导，目录填 %s、游戏端口 %s，填好 RCON 密码和 GSLT 即可。\n' \
		"$FRAGPANEL_INSTANCE_DIR" "$FRAGPANEL_INSTANCE_PORT"
}

create_first_instance() {
	if [ "$FRAGPANEL_SKIP_INSTANCE" = 1 ]; then
		printf '\n已按 FRAGPANEL_SKIP_INSTANCE=1 跳过自动创建实例。\n'
		return 0
	fi
	want_instance=0
	if [ "$FRAGPANEL_CREATE_INSTANCE" = 1 ]; then
		want_instance=1
	elif [ "$systemd_ran" -ne 1 ] || [ "$health_ok" -ne 1 ]; then
		# Panel not up: the health failure was already reported; don't prompt.
		return 0
	elif [ -t 0 ] && [ -t 1 ]; then
		printf '\n是否现在自动创建首个实例「%s」（目录 %s，游戏端口 %s）？[y/N] ' \
			"$FRAGPANEL_INSTANCE_NAME" "$FRAGPANEL_INSTANCE_DIR" "$FRAGPANEL_INSTANCE_PORT"
		read -r instance_answer || instance_answer=
		case "$instance_answer" in
			y|Y|yes|YES) want_instance=1 ;;
		esac
	else
		printf '\n未自动创建实例（非交互运行默认跳过）。想让脚本代建，下次带 FRAGPANEL_CREATE_INSTANCE=1 重跑；或登录面板用快速创建向导建。\n'
		return 0
	fi
	if [ "$want_instance" -ne 1 ]; then
		return 0
	fi

	step "自动创建首个实例"
	if [ "$systemd_ran" -ne 1 ] || [ "$health_ok" -ne 1 ]; then
		warn "面板还没就绪，跳过自动创建实例。面板起来后可手动创建："
		print_instance_manual_hint
		return 0
	fi
	# Values go into a JSON body built by hand, so keep them to a safe set.
	case "$FRAGPANEL_INSTANCE_NAME" in
		''|*[!A-Za-z0-9\ _.-]*)
			warn "FRAGPANEL_INSTANCE_NAME 含不支持的字符（只允许字母、数字、空格、_、.、-），跳过自动创建。"
			print_instance_manual_hint
			return 0
			;;
	esac
	case "$FRAGPANEL_INSTANCE_DIR" in
		/*) ;;
		*)
			warn "FRAGPANEL_INSTANCE_DIR 必须是绝对路径，跳过自动创建。"
			print_instance_manual_hint
			return 0
			;;
	esac
	case "$FRAGPANEL_INSTANCE_DIR" in
		*[!A-Za-z0-9/._-]*)
			warn "FRAGPANEL_INSTANCE_DIR 含不支持的字符（只允许字母、数字、/、_、.、-），跳过自动创建。"
			print_instance_manual_hint
			return 0
			;;
	esac
	case "$FRAGPANEL_GSLT" in
		*[!A-Za-z0-9_-]*)
			warn "FRAGPANEL_GSLT 含不支持的字符，跳过自动创建（GSLT 之后也能在面板里填）。"
			print_instance_manual_hint
			return 0
			;;
	esac
	rcon_password=$FRAGPANEL_RCON_PASSWORD
	rcon_generated=0
	if [ -z "$rcon_password" ]; then
		rcon_password=$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom | head -c 20)
		rcon_generated=1
	fi
	case "$rcon_password" in
		''|*[!A-Za-z0-9_-]*)
			warn "RCON 密码含不支持的字符（只允许字母、数字、_、-），跳过自动创建。"
			print_instance_manual_hint
			return 0
			;;
	esac

	admin_password=$generated_password
	if [ -z "$admin_password" ] && [ -r "$env_file" ]; then
		# Re-run over an existing install: the seeded password may still be
		# the one in the env file. If it was changed in the panel, login
		# below fails and we just warn.
		admin_password=$(sed -n 's/^FRAGPANEL_PASSWORD=//p' "$env_file" | sed -n '1p')
	fi
	if [ -z "$admin_password" ]; then
		warn "拿不到 admin 密码，无法自动创建实例。"
		print_instance_manual_hint
		return 0
	fi
	case "$admin_password" in
		*[\"\\]*)
			warn "admin 密码含特殊字符，无法安全地拼登录请求，跳过自动创建。"
			print_instance_manual_hint
			return 0
			;;
	esac

	if ! http_post_json "$api_base/api/login" \
		"{\"username\":\"admin\",\"password\":\"$admin_password\"}"; then
		warn "用 admin 密码登录本地 API 失败（密码可能已在面板里改过），跳过自动创建实例，不影响面板本身。"
		print_instance_manual_hint
		return 0
	fi
	# Idempotent: never create a second "first" instance on re-runs.
	if http_get_auth "$api_base/api/instances"; then
		if grep -q '"id"' "$api_body"; then
			printf '面板里已经有实例了，不再自动创建。\n'
			http_post_json "$api_base/api/logout" '{}' || true
			return 0
		fi
	else
		warn "查询现有实例失败，为避免重复创建，跳过自动创建。"
		print_instance_manual_hint
		http_post_json "$api_base/api/logout" '{}' || true
		return 0
	fi

	quick_create_body="{\"name\":\"$FRAGPANEL_INSTANCE_NAME\",\"dir\":\"$FRAGPANEL_INSTANCE_DIR\",\"port\":$FRAGPANEL_INSTANCE_PORT,\"hostname\":\"$FRAGPANEL_INSTANCE_NAME\",\"map\":\"de_dust2\",\"maxPlayers\":10,\"rconPassword\":\"$rcon_password\",\"gslt\":\"$FRAGPANEL_GSLT\",\"gameType\":0,\"gameMode\":1,\"install\":false}"
	if http_post_json "$api_base/api/instances/quick-create" "$quick_create_body"; then
		instance_created=1
		printf '实例「%s」已创建：目录 %s，游戏端口 %s，地图 de_dust2，server.cfg 已生成。\n' \
			"$FRAGPANEL_INSTANCE_NAME" "$FRAGPANEL_INSTANCE_DIR" "$FRAGPANEL_INSTANCE_PORT"
		if [ "$rcon_generated" -eq 1 ]; then
			printf '实例 RCON 密码（随机生成，记下来）：%s\n' "$rcon_password"
		fi
		if [ -z "$FRAGPANEL_GSLT" ]; then
			printf '还没填 GSLT：到 https://steamcommunity.com/dev/managegameservers 申请（App ID 730）后在实例配置里填上并重启实例，否则服务器不进浏览器列表、只能 IP 直连。\n'
		fi
		printf '下一步：登录面板 → SteamCMD 页面一键安装 SteamCMD → 打开实例点「更新/安装」下载 CS2（约 71 GB）→ 启动实例。\n'
	else
		warn "自动创建实例失败，面板本身不受影响。接口返回："
		head -c 500 "$api_body" >&2 2>/dev/null || true
		printf '\n' >&2
		print_instance_manual_hint
	fi
	http_post_json "$api_base/api/logout" '{}' || true
	return 0
}

print_caddy_snippet() {
	printf '把下面这段加进你的 Caddyfile（或 /etc/caddy/conf.d/ 下的 .caddy 文件），再 caddy validate 并 reload：\n'
	printf '  %s {\n      reverse_proxy 127.0.0.1:%s\n  }\n' "${FRAGPANEL_DOMAIN:-panel.example.com}" "$FRAGPANEL_PORT"
}

setup_https() {
	if [ "$FRAGPANEL_HTTPS" != 1 ]; then
		if [ -n "$FRAGPANEL_DOMAIN" ]; then
			printf '\n检测到 FRAGPANEL_DOMAIN 但没设 FRAGPANEL_HTTPS=1，未配置 HTTPS。想让脚本自动配 Caddy+证书，重跑时两个都带上。\n'
		fi
		return 0
	fi
	step "配置 HTTPS（Caddy）"
	if [ -z "$FRAGPANEL_DOMAIN" ]; then
		warn "设了 FRAGPANEL_HTTPS=1 但没给 FRAGPANEL_DOMAIN，不强行安装 Caddy。自动证书需要一个解析到本机的域名：先把域名 A 记录指向本机 IP，再重跑：
  curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo FRAGPANEL_HTTPS=1 FRAGPANEL_DOMAIN=panel.example.com sh
没有域名时只能用自签证书（浏览器会报警），Caddy 里写 tls internal 即可，片段示例："
		printf '  :443 {\n      tls internal\n      reverse_proxy 127.0.0.1:%s\n  }\n' "$FRAGPANEL_PORT"
		printf '手动反代（Nginx/Caddy）和证书说明见 docs/deployment.md「HTTPS 与反向代理」。\n'
		return 0
	fi
	if ! printf '%s' "$FRAGPANEL_DOMAIN" | grep -Eq '^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)+$'; then
		warn "FRAGPANEL_DOMAIN「$FRAGPANEL_DOMAIN」不像合法域名，跳过 HTTPS 配置。改对后带 FRAGPANEL_HTTPS=1 重跑即可，面板本身不受影响。"
		return 0
	fi
	if [ "$systemd_ran" -eq 1 ] && [ "$health_ok" -ne 1 ]; then
		warn "面板还没就绪，跳过 HTTPS 配置。面板起来后带 FRAGPANEL_HTTPS=1 FRAGPANEL_DOMAIN=$FRAGPANEL_DOMAIN 重跑即可。"
		return 0
	fi

	if ! command -v caddy >/dev/null 2>&1; then
		printf '未检测到 Caddy，尝试安装…\n'
		caddy_installed=0
		if command -v apt-get >/dev/null 2>&1; then
			DEBIAN_FRONTEND=noninteractive
			export DEBIAN_FRONTEND
			if apt-get update && apt-get install -y caddy; then
				caddy_installed=1
			fi
		elif command -v dnf >/dev/null 2>&1; then
			if dnf install -y caddy; then
				caddy_installed=1
			fi
		elif command -v pacman >/dev/null 2>&1; then
			if pacman -Sy --noconfirm caddy; then
				caddy_installed=1
			fi
		fi
		if [ "$caddy_installed" -ne 1 ] || ! command -v caddy >/dev/null 2>&1; then
			warn "Caddy 自动安装失败（发行版仓库可能没有 caddy 包），跳过 HTTPS，面板本身不受影响。按 https://caddyserver.com/docs/install 手动装好 Caddy 后，"
			print_caddy_snippet
			return 0
		fi
		printf 'Caddy 已安装。\n'
	fi

	caddyfile=/etc/caddy/Caddyfile
	caddy_conf_dir=/etc/caddy/conf.d
	caddy_fragment=$caddy_conf_dir/fragpanel.caddy
	# Never clobber an existing site for this domain: if the domain already
	# appears anywhere except our own fragment, hand the snippet to the user.
	domain_elsewhere=0
	if [ -f "$caddyfile" ] && grep -Fq "$FRAGPANEL_DOMAIN" "$caddyfile"; then
		domain_elsewhere=1
	fi
	if [ -d "$caddy_conf_dir" ]; then
		for conf_file in "$caddy_conf_dir"/*.caddy; do
			[ -f "$conf_file" ] || continue
			[ "$conf_file" = "$caddy_fragment" ] && continue
			if grep -Fq "$FRAGPANEL_DOMAIN" "$conf_file"; then
				domain_elsewhere=1
			fi
		done
	fi
	if [ "$domain_elsewhere" -eq 1 ]; then
		warn "现有 Caddy 配置里已经有 $FRAGPANEL_DOMAIN，为不动你的配置，跳过自动写入。确认它反代到面板端口即可；需要时参考："
		print_caddy_snippet
		return 0
	fi

	if ! install -d -o root -g root -m 0755 /etc/caddy "$caddy_conf_dir"; then
		warn "创建 /etc/caddy 目录失败，跳过 HTTPS 配置。"
		print_caddy_snippet
		return 0
	fi
	caddyfile_backup=
	if [ -f "$caddyfile" ]; then
		if ! grep -Eq '^[[:space:]]*import[[:space:]]+/etc/caddy/conf\.d/' "$caddyfile"; then
			caddyfile_backup=$caddyfile.bak-fragpanel-$(date +%Y%m%d%H%M%S)
			if ! cp -p "$caddyfile" "$caddyfile_backup"; then
				warn "备份现有 Caddyfile 失败，为不动你的配置，跳过 HTTPS 自动配置。"
				print_caddy_snippet
				return 0
			fi
			if ! printf '\n# Added by FragPanel installer: load site fragments.\nimport /etc/caddy/conf.d/*.caddy\n' >> "$caddyfile"; then
				warn "往 Caddyfile 追加 import 失败，已保留备份 $caddyfile_backup，跳过 HTTPS 自动配置。"
				print_caddy_snippet
				return 0
			fi
			printf '已备份原 Caddyfile 到 %s，并追加 conf.d 的 import 行（原有站点不动）。\n' "$caddyfile_backup"
		fi
	else
		if ! printf '# Managed by the FragPanel installer.\nimport /etc/caddy/conf.d/*.caddy\n' > "$caddyfile"; then
			warn "创建 Caddyfile 失败，跳过 HTTPS 配置。"
			print_caddy_snippet
			return 0
		fi
	fi
	if ! cat > "$caddy_fragment" <<EOF
# FragPanel panel reverse proxy. Managed by the FragPanel installer;
# re-running install.sh with FRAGPANEL_HTTPS=1 rewrites this file.
$FRAGPANEL_DOMAIN {
	reverse_proxy 127.0.0.1:$FRAGPANEL_PORT
}
EOF
	then
		warn "写入 $caddy_fragment 失败，跳过 HTTPS 配置。"
		print_caddy_snippet
		return 0
	fi
	if ! caddy validate --config "$caddyfile" --adapter caddyfile >/dev/null 2>&1; then
		warn "Caddy 配置校验没通过，已撤销本次改动，跳过 HTTPS（面板本身不受影响）。手动排查：caddy validate --config $caddyfile --adapter caddyfile"
		rm -f "$caddy_fragment"
		if [ -n "$caddyfile_backup" ]; then
			cp -p "$caddyfile_backup" "$caddyfile" || true
		fi
		print_caddy_snippet
		return 0
	fi
	printf 'Caddy 配置已写入 %s 并通过校验。\n' "$caddy_fragment"
	if grep -Eq '^[[:space:]]*:80[[:space:]]*\{' "$caddyfile"; then
		warn "现有 Caddyfile 里还有发行版默认的 :80 站点，它可能挡住证书的 HTTP 验证和 http→https 跳转。证书签不下来时，把 $caddyfile 里默认的 :80 区块删掉（备份已留）再 systemctl reload caddy。"
	fi

	if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
		if systemctl is-active --quiet caddy; then
			caddy_reloaded=0
			if systemctl reload caddy 2>/dev/null || systemctl restart caddy; then
				caddy_reloaded=1
			fi
		elif systemctl enable --now caddy; then
			caddy_reloaded=1
		else
			caddy_reloaded=0
		fi
		if [ "$caddy_reloaded" -ne 1 ]; then
			warn "Caddy 服务启动/重载失败，HTTPS 还没生效（面板本身不受影响）。排查：
  systemctl status caddy
  journalctl -u caddy -n 100 --no-pager
常见原因：80/443 被别的程序占用（ss -tlnp | grep -E ':80|:443'）、域名还没解析到本机、防火墙/安全组没放行 80/443。"
			return 0
		fi
	else
		printf '当前没有可用的 systemd，请手动启动 Caddy：caddy run --config %s --adapter caddyfile\n' "$caddyfile"
	fi
	https_ok=1
	printf 'HTTPS 已配置：https://%s（Caddy 会自动向 Let'\''s Encrypt 申请证书，前提是域名已解析到本机且 80/443 对公网开放；首次访问可能要等几秒签发）。\n' "$FRAGPANEL_DOMAIN"
	printf '证书签发失败时看：journalctl -u caddy -n 100 --no-pager（多半是 DNS 没生效或 80/443 没放行）。\n'
	return 0
}

if [ "$arch" = amd64 ]; then
	step "安装 SteamCMD 所需的 32 位运行库与 CounterStrikeSharp 所需的 libicu"
	if command -v apt-get >/dev/null 2>&1; then
		DEBIAN_FRONTEND=noninteractive
		export DEBIAN_FRONTEND
		apt_ok=1
		if command -v dpkg >/dev/null 2>&1 && ! dpkg --add-architecture i386; then
			apt_ok=0
		fi
		if [ "$apt_ok" -eq 1 ] && apt-get update && apt-get install -y lib32gcc-s1 lib32stdc++6 libicu-dev; then
			printf '32 位运行库与 libicu 已安装。\n'
		else
			warn "32 位运行库安装失败，面板会继续装，但 SteamCMD/CS2 在装好之前跑不起来（清单页也会提示）。常见原因是 apt 源不可用或被锁，修好后手动装：
  sudo dpkg --add-architecture i386
  sudo apt-get update
  sudo apt-get install -y lib32gcc-s1 lib32stdc++6 libicu-dev
装完不用重装面板，直接在面板里重试安装 SteamCMD 即可。"
		fi
	elif command -v dnf >/dev/null 2>&1; then
		if dnf install -y glibc.i686 libstdc++.i686 libicu; then
			printf '32 位运行库与 libicu 已安装。\n'
		else
			warn "32 位运行库安装失败，面板会继续装，但 SteamCMD/CS2 在装好之前跑不起来（清单页也会提示）。修好 dnf 源后手动装：
  sudo dnf install -y glibc.i686 libstdc++.i686 libicu
装完不用重装面板，直接在面板里重试安装 SteamCMD 即可。"
		fi
	elif command -v pacman >/dev/null 2>&1; then
		if [ -r /etc/pacman.conf ] && grep -Eq '^[[:space:]]*\[multilib\][[:space:]]*$' /etc/pacman.conf; then
			if pacman -Sy --noconfirm lib32-gcc-libs icu; then
				printf '32 位运行库与 libicu 已安装。\n'
			else
				warn "32 位运行库安装失败，面板会继续装，但 SteamCMD/CS2 在装好之前跑不起来（清单页也会提示）。修好 pacman 源后手动装：
  sudo pacman -Sy --noconfirm lib32-gcc-libs icu
装完不用重装面板，直接在面板里重试安装 SteamCMD 即可。"
			fi
		else
			# icu is in extra (no multilib needed); install it so
			# CounterStrikeSharp works even before multilib is enabled.
			if pacman -Sy --noconfirm icu; then
				printf 'libicu（icu）已安装。\n'
			else
				warn "libicu（icu）安装失败，CounterStrikeSharp 插件框架将无法加载；修好 pacman 源后手动装：sudo pacman -Sy --noconfirm icu"
			fi
			printf '未启用 Arch multilib，32 位运行库先跳过（面板会继续装）。请编辑 /etc/pacman.conf，取消 [multilib] 区块两行的注释后运行：\n  sudo pacman -Sy --noconfirm lib32-gcc-libs\n装完不用重装面板，直接在面板里重试安装 SteamCMD 即可。\n'
		fi
	else
		warn "未识别到 apt-get、dnf 或 pacman，32 位运行库与 libicu 先跳过（面板会继续装）。请按发行版手动安装 32 位 gcc/stdc++ 运行库（SteamCMD 需要 /lib/ld-linux.so.2）和 libicu（CounterStrikeSharp 的 .NET 依赖，Debian/Ubuntu 包名 libicu-dev），装完在面板里重试安装 SteamCMD；清单页会一直提示到装好为止。"
	fi
else
	step "跳过 32 位运行库安装"
	printf '当前为 arm64；SteamCMD 和 CS2 服务端是 x86 程序，运行它们需要系统的 x86 兼容能力。\n'
fi

step "查找 FragPanel Linux/$arch release"
if [ "$FRAGPANEL_VERSION" = latest ]; then
	api_url=https://api.github.com/repos/zakonet/FragPanel/releases/latest
else
	api_url="https://api.github.com/repos/zakonet/FragPanel/releases/tags/$FRAGPANEL_VERSION"
fi
api_json=$tmp_dir/release.json
if ! download_file "$api_url" "$api_json"; then
	fatal "无法获取 release 信息（版本：$FRAGPANEL_VERSION，地址：$api_url）。按顺序排查：
  1. 网络/DNS：curl -I https://api.github.com  看能不能通；国内机器连不上 GitHub 时先配好代理或换网络再重跑。
  2. 版本号：FRAGPANEL_VERSION 写错或该版本还没发布时也会这样，改回不填（装最新版）或到 https://github.com/zakonet/FragPanel/releases 核对版本号。
  3. GitHub API 限流（403）：等几分钟再重跑。
也可以从源码构建：git clone https://github.com/zakonet/FragPanel.git && cd FragPanel/web && npm install && npm run build && cd .. && go build -o fragpanel ./cmd/fragpanel"
fi

archive_url=$(sed -n "/\"name\"[[:space:]]*:[[:space:]]*\"fragpanel-.*-linux-${arch}\\.tar\\.gz\"/,/\"browser_download_url\"/ { /\"browser_download_url\"[[:space:]]*:/ { s/.*\"browser_download_url\"[[:space:]]*:[[:space:]]*\"\\([^\"]*\\)\".*/\\1/p; q; } }" "$api_json")
if [ -z "$archive_url" ]; then
	fatal "release 中没有 fragpanel-<版本>-linux-$arch.tar.gz 资产。可从源码构建：git clone https://github.com/zakonet/FragPanel.git && cd FragPanel/web && npm install && npm run build && cd .. && go build -o fragpanel ./cmd/fragpanel；也可以等待正式 release。"
fi
archive_name=${archive_url##*/}
archive_path=$tmp_dir/$archive_name
if ! download_file "$archive_url" "$archive_path"; then
	fatal "下载 FragPanel release 资产失败：$archive_name（$archive_url）。多半是网络中断或连不上 GitHub，先测连通性再重跑安装脚本（重跑是幂等的）：
  curl -I https://github.com
  curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo sh"
fi

checksums_url=$(sed -n '/"name"[[:space:]]*:[[:space:]]*"checksums\.txt"/,/"browser_download_url"/ { /"browser_download_url"[[:space:]]*:/ { s/.*"browser_download_url"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p; q; } }' "$api_json")
if [ -n "$checksums_url" ]; then
	step "校验 release SHA-256"
	checksums_path=$tmp_dir/checksums.txt
	if ! download_file "$checksums_url" "$checksums_path"; then
		fatal "checksums.txt 下载失败，无法校验 release，已停止（不会装未校验的二进制）。先确认网络能通 GitHub，再重跑安装脚本：
  curl -I https://github.com
  curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo sh"
	fi
	if command -v sha256sum >/dev/null 2>&1; then
		checksum_entry=$tmp_dir/checksum-entry
		awk -v archive="$archive_name" '$2 == archive { print; found = 1; exit } END { if (!found) exit 1 }' "$checksums_path" > "$checksum_entry" || fatal "checksums.txt 中没有 $archive_name 对应的校验值。"
		if ! (cd "$tmp_dir" && sha256sum -c checksum-entry); then
			fatal "FragPanel release SHA-256 校验失败，已停止安装（不会装校验不过的二进制）。通常是下载损坏或被中间代理改过：换网络/关掉可疑代理后重跑安装脚本重新下载；反复失败就到 https://github.com/zakonet/FragPanel/releases 手动下载并核对 checksums.txt，不要跳过校验强行安装。"
		fi
	else
		warn "系统没有 sha256sum，跳过 release 校验。"
	fi
else
	warn "release 没有 checksums.txt 资产，跳过 SHA-256 校验。"
fi

step "安装 FragPanel 二进制"
extract_dir=$tmp_dir/extracted
mkdir -p "$extract_dir"
if ! tar -xzf "$archive_path" -C "$extract_dir"; then
	fatal "release 归档解包失败（$archive_name）。先看磁盘：df -h /tmp /usr/local；空间够还失败多半是下载损坏，重跑安装脚本重新下载。"
fi
binary_path=$(find "$extract_dir" -type f -name fragpanel -print | sed -n '1p')
if [ -z "$binary_path" ]; then
	fatal "release 归档中没有 fragpanel 二进制。"
fi
install -m 0755 "$binary_path" /usr/local/bin/fragpanel || fatal "安装 FragPanel 二进制失败。"

step "创建系统用户和数据目录"
if ! id fragpanel >/dev/null 2>&1; then
	if command -v useradd >/dev/null 2>&1; then
		nologin=/usr/sbin/nologin
		if [ ! -x "$nologin" ]; then
			nologin=/sbin/nologin
		fi
		useradd --system --home-dir /var/lib/fragpanel --no-create-home --shell "$nologin" fragpanel || fatal "创建 fragpanel 系统用户失败。"
	elif command -v adduser >/dev/null 2>&1; then
		adduser -S -D -H -h /var/lib/fragpanel -s /sbin/nologin fragpanel || fatal "创建 fragpanel 系统用户失败。"
	else
		fatal "系统没有 useradd 或 adduser，无法创建 fragpanel 用户。"
	fi
fi
fragpanel_group=$(id -gn fragpanel) || fatal "无法确定 fragpanel 用户的主组。"
install -d -o fragpanel -g "$fragpanel_group" -m 0750 /var/lib/fragpanel || fatal "创建数据目录或设置属主失败。"
install -d -o root -g root -m 0755 /etc/fragpanel || fatal "创建 /etc/fragpanel 目录失败。"

generated_password=
env_file=/etc/fragpanel/fragpanel.env
if [ -e "$env_file" ]; then
	printf '沿用现有 /etc/fragpanel/fragpanel.env 配置，不覆盖或显示其中内容。\n'
else
	generated_password=$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom | head -c 24)
	if [ "${#generated_password}" -ne 24 ]; then
		fatal "无法生成初始密码。"
	fi
	umask 077
	if ! printf 'FRAGPANEL_PASSWORD=%s\n' "$generated_password" > "$env_file"; then
		fatal "写入初始密码配置失败。"
	fi
	chmod 600 "$env_file" || fatal "设置初始密码文件权限失败。"
	chmod 755 /etc/fragpanel || fatal "设置配置目录权限失败。"
fi

step "配置 systemd 服务"
install -d -o root -g root -m 0755 /etc/systemd/system || fatal "创建 systemd 配置目录失败。"
unit_path=/etc/systemd/system/fragpanel.service
# Keep this embedded unit in sync with deploy/fragpanel.service.
if ! cat > "$unit_path" <<EOF
[Unit]
Description=FragPanel CS2 server management panel
# Ordering only: do not pull in network-online.target, whose wait-online
# service can block startup for ~120s on hosts where it never completes.
After=network.target

[Service]
Type=simple
User=fragpanel
Group=$fragpanel_group
StateDirectory=fragpanel
StateDirectoryMode=0750
Environment=FRAGPANEL_ADDR=:$FRAGPANEL_PORT
Environment=FRAGPANEL_DATA=/var/lib/fragpanel
EnvironmentFile=-/etc/fragpanel/fragpanel.env
ExecStart=/usr/local/bin/fragpanel
Restart=on-failure
RestartSec=5s
NoNewPrivileges=true
PrivateTmp=true
# StateDirectory remains writable under ProtectSystem so instance files and server binaries can be managed there.
ProtectSystem=strict
ProtectHome=true

[Install]
WantedBy=multi-user.target
EOF
then
	fatal "写入 systemd unit 失败。"
fi
chmod 0644 "$unit_path" || fatal "设置 systemd unit 权限失败。"
systemd_ran=0
health_ok=1
if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
	systemd_ran=1
	if ! systemctl daemon-reload; then
		fatal "systemd daemon-reload 失败。"
	fi
	if systemctl is-active --quiet fragpanel; then
		if ! systemctl enable fragpanel; then
			fatal "启用 fragpanel 服务失败。"
		fi
		if ! systemctl restart fragpanel; then
			printf '查看失败原因：journalctl -u fragpanel -n 100 --no-pager\n' >&2
			fatal "重启 fragpanel 服务失败。"
		fi
	else
		if ! systemctl enable --now fragpanel; then
			printf '查看失败原因：journalctl -u fragpanel -n 100 --no-pager\n' >&2
			fatal "启用并启动 fragpanel 服务失败。"
		fi
	fi
	printf 'FragPanel systemd 服务已启用并启动。\n'
	health_ok=0
	health_timeout=30
	health_url="http://127.0.0.1:$FRAGPANEL_PORT/healthz"
	health_deadline=$(($(date +%s) + health_timeout))
	while [ "$(date +%s)" -lt "$health_deadline" ]; do
		if command -v curl >/dev/null 2>&1; then
			if curl -fsS -o /dev/null --max-time 1 "$health_url"; then
				health_ok=1
				break
			fi
		elif wget -q -T 1 -O /dev/null "$health_url"; then
			health_ok=1
			break
		fi
		if [ "$(date +%s)" -ge "$health_deadline" ]; then
			break
		fi
		sleep 1
	done
	if [ "$health_ok" -eq 1 ]; then
		printf 'FragPanel 已就绪，面板地址：http://127.0.0.1:%s/\n' "$FRAGPANEL_PORT"
	else
		warn "FragPanel 在 ${health_timeout} 秒内未通过健康检查（$health_url）。先看日志定位，再修：
  journalctl -u fragpanel -n 100 --no-pager
  systemctl status fragpanel
常见原因：端口 $FRAGPANEL_PORT 被别的程序占了（ss -tlnp 'sport = :$FRAGPANEL_PORT'，换端口重跑：FRAGPANEL_PORT=9090）、/var/lib/fragpanel 属主不对（应为 fragpanel：sudo chown -R fragpanel /var/lib/fragpanel）、磁盘满了（df -h）。修好后 sudo systemctl restart fragpanel，再 curl $health_url 验证。"
	fi
else
	printf "当前没有可用的 systemd，请手动启动：\n  sudo sh -c 'set -a; . /etc/fragpanel/fragpanel.env; set +a; sudo -u fragpanel env FRAGPANEL_PASSWORD=\"\$FRAGPANEL_PASSWORD\" FRAGPANEL_DATA=/var/lib/fragpanel FRAGPANEL_ADDR=:%s /usr/local/bin/fragpanel'\n" "$FRAGPANEL_PORT"
fi

create_first_instance
setup_https

step "检查防火墙端口"
https_ports=0
if [ "$FRAGPANEL_HTTPS" = 1 ]; then
	https_ports=1
fi
if [ "$https_ports" -eq 1 ]; then
	printf '需要开放：%s/tcp（FragPanel 面板）、%s/tcp 和 %s/udp（CS2 游戏端口；实例使用其它端口时请相应调整）、80/tcp 和 443/tcp（Caddy HTTPS 与证书签发；443/udp 为 HTTP/3，可选）。\n' "$FRAGPANEL_PORT" "$FRAGPANEL_INSTANCE_PORT" "$FRAGPANEL_INSTANCE_PORT"
	printf '走 HTTPS 后面板端口 %s 可以只对本机开放（Caddy 从 127.0.0.1 反代），公网只留 80/443 和游戏端口更稳妥。\n' "$FRAGPANEL_PORT"
else
	printf '需要开放：%s/tcp（FragPanel 面板）、%s/tcp 和 %s/udp（CS2 游戏端口；实例使用其它端口时请相应调整）。\n' "$FRAGPANEL_PORT" "$FRAGPANEL_INSTANCE_PORT" "$FRAGPANEL_INSTANCE_PORT"
fi
firewall_tool=
if command -v firewall-cmd >/dev/null 2>&1 && firewall-cmd --state >/dev/null 2>&1; then
	firewall_tool=firewalld
elif command -v ufw >/dev/null 2>&1; then
	firewall_tool=ufw
elif command -v firewall-cmd >/dev/null 2>&1; then
	firewall_tool=firewalld
fi
if [ "$firewall_tool" = ufw ]; then
	printf 'UFW 命令：ufw allow %s/tcp；ufw allow %s/tcp；ufw allow %s/udp' "$FRAGPANEL_PORT" "$FRAGPANEL_INSTANCE_PORT" "$FRAGPANEL_INSTANCE_PORT"
	if [ "$https_ports" -eq 1 ]; then
		printf '；ufw allow 80/tcp；ufw allow 443/tcp'
	fi
	printf '\n'
	if [ "$FRAGPANEL_OPEN_FIREWALL" = 1 ]; then
		firewall_ok=1
		ufw allow "$FRAGPANEL_PORT/tcp" || firewall_ok=0
		ufw allow "$FRAGPANEL_INSTANCE_PORT/tcp" || firewall_ok=0
		ufw allow "$FRAGPANEL_INSTANCE_PORT/udp" || firewall_ok=0
		if [ "$https_ports" -eq 1 ]; then
			ufw allow 80/tcp || firewall_ok=0
			ufw allow 443/tcp || firewall_ok=0
		fi
		if [ "$firewall_ok" -eq 1 ]; then
			printf 'UFW 规则已添加。\n'
		else
			warn "添加 UFW 规则失败，请手动执行上面列出的命令（ufw status 看现有规则）。"
		fi
	fi
elif [ "$firewall_tool" = firewalld ]; then
	printf 'firewalld 命令：firewall-cmd --permanent --add-port=%s/tcp；firewall-cmd --permanent --add-port=%s/tcp；firewall-cmd --permanent --add-port=%s/udp' "$FRAGPANEL_PORT" "$FRAGPANEL_INSTANCE_PORT" "$FRAGPANEL_INSTANCE_PORT"
	if [ "$https_ports" -eq 1 ]; then
		printf '；firewall-cmd --permanent --add-port=80/tcp；firewall-cmd --permanent --add-port=443/tcp'
	fi
	printf '；firewall-cmd --reload\n'
	if [ "$FRAGPANEL_OPEN_FIREWALL" = 1 ]; then
		firewall_ok=1
		firewall-cmd --permanent --add-port="$FRAGPANEL_PORT/tcp" || firewall_ok=0
		firewall-cmd --permanent --add-port="$FRAGPANEL_INSTANCE_PORT/tcp" || firewall_ok=0
		firewall-cmd --permanent --add-port="$FRAGPANEL_INSTANCE_PORT/udp" || firewall_ok=0
		if [ "$https_ports" -eq 1 ]; then
			firewall-cmd --permanent --add-port=80/tcp || firewall_ok=0
			firewall-cmd --permanent --add-port=443/tcp || firewall_ok=0
		fi
		firewall-cmd --reload || firewall_ok=0
		if [ "$firewall_ok" -eq 1 ]; then
			printf 'firewalld 规则已添加。\n'
		else
			warn "添加 firewalld 规则失败，请手动执行上面列出的命令（firewall-cmd --list-ports 看现有规则）。"
		fi
	fi
else
	printf '未检测到 ufw 或 firewalld，请在主机防火墙中添加上述端口规则。\n'
fi
printf '云服务器还需在云厂商安全组中放行相应端口。\n'

if [ "$systemd_ran" -eq 1 ] && [ "$health_ok" -eq 0 ]; then
	step "安装未完成：FragPanel 面板尚未就绪"
else
	step "安装完成"
fi
host_ip=
if command -v hostname >/dev/null 2>&1; then
	host_ip=$(hostname -I 2>/dev/null | awk 'NR == 1 { print $1 }')
fi
if [ -z "$host_ip" ] && command -v ip >/dev/null 2>&1; then
	host_ip=$(ip route get 1.1.1.1 2>/dev/null | sed -n 's/.* src \([^ ]*\).*/\1/p' | sed -n '1p')
fi
if [ -z "$host_ip" ]; then
	host_ip='<本机IP>'
fi
printf '访问地址：http://%s:%s\n' "$host_ip" "$FRAGPANEL_PORT"
if [ "$https_ok" -eq 1 ]; then
	printf 'HTTPS 地址：https://%s\n' "$FRAGPANEL_DOMAIN"
fi
if [ "$instance_created" -eq 1 ]; then
	printf '首个实例「%s」已创建（%s，端口 %s）。下一步：登录面板装 SteamCMD，再对实例点「更新/安装」下载 CS2。\n' "$FRAGPANEL_INSTANCE_NAME" "$FRAGPANEL_INSTANCE_DIR" "$FRAGPANEL_INSTANCE_PORT"
fi
printf '用户名：admin\n'
if [ -n "$generated_password" ]; then
	printf '初始密码：%s\n' "$generated_password"
fi
if [ "$systemd_ran" -eq 1 ] && [ "$health_ok" -eq 0 ]; then
	if [ -z "$generated_password" ]; then
		printf '请从现有配置文件读取初始密码：%s\n' "$env_file"
	fi
	printf '安装未完成：FragPanel 在健康检查超时前未就绪。按顺序排查：\n  journalctl -u fragpanel -n 100 --no-pager\n  systemctl status fragpanel\n  ss -tlnp 'sport = :%s'   # 面板端口是否被占\n  df -h /var/lib/fragpanel        # 磁盘是否满了\n修好后 sudo systemctl restart fragpanel，再 curl http://127.0.0.1:%s/healthz 验证；也可以直接重跑安装脚本（幂等，已有密码和数据不动）。\n' "$FRAGPANEL_PORT" "$FRAGPANEL_PORT"
	printf '常用命令：\n  systemctl status fragpanel\n  systemctl restart fragpanel\n  journalctl -u fragpanel -f\n'
	exit 1
fi
printf '常用命令：\n  systemctl status fragpanel\n  systemctl restart fragpanel\n  journalctl -u fragpanel -f\n'
