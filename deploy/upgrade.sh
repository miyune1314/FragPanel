#!/bin/sh
# FragPanel upgrade / rollback.
#
# Upgrade: download a release, verify checksums.txt, back up the current
# binary as fragpanel.bak-<old-version> next to it, swap in the new one,
# restart the systemd service and health-check it. If the health check
# fails, the old binary is restored and restarted automatically.
#
# Rollback: restore the newest fragpanel.bak-* backup (the binary being
# replaced is kept as fragpanel.pre-rollback), restart and health-check.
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
FragPanel 升级 / 回滚脚本（Linux，需要 root 或 sudo）

用法：
  sudo sh upgrade.sh [--version vX.Y.Z]   升级到最新版（或指定版本）
  sudo sh upgrade.sh --rollback [备份文件] 回滚到最近一次备份
                                          （或指定的 fragpanel.bak-* 文件）
  sudo sh upgrade.sh --list-backups       列出已有备份
  sudo sh upgrade.sh --help

也可以直接从仓库跑最新版：
  curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/deploy/upgrade.sh | sudo sh
  curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/deploy/upgrade.sh | sudo sh -s -- --rollback

环境变量：
  FRAGPANEL_VERSION=vX.Y.Z   指定目标版本（默认 latest，--version 优先）
  FRAGPANEL_BIN=/usr/local/bin/fragpanel
                             面板二进制路径（默认如左，手动部署时改这里）
  FRAGPANEL_PORT=8080        健康检查端口（默认从 systemd unit 的
                             FRAGPANEL_ADDR 里读，读不到用 8080）
  FRAGPANEL_SKIP_RESTART=1   不调 systemctl（手动部署/测试时用，
                             换完二进制请自己重启面板）
  FRAGPANEL_HEALTH_TIMEOUT=30  健康检查等待秒数（默认 30）

升级流程：下载 release → 校验 checksums.txt → 备份当前二进制为
fragpanel.bak-<旧版本> → 替换 → systemctl restart fragpanel →
轮询 /healthz。健康检查不过会自动回滚旧二进制并重启。
数据目录和密码文件全程不动。备份最多保留最近 3 份。
USAGE
}

mode=upgrade
rollback_file=
cli_version=
while [ $# -gt 0 ]; do
	case "$1" in
		-h|--help)
			usage
			exit 0
			;;
		--rollback)
			mode=rollback
			if [ $# -ge 2 ]; then
				case "$2" in
					-*) ;;
					*)
						rollback_file=$2
						shift
						;;
				esac
			fi
			;;
		--list-backups)
			mode=list
			;;
		--version)
			[ $# -ge 2 ] || fatal "--version 后面要跟版本号，例如 --version v0.2.0。"
			cli_version=$2
			shift
			;;
		--version=*)
			cli_version=${1#--version=}
			;;
		*)
			printf '错误：未知参数：%s\n\n' "$1" >&2
			usage >&2
			exit 1
			;;
	esac
	shift
done

if [ "$(uname -s)" != "Linux" ]; then
	fatal "此脚本仅支持 Linux。"
fi
case "$(uname -m)" in
	x86_64) arch=amd64 ;;
	aarch64|arm64) arch=arm64 ;;
	*) fatal "不支持的 CPU 架构：$(uname -m)（仅支持 x86_64/amd64 与 aarch64/arm64）。" ;;
esac

FRAGPANEL_BIN=${FRAGPANEL_BIN:-/usr/local/bin/fragpanel}
FRAGPANEL_SKIP_RESTART=${FRAGPANEL_SKIP_RESTART:-0}
bin_dir=$(dirname "$FRAGPANEL_BIN")

# Root is needed to replace the binary and restart the service. When the
# binary lives somewhere writable and restart is skipped (manual installs,
# tests), running unprivileged is fine.
needs_root=1
if [ "$FRAGPANEL_SKIP_RESTART" = 1 ] && [ -w "$bin_dir" ]; then
	needs_root=0
