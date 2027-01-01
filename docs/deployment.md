# 部署指南

FragPanel 是一个 Go 二进制，面板前端已内嵌，不需要数据库。推荐用一键安装脚本部署到 Linux 服务器上；手动部署、Docker、反向代理的说明在后面。

## 环境要求

- Linux x86_64（amd64）或 arm64。注意 SteamCMD 和 CS2 服务端是 x86 程序，arm64 机器需要系统层面的 x86 兼容能力才能跑它们，面板本身可以在 arm64 上运行。
- root 或 sudo 权限（安装脚本要装系统库、建系统用户、写 systemd unit）。
- 磁盘：CS2 服务端文件约 71 GB，加上更新时的临时空间，实例所在分区建议至少预留 80 GB 空闲。面板的检查清单页会在剩余空间低于 80 GB 时给出警告、低于 20 GB 时报错。
- 内存：面板本身占用很小；CS2 服务端建议至少 4 GB 内存，多实例按每个实例一份叠加。
- 网络：能访问 GitHub（下载 release 和插件）和 Steam CDN（下载 SteamCMD 与 CS2 服务端）。

## 一键安装

```sh
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo sh
```

装完后脚本会打印访问地址、用户名 `admin` 和初始密码，把密码记下来。浏览器打开 `http://<服务器IP>:8080` 即可登录。

可选参数通过环境变量传入：

```sh
# 换面板端口
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo FRAGPANEL_PORT=9090 sh

# 指定版本（不填装最新版）
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo FRAGPANEL_VERSION=v0.1.0 sh

# 自动添加防火墙规则（默认只打印需要开放的端口，不改防火墙）
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo FRAGPANEL_OPEN_FIREWALL=1 sh

# 装完自动创建首个实例（match-1，端口 27015）
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo FRAGPANEL_CREATE_INSTANCE=1 sh

# 用 Caddy 自动配 HTTPS（域名需先解析到本机）
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo FRAGPANEL_HTTPS=1 FRAGPANEL_DOMAIN=panel.example.com sh
```

环境变量可以叠加，例如 `sudo FRAGPANEL_CREATE_INSTANCE=1 FRAGPANEL_HTTPS=1 FRAGPANEL_DOMAIN=panel.example.com FRAGPANEL_OPEN_FIREWALL=1 sh`。全部变量见 `sh install.sh --help`。

### 安装脚本做了什么

按顺序执行，任何一步失败都会停下来并说明原因：

1. 检查系统是 Linux、架构是 amd64 或 arm64；不是 root 时尝试用 sudo 重新运行（通过管道运行时必须直接用 `sudo sh`）。
2. 检查面板端口（默认 8080）有没有被其它进程占用：被占就直接停下来并给出换端口重跑的命令，不会先装一堆东西再失败。占用者是 FragPanel 本身（升级重跑）时正常继续。同时预检 `/var/lib` 所在分区空闲空间：低于 80 GB 警告（CS2 约 71 GB），低于 1 GB 直接停下并给出腾空间的命令。
3. amd64 上安装 SteamCMD 需要的 32 位运行库：Debian/Ubuntu 装 `lib32gcc-s1`、`lib32stdc++6`（会先 `dpkg --add-architecture i386`），Fedora/RHEL 装 `glibc.i686`、`libstdc++.i686`，Arch 需要先在 `/etc/pacman.conf` 启用 multilib 再装 `lib32-gcc-libs`；同时装 libicu（Debian/Ubuntu `libicu-dev`、Fedora/RHEL `libicu`、Arch `icu`），它是 CounterStrikeSharp（.NET 插件框架）的依赖，缺了插件框架无法加载。这一步失败只警告，不中断安装，面板检查清单页会继续提示。
4. 从 GitHub Releases 下载对应架构的 `fragpanel-<版本>-linux-<架构>.tar.gz`，并用同 release 的 `checksums.txt` 校验 SHA-256（系统没有 `sha256sum` 时跳过校验并警告）。
5. 把二进制安装到 `/usr/local/bin/fragpanel`。
6. 创建系统用户 `fragpanel`（无登录 shell），创建数据目录 `/var/lib/fragpanel`（属主 `fragpanel`，权限 0750）和配置目录 `/etc/fragpanel`。
7. 首次安装时生成 24 位随机初始密码，写入 `/etc/fragpanel/fragpanel.env`（权限 600），并在安装结束时打印一次。已有该文件时沿用、不覆盖、不显示。
8. 写入 systemd unit `/etc/systemd/system/fragpanel.service`，`systemctl daemon-reload` 后启用并启动服务（服务已在运行时改为重启）。
9. 等待最多 30 秒，轮询 `http://127.0.0.1:<端口>/healthz` 确认面板就绪；超时则明确报「安装未完成」并以非零状态退出（仍会打印访问地址和初始密码，并按端口占用/磁盘/权限给出排查命令），不会假装装好了。
10. 按需自动创建首个实例、配置 HTTPS（见下两节）。这两步都是尽力而为：失败只警告并给出手动路径，不影响已经装好的面板。
11. 打印需要开放的防火墙端口（配了 HTTPS 时含 80/443）；设了 `FRAGPANEL_OPEN_FIREWALL=1` 时自动添加 ufw 或 firewalld 规则。

