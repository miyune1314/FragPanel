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
		if [ "${FRAGPANEL_VERSION+x}" = x ]; then
			set -- "$@" "FRAGPANEL_VERSION=$FRAGPANEL_VERSION"
		fi
		if [ "${FRAGPANEL_PORT+x}" = x ]; then
			set -- "$@" "FRAGPANEL_PORT=$FRAGPANEL_PORT"
		fi
		if [ "${FRAGPANEL_OPEN_FIREWALL+x}" = x ]; then
			set -- "$@" "FRAGPANEL_OPEN_FIREWALL=$FRAGPANEL_OPEN_FIREWALL"
		fi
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
	fatal "需要 curl 或 wget 才能下载 FragPanel。"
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

if [ "$arch" = amd64 ]; then
	step "安装 SteamCMD 所需的 32 位运行库"
	if command -v apt-get >/dev/null 2>&1; then
		DEBIAN_FRONTEND=noninteractive
		export DEBIAN_FRONTEND
		apt_ok=1
		if command -v dpkg >/dev/null 2>&1 && ! dpkg --add-architecture i386; then
			apt_ok=0
		fi
		if [ "$apt_ok" -eq 1 ] && apt-get update && apt-get install -y lib32gcc-s1 lib32stdc++6; then
			printf '32 位运行库已安装。\n'
		else
			warn "32 位运行库安装失败；FragPanel 会在清单页继续提示。"
		fi
	elif command -v dnf >/dev/null 2>&1; then
		if dnf install -y glibc.i686 libstdc++.i686; then
			printf '32 位运行库已安装。\n'
		else
			warn "32 位运行库安装失败；FragPanel 会在清单页继续提示。"
		fi
	elif command -v pacman >/dev/null 2>&1; then
		if [ -r /etc/pacman.conf ] && grep -Eq '^[[:space:]]*\[multilib\][[:space:]]*$' /etc/pacman.conf; then
			if pacman -Sy --noconfirm lib32-gcc-libs; then
				printf '32 位运行库已安装。\n'
			else
				warn "32 位运行库安装失败；FragPanel 会在清单页继续提示。"
			fi
		else
			printf '未启用 Arch multilib。请编辑 /etc/pacman.conf，启用 [multilib] 区块后运行 sudo pacman -Sy --noconfirm lib32-gcc-libs。\n'
		fi
	else
		warn "未识别到 apt-get、dnf 或 pacman；请手动安装 32 位运行库。"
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
	fatal "无法获取 release（版本：$FRAGPANEL_VERSION）。请确认该版本已发布且存在 Linux/$arch 资产。可从源码构建：git clone https://github.com/zakonet/FragPanel.git && cd FragPanel/web && npm install && npm run build && cd .. && go build -o fragpanel ./cmd/fragpanel；也可以等待正式 release。"
fi

archive_url=$(sed -n "/\"name\"[[:space:]]*:[[:space:]]*\"fragpanel-.*-linux-${arch}\\.tar\\.gz\"/,/\"browser_download_url\"/ { /\"browser_download_url\"[[:space:]]*:/ { s/.*\"browser_download_url\"[[:space:]]*:[[:space:]]*\"\\([^\"]*\\)\".*/\\1/p; q; } }" "$api_json")
if [ -z "$archive_url" ]; then
	fatal "release 中没有 fragpanel-<版本>-linux-$arch.tar.gz 资产。可从源码构建：git clone https://github.com/zakonet/FragPanel.git && cd FragPanel/web && npm install && npm run build && cd .. && go build -o fragpanel ./cmd/fragpanel；也可以等待正式 release。"