fi
if [ "$(id -u)" -ne 0 ] && [ "$needs_root" -eq 1 ]; then
	if [ -f "$0" ] && command -v sudo >/dev/null 2>&1; then
		set --
		for var_name in FRAGPANEL_VERSION FRAGPANEL_BIN FRAGPANEL_PORT FRAGPANEL_SKIP_RESTART FRAGPANEL_HEALTH_TIMEOUT; do
			eval "var_set=\${$var_name+x}"
			if [ "$var_set" = x ]; then
				eval "var_value=\$$var_name"
				set -- "$@" "$var_name=$var_value"
			fi
		done
		sudo_status=0
		case "$mode" in
			rollback)
				if [ -n "$rollback_file" ]; then
					sudo env "$@" sh "$0" --rollback "$rollback_file" || sudo_status=$?
				else
					sudo env "$@" sh "$0" --rollback || sudo_status=$?
				fi
				;;
			list)
				sudo env "$@" sh "$0" --list-backups || sudo_status=$?
				;;
			upgrade)
				if [ -n "$cli_version" ]; then
					sudo env "$@" sh "$0" --version "$cli_version" || sudo_status=$?
				else
					sudo env "$@" sh "$0" || sudo_status=$?
				fi
				;;
		esac
		if [ "$sudo_status" -eq 0 ]; then
			exit 0
		fi
		fatal "sudo 提权并重新运行升级脚本失败。"
	fi
	if [ ! -f "$0" ]; then
		printf '错误：通过管道运行时需要 root。请使用：\n  curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/deploy/upgrade.sh | sudo sh\n' >&2
		exit 1
	fi
	fatal "请以 root 运行，或使用 sudo sh upgrade.sh。"
fi

# Health-check port: explicit env wins, else read FRAGPANEL_ADDR from the
# installed unit, else 8080.
if [ -z "${FRAGPANEL_PORT:-}" ]; then
	FRAGPANEL_PORT=8080
	if [ -r /etc/systemd/system/fragpanel.service ]; then
		unit_port=$(sed -n 's/.*FRAGPANEL_ADDR=.*:\([0-9][0-9]*\).*/\1/p' /etc/systemd/system/fragpanel.service | sed -n '1p')
		case "$unit_port" in
			''|*[!0-9]*) ;;
			*) FRAGPANEL_PORT=$unit_port ;;
		esac
	fi
fi
case "$FRAGPANEL_PORT" in
	''|*[!0-9]*) fatal "FRAGPANEL_PORT 必须是数字。" ;;
esac
health_url="http://127.0.0.1:$FRAGPANEL_PORT/healthz"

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

# Echo the running panel version from /healthz, or "unknown".
current_version() {
	health_body=$tmp_dir/health.json
	if command -v curl >/dev/null 2>&1; then
		curl -fsS --max-time 3 -o "$health_body" "$health_url" 2>/dev/null || return 0
	elif command -v wget >/dev/null 2>&1; then
		wget -q -T 3 -O "$health_body" "$health_url" 2>/dev/null || return 0
	else
		return 0
	fi
	sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$health_body" | sed -n '1p'
}

restart_service() {
	if [ "$FRAGPANEL_SKIP_RESTART" = 1 ]; then
		printf '已按 FRAGPANEL_SKIP_RESTART=1 跳过 systemctl，请手动重启面板。\n'
		return 0
	fi
	if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
		systemctl restart fragpanel
	else
		warn "没有可用的 systemd，无法自动重启，请手动重启面板进程。"
		return 1
	fi
}

# Poll /healthz for up to 30s. Skipped (treated as ok) when restart was
# skipped, since the old process is still serving.
wait_healthy() {
	if [ "$FRAGPANEL_SKIP_RESTART" = 1 ]; then
		return 0
	fi
	health_deadline=$(($(date +%s) + ${FRAGPANEL_HEALTH_TIMEOUT:-30}))
	while [ "$(date +%s)" -lt "$health_deadline" ]; do
		if command -v curl >/dev/null 2>&1; then
			if curl -fsS -o /dev/null --max-time 1 "$health_url" 2>/dev/null; then
				return 0
			fi
		elif wget -q -T 1 -O /dev/null "$health_url" 2>/dev/null; then
			return 0
		fi
		if [ "$(date +%s)" -ge "$health_deadline" ]; then
			break
		fi
		sleep 1
	done
	return 1
}