没有可用 systemd 时，脚本会打印手动启动命令，面板不会自动拉起。

## 自动创建首个实例（可选）

带 `FRAGPANEL_CREATE_INSTANCE=1` 时，脚本在面板健康检查通过后，用刚生成的 admin 密码登录本地 API，通过快速创建接口建好首个实例：名字 `match-1`、目录 `/var/lib/fragpanel/instances/match-1`、游戏端口 27015、地图 `de_dust2`，`server.cfg` 一并生成，RCON 密码随机生成并打印（记下来）。之后你只需要登录面板装 SteamCMD、点实例的「更新/安装」下载 CS2。

触发规则：

- `FRAGPANEL_CREATE_INSTANCE=1`：直接创建。
- 交互终端下手动跑 `sudo sh install.sh`（不是管道）：会先询问 `[y/N]`。
- 管道非交互运行且没设变量：默认跳过，只打印提示。
- `FRAGPANEL_SKIP_INSTANCE=1`：明确跳过，优先于上面所有。
- 面板里已经有实例时不重复创建（重跑脚本安全）。
- 创建失败（比如重跑时 admin 密码已在面板里改过、登录不上）只警告并打印手动创建路径，安装结果不受影响。

可调变量：`FRAGPANEL_INSTANCE_NAME`（实例名）、`FRAGPANEL_INSTANCE_DIR`（实例目录）、`FRAGPANEL_INSTANCE_PORT`（游戏端口）、`FRAGPANEL_RCON_PASSWORD`（不填随机生成）、`FRAGPANEL_GSLT`（不填则之后在面板里补；没填 GSLT 服务器不进浏览器列表）。

## 安装后的文件布局

| 路径 | 用途 |
| --- | --- |
| `/usr/local/bin/fragpanel` | 面板二进制 |
| `/var/lib/fragpanel/` | 数据目录（`FRAGPANEL_DATA`）：`users.json`、`instances.json`、设置、面板托管的 SteamCMD（`steamcmd/`） |
| `/etc/fragpanel/fragpanel.env` | 初始密码等环境变量，权限 600 |
| `/etc/systemd/system/fragpanel.service` | systemd unit |
| `/usr/local/bin/fragpanel.bak-<版本>` | 升级时备份的旧二进制（最多保留 3 份，见「升级与回滚」） |
| `/etc/caddy/conf.d/fragpanel.caddy` | 配了 HTTPS 时的 Caddy 反代片段（见「HTTPS 与反向代理」） |

实例目录建议建在 `/var/lib/fragpanel/` 下面。unit 里开了 `ProtectSystem=strict`，数据目录之外的路径对面板进程只读；实例放在别处时，要给服务加 `ReadWritePaths=` 放行（见下面「实例目录放在别处」）。

## 服务管理

```sh
sudo systemctl status fragpanel     # 看状态
sudo systemctl restart fragpanel    # 重启
sudo systemctl stop fragpanel       # 停止（游戏实例是面板的子进程，会随之停止）
sudo journalctl -u fragpanel -f     # 跟踪日志
sudo journalctl -u fragpanel -n 100 --no-pager   # 最近 100 行
curl http://127.0.0.1:8080/healthz  # 健康检查，正常返回 {"status":"ok",...}
```

改面板端口：编辑 unit 里的 `Environment=FRAGPANEL_ADDR=:8080`，或者直接重跑安装脚本并带上 `FRAGPANEL_PORT`（已有密码文件会沿用）。改完 `sudo systemctl daemon-reload && sudo systemctl restart fragpanel`，并同步调整防火墙。

### 实例目录放在别处

比如实例想放在 `/srv/cs2`，先建目录并给 `fragpanel` 用户写权限，再加 drop-in：

```sh
sudo install -d -o fragpanel -g fragpanel /srv/cs2
sudo systemctl edit fragpanel
```