fi
archive_name=${archive_url##*/}
archive_path=$tmp_dir/$archive_name
if ! download_file "$archive_url" "$archive_path"; then
	fatal "下载 FragPanel release 资产失败：$archive_name。"
fi

checksums_url=$(sed -n '/"name"[[:space:]]*:[[:space:]]*"checksums\.txt"/,/"browser_download_url"/ { /"browser_download_url"[[:space:]]*:/ { s/.*"browser_download_url"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p; q; } }' "$api_json")
if [ -n "$checksums_url" ]; then
	step "校验 release SHA-256"
	checksums_path=$tmp_dir/checksums.txt
	if ! download_file "$checksums_url" "$checksums_path"; then
		fatal "checksums.txt 下载失败，无法校验 release。"
	fi
	if command -v sha256sum >/dev/null 2>&1; then
		checksum_entry=$tmp_dir/checksum-entry
		awk -v archive="$archive_name" '$2 == archive { print; found = 1; exit } END { if (!found) exit 1 }' "$checksums_path" > "$checksum_entry" || fatal "checksums.txt 中没有 $archive_name 对应的校验值。"
		if ! (cd "$tmp_dir" && sha256sum -c checksum-entry); then
			fatal "FragPanel release 校验失败，已停止安装。"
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
	fatal "release 归档解包失败。"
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
After=network-online.target
Wants=network-online.target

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
		warn "FragPanel 在 ${health_timeout} 秒内未通过健康检查（$health_url），请查看：journalctl -u fragpanel -n 100 --no-pager。"
	fi
else
	printf "当前没有可用的 systemd，请手动启动：\n  sudo sh -c 'set -a; . /etc/fragpanel/fragpanel.env; set +a; sudo -u fragpanel env FRAGPANEL_PASSWORD=\"\$FRAGPANEL_PASSWORD\" FRAGPANEL_DATA=/var/lib/fragpanel FRAGPANEL_ADDR=:%s /usr/local/bin/fragpanel'\n" "$FRAGPANEL_PORT"
fi

step "检查防火墙端口"
printf '需要开放：%s/tcp（FragPanel 面板）、27015/tcp 和 27015/udp（CS2 默认游戏端口；实例使用其它端口时请相应调整）。\n' "$FRAGPANEL_PORT"
firewall_tool=
if command -v firewall-cmd >/dev/null 2>&1 && firewall-cmd --state >/dev/null 2>&1; then
	firewall_tool=firewalld
elif command -v ufw >/dev/null 2>&1; then
	firewall_tool=ufw
elif command -v firewall-cmd >/dev/null 2>&1; then
	firewall_tool=firewalld
fi
if [ "$firewall_tool" = ufw ]; then
	printf 'UFW 命令：ufw allow %s/tcp；ufw allow 27015/tcp；ufw allow 27015/udp\n' "$FRAGPANEL_PORT"
	if [ "$FRAGPANEL_OPEN_FIREWALL" = 1 ]; then
		if ufw allow "$FRAGPANEL_PORT/tcp" && ufw allow 27015/tcp && ufw allow 27015/udp; then
			printf 'UFW 规则已添加。\n'
		else
			warn "添加 UFW 规则失败，请手动执行上面列出的命令。"
		fi
	fi
elif [ "$firewall_tool" = firewalld ]; then
	printf 'firewalld 命令：firewall-cmd --permanent --add-port=%s/tcp；firewall-cmd --permanent --add-port=27015/tcp；firewall-cmd --permanent --add-port=27015/udp；firewall-cmd --reload\n' "$FRAGPANEL_PORT"
	if [ "$FRAGPANEL_OPEN_FIREWALL" = 1 ]; then
		if firewall-cmd --permanent --add-port="$FRAGPANEL_PORT/tcp" && firewall-cmd --permanent --add-port=27015/tcp && firewall-cmd --permanent --add-port=27015/udp && firewall-cmd --reload; then
			printf 'firewalld 规则已添加。\n'
		else
			warn "添加 firewalld 规则失败，请手动执行上面列出的命令。"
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
printf '用户名：admin\n'
if [ -n "$generated_password" ]; then
	printf '初始密码：%s\n' "$generated_password"
fi
if [ "$systemd_ran" -eq 1 ] && [ "$health_ok" -eq 0 ]; then
	if [ -z "$generated_password" ]; then
		printf '请从现有配置文件读取初始密码：%s\n' "$env_file"
	fi
	printf '安装未完成：FragPanel 在健康检查超时前未就绪，请检查服务日志：\n  journalctl -u fragpanel -n 100 --no-pager\n'
	printf '常用命令：\n  systemctl status fragpanel\n  systemctl restart fragpanel\n  journalctl -u fragpanel -f\n'
	exit 1
fi
printf '常用命令：\n  systemctl status fragpanel\n  systemctl restart fragpanel\n  journalctl -u fragpanel -f\n'