# Atomically replace $FRAGPANEL_BIN with file $1 (same-directory rename).
swap_binary() {
	swap_tmp=$bin_dir/.fragpanel.new.$$
	if ! install -m 0755 "$1" "$swap_tmp"; then
		rm -f "$swap_tmp"
		return 1
	fi
	if ! mv -f "$swap_tmp" "$FRAGPANEL_BIN"; then
		rm -f "$swap_tmp"
		return 1
	fi
	return 0
}

list_backups() {
	found=0
	for backup in "$bin_dir"/fragpanel.bak-*; do
		[ -f "$backup" ] || continue
		found=1
		ls -l "$backup"
	done
	if [ "$found" -eq 0 ]; then
		printf '%s 下没有 fragpanel.bak-* 备份。\n' "$bin_dir"
	fi
}

newest_backup() {
	# shellcheck disable=SC2012
	ls -t "$bin_dir"/fragpanel.bak-* 2>/dev/null | sed -n '1p'
}

prune_backups() {
	# Keep the newest 3 backups.
	backup_count=0
	# shellcheck disable=SC2012
	ls -t "$bin_dir"/fragpanel.bak-* 2>/dev/null | while IFS= read -r old_backup; do
		backup_count=$((backup_count + 1))
		if [ "$backup_count" -gt 3 ]; then
			rm -f "$old_backup"
		fi
	done
}

if [ "$mode" = list ]; then
	list_backups
	exit 0
fi

if [ ! -f "$FRAGPANEL_BIN" ]; then
	fatal "找不到现有面板二进制：$FRAGPANEL_BIN。还没装过的话先跑一键安装：
  curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo sh
手动部署在别处时用 FRAGPANEL_BIN=/path/to/fragpanel 指定。"
fi

if [ "$mode" = rollback ]; then
	step "回滚 FragPanel"
	if [ -z "$rollback_file" ]; then
		rollback_file=$(newest_backup)
		if [ -z "$rollback_file" ]; then
			fatal "$bin_dir 下没有 fragpanel.bak-* 备份，无从回滚。先 --list-backups 确认；实在没有就用 FRAGPANEL_VERSION 指定旧版本重跑 install.sh（数据和密码不动）。"
		fi
	fi
	if [ ! -f "$rollback_file" ]; then
		fatal "备份文件不存在：$rollback_file。用 --list-backups 看有哪些。"
	fi
	printf '回滚目标：%s\n' "$rollback_file"
	pre_rollback=$bin_dir/fragpanel.pre-rollback
	if ! cp -p "$FRAGPANEL_BIN" "$pre_rollback"; then
		fatal "备份当前二进制到 $pre_rollback 失败，未做任何改动。先看磁盘：df -h $bin_dir"
	fi
	if ! swap_binary "$rollback_file"; then
		fatal "替换二进制失败，当前版本未动。检查 $bin_dir 的写权限和磁盘空间（df -h $bin_dir）。"
	fi
	if ! restart_service; then
		warn "二进制已回滚但服务重启失败，手动处理：systemctl restart fragpanel；日志：journalctl -u fragpanel -n 100 --no-pager。"
		exit 1
	fi
	if wait_healthy; then
		rolled_version=$(current_version)
		printf '回滚完成，面板已就绪%s。被换下的版本保留在 %s，想换回去：sudo sh upgrade.sh --rollback %s\n' \
			"${rolled_version:+（版本 $rolled_version）}" "$pre_rollback" "$pre_rollback"
		exit 0
	fi
	warn "回滚后健康检查仍未通过（$health_url），恢复回滚前的二进制再试一次。"
	if swap_binary "$pre_rollback" && restart_service && wait_healthy; then
		fatal "备份版本也起不来，已恢复回滚前的二进制且面板就绪。先看日志定位：journalctl -u fragpanel -n 100 --no-pager"
	fi
	fatal "回滚和恢复都没通过健康检查，面板可能没在运行。立刻看日志：journalctl -u fragpanel -n 100 --no-pager；确认端口：ss -tlnp 'sport = :$FRAGPANEL_PORT'；二进制备份都在 $bin_dir 下（fragpanel.bak-* / fragpanel.pre-rollback）。"