在编辑器里写入：

```ini
[Service]
ReadWritePaths=/srv/cs2
```

保存后 `sudo systemctl restart fragpanel`。

## 防火墙端口

需要开放的端口只有两类：

| 端口 | 协议 | 用途 |
| --- | --- | --- |
| 8080（或你改的面板端口） | TCP | FragPanel 面板 |
| 27015（每个实例的游戏端口） | UDP + TCP | CS2 游戏流量走 UDP；RCON 走同一端口的 TCP |
| 80 / 443 | TCP（443/udp 为 HTTP/3，可选） | 仅配 HTTPS 时需要：Caddy 证书签发与访问 |

每个实例用独立的游戏端口，第二个实例比如 27016，就再放行 27016 的 UDP 和 TCP。面板自己通过 `127.0.0.1:<游戏端口>` 连 RCON，所以 RCON 不需要额外端口；但游戏端口的 TCP 要对玩家开放还是只对本机，取决于你是否要让外部工具连 RCON——只用面板的话可以只放行 UDP，玩家照常进服。

UFW：

```sh
sudo ufw allow 8080/tcp
sudo ufw allow 27015/udp
sudo ufw allow 27015/tcp
```

firewalld：

```sh
sudo firewall-cmd --permanent --add-port=8080/tcp
sudo firewall-cmd --permanent --add-port=27015/udp
sudo firewall-cmd --permanent --add-port=27015/tcp
sudo firewall-cmd --reload
```

云服务器还要在云厂商安全组里放行同样的端口，主机防火墙放行了不等于安全组放行了。面板无法自动检测这两处，检查清单页的防火墙项因此一直是警告状态，这是正常的。

## 升级与回滚

用 `deploy/upgrade.sh`：下载目标 release、校验 `checksums.txt`、把当前二进制备份为 `/usr/local/bin/fragpanel.bak-<旧版本>`、替换、重启服务、轮询 `/healthz`。健康检查不过会自动回滚旧二进制并重启，不会把面板留在起不来的状态。数据目录和密码文件全程不动；游戏实例是面板子进程，升级重启后要在面板里手动再启动实例。

```sh
# 升级到最新版
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/deploy/upgrade.sh | sudo sh

# 升级（或降级）到指定版本
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/deploy/upgrade.sh | sudo sh -s -- --version v0.2.0

# 回滚到最近一次备份
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/deploy/upgrade.sh | sudo sh -s -- --rollback

# 看有哪些备份
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/deploy/upgrade.sh | sudo sh -s -- --list-backups
```

本地有仓库或 release 归档时也可以直接 `sudo sh deploy/upgrade.sh`，参数一样。备份最多保留最近 3 份；回滚时被换下的版本保留为 `fragpanel.pre-rollback`，想换回去用 `--rollback /usr/local/bin/fragpanel.pre-rollback`。回滚后健康检查仍不过时，脚本会恢复回滚前的二进制并明确报错。

手动部署（二进制不在 `/usr/local/bin`、不用 systemd）时：`FRAGPANEL_BIN=/path/to/fragpanel FRAGPANEL_SKIP_RESTART=1 sh deploy/upgrade.sh`，换完自己重启面板；健康检查端口用 `FRAGPANEL_PORT` 指定（默认从 unit 的 `FRAGPANEL_ADDR` 读，读不到用 8080）。

只想换二进制、不在乎备份的话，重跑一键安装命令也可以（`FRAGPANEL_VERSION=vX.Y.Z` 指定版本），但没有自动回滚，推荐用 upgrade.sh。升级前想连数据一起备份：

```sh
sudo tar -czf fragpanel-backup.tar.gz -C /var/lib fragpanel
```

## 卸载

```sh
sudo systemctl disable --now fragpanel
sudo rm /etc/systemd/system/fragpanel.service
sudo systemctl daemon-reload
sudo rm /usr/local/bin/fragpanel
sudo rm -rf /etc/fragpanel
```

数据目录 `/var/lib/fragpanel` 里有用户、实例配置和（如果实例建在里面）CS2 服务端文件，确认不要了再删：

```sh
sudo rm -rf /var/lib/fragpanel
sudo userdel fragpanel
```

## HTTPS 与反向代理（可选）

### 一键 HTTPS（Caddy）

域名 DNS 先解析到本机（A 记录指向服务器 IP），然后：

```sh
curl -fsSL https://raw.githubusercontent.com/zakonet/FragPanel/main/install.sh | sudo FRAGPANEL_HTTPS=1 FRAGPANEL_DOMAIN=panel.example.com sh
```