fi

# --- Upgrade --------------------------------------------------------------
FRAGPANEL_VERSION=${cli_version:-${FRAGPANEL_VERSION:-latest}}
case "$FRAGPANEL_VERSION" in
	[0-9]*) FRAGPANEL_VERSION=v$FRAGPANEL_VERSION ;;
esac
case "$FRAGPANEL_VERSION" in
	''|*[!A-Za-z0-9._-]*) fatal "版本号格式不正确（应为 vX.Y.Z 或 latest）：$FRAGPANEL_VERSION" ;;
esac

if ! command -v curl >/dev/null 2>&1 && ! command -v wget >/dev/null 2>&1; then
	fatal "需要 curl 或 wget 才能下载 release。先装一个：sudo apt-get install -y curl（Debian/Ubuntu）/ sudo dnf install -y curl（Fedora/RHEL）/ sudo pacman -Sy curl（Arch）。"
fi

old_version=$(current_version)
if [ -z "$old_version" ]; then
	old_version=unknown-$(date +%Y%m%d%H%M%S)
	warn "从 $health_url 读不到当前版本（面板没在运行？），备份名将用 $old_version。升级本身照常进行。"
fi
step "升级 FragPanel（当前 $old_version → $FRAGPANEL_VERSION）"

if [ "$FRAGPANEL_VERSION" = latest ]; then
	api_url=https://api.github.com/repos/zakonet/FragPanel/releases/latest
else
	api_url="https://api.github.com/repos/zakonet/FragPanel/releases/tags/$FRAGPANEL_VERSION"
fi
api_json=$tmp_dir/release.json
if ! download_file "$api_url" "$api_json"; then
	fatal "无法获取 release 信息（版本：$FRAGPANEL_VERSION，地址：$api_url），当前版本未动。排查：curl -I https://api.github.com 看网络/DNS；版本号到 https://github.com/zakonet/FragPanel/releases 核对；403 多半是 GitHub API 限流，等几分钟再试。"
fi
archive_url=$(sed -n "/\"name\"[[:space:]]*:[[:space:]]*\"fragpanel-.*-linux-${arch}\\.tar\\.gz\"/,/\"browser_download_url\"/ { /\"browser_download_url\"[[:space:]]*:/ { s/.*\"browser_download_url\"[[:space:]]*:[[:space:]]*\"\\([^\"]*\\)\".*/\\1/p; q; } }" "$api_json")
if [ -z "$archive_url" ]; then
	fatal "release 中没有 fragpanel-<版本>-linux-$arch.tar.gz 资产，当前版本未动。到 https://github.com/zakonet/FragPanel/releases 确认该版本已发布且含 Linux/$arch 资产。"
fi
archive_name=${archive_url##*/}
archive_path=$tmp_dir/$archive_name
if ! download_file "$archive_url" "$archive_path"; then
	fatal "下载 release 资产失败：$archive_name，当前版本未动。先测网络（curl -I https://github.com）再重跑升级脚本。"
fi

checksums_url=$(sed -n '/"name"[[:space:]]*:[[:space:]]*"checksums\.txt"/,/"browser_download_url"/ { /"browser_download_url"[[:space:]]*:/ { s/.*"browser_download_url"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p; q; } }' "$api_json")
if [ -n "$checksums_url" ]; then
	step "校验 release SHA-256"
	checksums_path=$tmp_dir/checksums.txt
	if ! download_file "$checksums_url" "$checksums_path"; then
		fatal "checksums.txt 下载失败，无法校验，当前版本未动。确认网络后重跑升级脚本。"
	fi
	if command -v sha256sum >/dev/null 2>&1; then
		checksum_entry=$tmp_dir/checksum-entry
		awk -v archive="$archive_name" '$2 == archive { print; found = 1; exit } END { if (!found) exit 1 }' "$checksums_path" > "$checksum_entry" || fatal "checksums.txt 中没有 $archive_name 对应的校验值，当前版本未动。"
		if ! (cd "$tmp_dir" && sha256sum -c checksum-entry); then
			fatal "release SHA-256 校验失败，当前版本未动。换网络/关掉可疑代理后重跑重新下载，不要跳过校验强行升级。"
		fi
	else
		warn "系统没有 sha256sum，跳过 release 校验。"
	fi
else
	warn "release 没有 checksums.txt 资产，跳过 SHA-256 校验。"
fi

extract_dir=$tmp_dir/extracted
mkdir -p "$extract_dir"
if ! tar -xzf "$archive_path" -C "$extract_dir"; then
	fatal "release 归档解包失败，当前版本未动。先看磁盘：df -h /tmp；空间够还失败就重跑重新下载。"
fi
new_binary=$(find "$extract_dir" -type f -name fragpanel -print | sed -n '1p')
if [ -z "$new_binary" ]; then
	fatal "release 归档中没有 fragpanel 二进制，当前版本未动。"
fi

backup_file=$bin_dir/fragpanel.bak-$old_version
if [ -e "$backup_file" ]; then
	backup_file=$bin_dir/fragpanel.bak-$old_version-$(date +%Y%m%d%H%M%S)
fi
step "备份当前二进制到 $backup_file"
if ! cp -p "$FRAGPANEL_BIN" "$backup_file"; then
	fatal "备份当前二进制失败，未做任何改动。先看磁盘和权限：df -h $bin_dir；ls -ld $bin_dir"
fi

step "替换二进制并重启服务"
if ! swap_binary "$new_binary"; then
	fatal "替换二进制失败（备份在 $backup_file）。检查 $bin_dir 写权限和磁盘后重试，或手动恢复：sudo install -m 0755 $backup_file $FRAGPANEL_BIN && sudo systemctl restart fragpanel"
fi
upgrade_failed=0
if ! restart_service; then
	upgrade_failed=1
	warn "新版本服务重启失败，准备自动回滚。"
elif ! wait_healthy; then
	upgrade_failed=1
	warn "新版本在 ${FRAGPANEL_HEALTH_TIMEOUT:-30} 秒内未通过健康检查（$health_url），准备自动回滚。日志：journalctl -u fragpanel -n 100 --no-pager"
fi

if [ "$upgrade_failed" -eq 1 ]; then
	step "自动回滚到 $old_version"
	if swap_binary "$backup_file" && restart_service && wait_healthy; then
		fatal "升级失败，已自动回滚到 $old_version 且面板就绪。看新版本为什么起不来：journalctl -u fragpanel -n 100 --no-pager；修好后重跑升级即可。"
	fi
	fatal "升级失败且自动回滚后仍未通过健康检查，面板可能没在运行。立刻看日志：journalctl -u fragpanel -n 100 --no-pager；手动恢复：sudo install -m 0755 $backup_file $FRAGPANEL_BIN && sudo systemctl restart fragpanel"
fi

prune_backups
new_version=$(current_version)
printf '\n升级完成：%s → %s，面板已就绪（%s）。\n' "$old_version" "${new_version:-$FRAGPANEL_VERSION}" "$health_url"
printf '旧版本备份：%s（最多保留 3 份）。新版本有问题时回滚：sudo sh upgrade.sh --rollback\n' "$backup_file"
printf '数据目录和密码文件未动；游戏实例是面板子进程，重启后面板里手动再启动实例。\n'