脚本会：检测 Caddy，没有就用发行版包管理器装（apt/dnf/pacman；仓库里没有 caddy 包时只打印手动安装链接和配置片段，不强行装）；把反代片段写到独立文件 `/etc/caddy/conf.d/fragpanel.caddy`；主 `Caddyfile` 只在没有 `import /etc/caddy/conf.d/*.caddy` 时才追加这一行，追加前先备份为 `Caddyfile.bak-fragpanel-<时间戳>`，原有站点不动；域名已出现在现有 Caddy 配置里时视为冲突，只打印片段让你自己加，绝不覆盖。写入后先 `caddy validate`，校验不过就撤销本次改动；通过后 reload/启动 Caddy，证书由 Caddy 自动向 Let's Encrypt 申请和续期。

前提：域名已解析到本机、80/443 对公网开放（主机防火墙 + 云安全组，脚本的防火墙提示会包含这两口，`FRAGPANEL_OPEN_FIREWALL=1` 时一并添加）。首次访问可能等几秒签发。证书签不下来看 `journalctl -u caddy -n 100 --no-pager`，多半是 DNS 没生效、80/443 没放行，或发行版默认 Caddyfile 里的 `:80` 站点挡了验证（脚本检测到会警告，删掉那个默认区块再 `systemctl reload caddy`）。

只设 `FRAGPANEL_HTTPS=1` 不给域名时，脚本不装 Caddy，只打印自签证书（Caddy `tls internal`，浏览器会报警）和手动配置的提示。走 HTTPS 后，面板端口 8080 可以在防火墙里只对本机开放，公网只留 80/443 和游戏端口。

### 手动反向代理

面板是普通 HTTP 服务，也可以放在已有的 Nginx / Caddy 后面。注意日志流是 SSE 长连接，代理要关掉缓冲（Caddy 的 `reverse_proxy` 对 SSE 默认即时刷新，不用额外配置）。Nginx 示例：

```nginx
server {
    listen 443 ssl;
    server_name panel.example.com;

    # ssl_certificate / ssl_certificate_key 按你的证书配置

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_buffering off;
        proxy_read_timeout 1h;
    }
}
```

走反向代理后，防火墙只需要对公网开放 443，面板端口 8080 可以只监听本机或只在防火墙里放行本机。游戏端口 27015 的 UDP/TCP 不经过反向代理，仍需直接放行。

## 手动部署与 Docker

不想用安装脚本时，可以从 [GitHub Releases](https://github.com/zakonet/FragPanel/releases) 下载对应平台的归档，解压后直接运行 `fragpanel`，用环境变量配置：`FRAGPANEL_ADDR`（默认 `:8080`）、`FRAGPANEL_DATA`（默认 `./data`）、`FRAGPANEL_PASSWORD`（仅首次运行播种 admin 密码，不填则随机生成并打印一次）。Linux 归档里附带 `deploy/fragpanel.service`，手动装 systemd 的步骤见 README 的 Deployment 一节。

Docker 镜像只含面板二进制，不含 SteamCMD 和 CS2（由面板按需下载到 `/data` 卷里）；amd64 运行时镜像已装 SteamCMD 需要的 32 位运行库（`lib32gcc-s1`、`lib32stdc++6`，并启用 i386 架构），容器内的一键 SteamCMD 不会因缺 32 位加载器被拒绝，其他架构没有这些运行库。Docker 镜像尚未在真机上端到端验证，细节见 README。

## 第一次登录之后

1. 用 `admin` 和初始密码登录，立刻在设置里改掉密码。
2. 打开检查清单页，逐项确认：32 位运行库、SteamCMD、磁盘空间、GSLT、RCON 密码、端口、防火墙。
3. 在 SteamCMD 页面一键安装 SteamCMD（装到数据目录的 `steamcmd/` 下，不用预先在主机上装）。
4. 建第一个实例：装的时候带了 `FRAGPANEL_CREATE_INSTANCE=1` 就已经建好 `match-1`，直接在实例配置里补 GSLT；没带的话用快速创建向导建，填实例目录（建议在 `/var/lib/fragpanel/` 下）、游戏端口、RCON 密码、GSLT，向导会生成 `server.cfg` 和启动参数。
5. 对实例点更新/安装，等 SteamCMD 把 CS2（app 730）下载完，再启动实例。

GSLT（Game Server Login Token）在 https://steamcommunity.com/dev/managegameservers 申请，App ID 填 730；没填 GSLT 的服务器不会出现在服务器浏览器列表里，只能用 IP 直连。
