# 安裝 ARTEX

[English](INSTALL.md) · [Bahasa Indonesia](INSTALL.id.md) · [日本語](INSTALL.ja.md) · [Русский](INSTALL.ru.md) · [繁體中文（香港）](INSTALL.zh-HK.md)

> 本文件是 [INSTALL.md](INSTALL.md) 的繁體中文（香港）譯本。如有差異，以英文原文為準。

ARTEX 係自架軟件。官方支援嘅安裝方式係 Docker Compose，會一齊啟動 ARTEX 同 PostgreSQL。探索目標需要 LLM API key，但 console 冇 key 都可以啟動，之後再喺 UI 加入。

| 方式 | 需要 | 適合情況 |
| --- | --- | --- |
| 一鍵 script | 裝有 Compose v2 嘅 Docker，或者 Go 1.26 同 Node 22 | 想由 script 幫你揀 Docker 或本地 build |
| Docker Compose | Docker Engine 24+ 或 Docker Desktop、Compose v2、buildx | 想睇到同控制每個步驟 |
| 預先建置 binary 或由原始碼 build | Go 1.26、Node 22、已有 PostgreSQL、以 root 啟動嘅 Linux | 唔可以行 Docker，或者想用單一 binary |

<a id="requirements"></a>
## 要求

- Docker Engine 配合 Compose v2 plugin 同 buildx plugin。Docker Desktop 已包含兩者。缺少 buildx 時，checkout build 會停喺 `failed to parse platform`。
- 如果 rootless Podman 嘅 API socket 可以經 Unix socket 到達，佢可以作為 container engine。Runner 喺 container 入面永遠連接 `/var/run/docker.sock`，而 Compose 會由 `ARTEX_DOCKER_SOCK` 掛載 host 側路徑；`install.sh` 同 `update.sh` 會解析 rootless Podman socket（`podman info`）、驗證，然後寫入 `.env`。其他 engine 路徑請自行設定 `ARTEX_DOCKER_SOCK`。Rootless Podman 之下嘅 task networking、cgroup limits 同 port publishing 尚未驗證（#742），所以 script 仍然會發出警告，而唔會聲稱完全支援。
- Compose files 會啟動 PostgreSQL 16。本地 binary 或者獨立 container 就需要已有資料庫。
- 探索需要 Anthropic 或 OpenAI 相容 API key。可以喺 `.env` 設定，或者稍後喺 **System → LLM** 加入。
- Host 上面嘅 port 8787（console）同 8788（recording proxy）要空閒。

<a id="option-1-one-click-script-recommended"></a>
## 方法 1：一鍵 script（建議）

```bash
git clone https://github.com/BaaRai/ARTEX.git
cd ARTEX
./install.sh
```

揀 **1) all-Docker**。Script 會建立 `.env`、啟動 stack 並印出 URL。佢亦可以喺支援嘅 Linux distribution 上面安裝 Docker。

打開 <http://localhost:8787>。第一次進入時，`/setup` 會要求 startup 時印出嘅一次性 setup token：

```bash
docker compose logs artex | grep "Setup token"
```

<a id="option-2-docker-compose-manual"></a>
## 方法 2：手動 Docker Compose

```bash
git clone https://github.com/BaaRai/ARTEX.git
cd ARTEX
[ -f .env ] || cp .env.example .env   # 設定 POSTGRES_PASSWORD，可選 LLM key
# 亦要設定 ARTEX_RUNNER_TOKEN：空白時 Compose 會拒絕啟動
# (openssl rand -hex 32)
docker compose build artex artex-runner
docker compose --profile build-only build artex-worker artex-egress-proxy
docker compose up -d
docker compose logs artex | grep "Setup token"
```

`.env.example` 入面嘅 `ARTEX_RUNNER_TOKEN` 刻意留空：佢係 panel 同 runner 共用嘅密鑰，所以每次安裝都要有自己嘅值。喺第一次執行 `docker compose` 指令之前，請將 `openssl rand -hex 32` 印出嘅內容貼喺 `ARTEX_RUNNER_TOKEN=` 後面。如果喺 PowerShell 冇 `cp` 或 `openssl`，相同兩步如下：

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }   # 保留現有 .env
$b = New-Object byte[] 32
[System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($b)
-join ($b | ForEach-Object { $_.ToString('x2') })   # 將輸出貼喺 ARTEX_RUNNER_TOKEN= 後面
```

兩個 build 指令都需要：`artex-worker` 同 `artex-egress-proxy` 係 build-only services，runner 會按每個 task 即時建立；單純執行 `docker compose up -d --build` 會跳過佢哋，所以全新安裝嘅第一個 task 會失敗，出現 `No such image: artex-egress-proxy:local`（#900）。

打開 <http://localhost:8787>，貼上 setup token，然後設定 console 密碼。

檢查 stack：

```bash
docker compose ps
docker compose port artex 8787
curl -sS http://127.0.0.1:8787/api/health
```

`/api/health` 唔需要 session，會回覆 `{"ok":true}`。`docker compose port` 應該顯示 `127.0.0.1:8787`。

<a id="docker-desktop-on-windows-and-macos"></a>
### Windows 同 macOS 上面嘅 Docker Desktop

Docker Desktop 提供 host bind mounts 嘅方式會令 agent isolation self-test 失敗，所以 `artex` container 可能喺 startup 不斷重啟，log 顯示 `self-test failed`。請加一層 named-volume overlay：

```bash
# 由呢個 checkout 執行 — build-only sandbox images 需要明確 build（#900）：
docker compose build artex artex-runner
docker compose --profile build-only build artex-worker artex-egress-proxy
docker compose -f docker-compose.yml -f docker-compose.desktop.yml up -d
```

之後嘅指令（`logs`、`up -d artex`、`down`）都要用同一對 `-f`。Windows 上面，`./install.sh`（Git Bash）會透過喺 `.env` 設定 `COMPOSE_FILE` 自己加上 overlay，之後嘅 `docker compose` 指令同 `./update.sh` 都會讀到。如果 `./keys` 已經有 bind-mount 部署嘅 keys，script 會保持 `COMPOSE_FILE` 未設定：請先按下面 README 章節 seed volumes，然後再設定。如果 WSL2 入面嘅 Docker Engine 將 repo 放喺 `/mnt/c` 下面，亦會有相同問題：請用 overlay，或者將 checkout 搬去 WSL2 原生檔案系統。現有 `keys` 同 `data` 目錄嘅遷移方法，見 README 嘅 [Docker Desktop on Windows and macOS](README.zh-HK.md#docker-desktop-on-windows-and-macos) 章節。

<a id="access-from-another-machine"></a>
### 由另一部機存取

Console 預設只綁定 `127.0.0.1`。如果想由 WSL 入面嘅 Windows、遠端 server 或另一部 host 存取，可以保持 loopback 綁定並使用 tunnel：

```bash
ssh -L 8787:127.0.0.1:8787 user@server
```

然後喺你部機打開 <http://localhost:8787>；或者刻意公開：

```bash
# .env
ARTEX_BIND_ADDR=0.0.0.0
```

```bash
docker compose up -d artex
```

只可以喺 firewall 或者 reverse proxy 後面公開。Setup token 只保護首次認領，唔會保護之後嘅 console。

<a id="other-installation-paths"></a>
## 其他安裝方式

- 預先建置 binary 同 release archives：見 [Installation](README.zh-HK.md#installation) 方法 3 同 5。
- 由原始碼 build binary：見同一章節嘅方法 4。
- 預先建置 GHCR images：`0.7.1` 或之後已公開發佈並可匿名 pull；見 [Compose stack from the prebuilt image](README.zh-HK.md#compose-stack-from-the-prebuilt-image)。
- Kubernetes：[`deploy/helm/artex`](deploy/helm/artex/README.md) 入面嘅 Helm chart 會執行 panel、PostgreSQL 同使用 Kubernetes backend 嘅 sandbox runner：每個 task 喺自己嘅 pods 入面執行，而且唔會掛載 container runtime socket。需要 Kubernetes 1.31 或之後、可以執行 NetworkPolicy 嘅 CNI，以及 0.7.2 或之後嘅 images。

<a id="troubleshooting"></a>
## 疑難排解

<a id="required-variable-ARTEX_RUNNER_TOKEN-is-missing-a-value"></a>
### `required variable ARTEX_RUNNER_TOKEN is missing a value`

Compose 會喺 build 或啟動任何嘢之前停低，因為 `.env` 唔存在，或者佢嘅 `ARTEX_RUNNER_TOKEN=` 一行係空白。`.env.example` 本身冇 token，只有 `install.sh` 同 `update.sh` 會產生。請由 checkout 執行 Compose、如果 `.env` 唔存在就建立，並按 [方法 2](#option-2-docker-compose-manual) 設定 token；該節亦包括 Windows 嘅 PowerShell 指令。請貼上實際印出嘅值：Compose 唔會執行喺 `.env` 搵到嘅 command，所以好似 `ARTEX_RUNNER_TOKEN=$(openssl rand -hex 32)` 咁嘅一行會被拒絕啟動。

如果 `.env` 已經有 token 但仍然見到呢個訊息，代表 shell 本身有一個空白 `ARTEX_RUNNER_TOKEN`，而 Compose 會優先讀 shell 而唔係 `.env`。請用 `unset ARTEX_RUNNER_TOKEN` 移除；PowerShell 就用 `Remove-Item Env:ARTEX_RUNNER_TOKEN`。

<a id="httplocalhost8787-does-not-answer"></a>
### `http://localhost:8787` 冇回應

1. `docker compose ps` 必須顯示 `postgres` 同 `artex` 都係 running，而唔係 restarting。
2. `docker compose port artex 8787` 必須顯示 port mapping。如果乜都冇印，可能你用錯 Compose file，或者 override 移除咗 ports。
3. 喺 Docker host 執行 `curl -sS http://127.0.0.1:8787/api/health`。如果返回 `{"ok":true}`，代表 ARTEX 已啟動，問題喺網絡或者瀏覽器。
4. 睇 startup log：`docker compose logs --tail=120 artex`。唔好分享 setup token。
5. 如果瀏覽器唔喺 Docker host，見 [由另一部機存取](#access-from-another-machine)。

<a id="the-artex-container-restarts-in-a-loop"></a>
### `artex` container 不斷重啟

喺 log 搵 `self-test failed` 或 `crash`。喺 Docker Desktop，或者 WSL2 入面將 repo 放喺 `/mnt/c` 嘅 Docker Engine，請使用 [Desktop overlay](#docker-desktop-on-windows-and-macos)。喺原生 Linux，請檢查 `./data`、`./keys` 同 `./skills` 係咪位於會執行 POSIX ownership 嘅檔案系統，而唔係 Windows 或 9p mount。

<a id="selinux-denies-access-to-data-keys-or-skills"></a>
### SELinux 拒絕存取 `./data`、`./keys` 或 `./skills`

喺 Fedora、RHEL、Rocky 或 Alma 啟用 SELinux enforcing 時，bind mount 需要 label。請加一層可選 overlay：佢會為 `./data` 同 `./keys` 加上私人 `:Z` label，令只有 ARTEX container 可以讀取 keys；而 `./skills` 會加上共用 `:z` label，因為 sandbox workers 亦要讀取：

```bash
docker compose -f docker-compose.yml -f docker-compose.selinux.yml up -d
```

唔好為 `./data` 或 `./keys` 加 `:z`：共用 label 會令 host 上面其他 container 可以讀取 encryption keys。基於相同原因，請將 secrets 遠離 `./skills`。共用 label 亦會令其他 container 入面嘅程序喺檔案權限允許時可以寫入 `./skills`。

`./skills` 入面嘅檔案仍然可能得到 sandbox workers 讀唔到嘅 label。喺 panel 建立嘅 skill（新 skill，或者當中嘅新檔案）可能會得到 panel container 嘅私人 label；由 host 搬入 `./skills` 嘅檔案亦會保留原來 label（`mv` 同 `cp -a` 會保留；覆蓋現有檔案亦一樣；只有喺該目錄新建或者複製嘅新檔案才會得到共用 label）。重啟 container 唔一定可以修正：Podman 會跳過佢已經重新標籤過嘅 volume。請喺 host 上面重新標籤成棵樹（如果 `./skills` 係 symlink，`-H` 會跟隨），然後檢查檔案顯示 `container_file_t:s0`：

```bash
sudo chcon -R -H -t container_file_t -l s0 ./skills
ls -RZ ./skills/
```

<a id="docker-buildx-version-fails"></a>
### `docker buildx version` 失敗

安裝 buildx plugin：

- Debian/Ubuntu：`sudo apt-get install docker-buildx-plugin`
- Fedora：`sudo dnf install docker-buildx-plugin`
- macOS 配 Colima：`brew install docker-buildx`

<a id="a-local-build-stops-with-agent-isolation-self-test-failed"></a>
### 本地 build 停喺 `agent isolation self-test failed`

喺 Docker 外面啟動嘅 binary（`./install.sh` 方法 2、`./start.sh`、`./artex`）會以非特權 executor（uid 10001）執行 agent processes；如果無法檢查隔離，startup 會 fail-closed：

- `the server is not root` 或 `the privilege drop is off`：以 root 啟動 ARTEX，例如 `sudo ./start.sh`。
- `the probe did not run through the Bash shim: exit status 126 ... Permission denied`：key directory 係 `artex` binary 所在目錄，而 server 會令佢變成 0700，所以 executor 無法執行 binary。由呢個 checkout build 出嚟嘅版本預設用 binary 旁邊嘅 `keys/`。如果係較舊 build，請將現有 `jwt.key` 同 `secret.key` 搬入 `keys/`，再用 `ARTEX_JWT_KEY_DIR="$PWD/keys"` 啟動（冇 `secret.key` 就無法解密已儲存 secrets），並對 binary 所在目錄執行一次 `chmod 755`。

<a id="forkexec-usrbinbash-no-such-file-or-directory"></a>
### `fork/exec /usr/bin/bash: no such file or directory`

Agent Bash tool 會喺執行你嘅 command 之前先啟動 `bash`，所以你嘅 command 從來冇執行過。呢個係 host 或 image 問題，唔係 command 錯誤。喺 container 或者 host 入面：

```bash
ls -l /usr/bin/bash /bin/bash /bin/sh
file /usr/bin/bash
ldd /usr/bin/bash
```

如果缺少 bash 就安裝（Debian/Ubuntu 用 `apt-get install -y bash`，Alpine 用 `apk add bash`）。如果只有 `/bin/bash`，可以以 root 執行 `ln -s /bin/bash /usr/bin/bash` 建立預期路徑，或者使用已包含 bash 嘅官方 Docker image。修正後重啟 ARTEX。

<a id="the-top-right-says-dev"></a>
### 右上角顯示 `dev`

`dev` 代表 build 冇版本 stamp，而唔係另一個 branch。喺目前 main 上面經 `install.sh` 或 `update.sh` build 出嚟嘅 checkout 會用 `git describe` stamp `ARTEX_VERSION`，並用 `git rev-parse HEAD` stamp `ARTEX_REVISION`。想識別較舊嘅本地 build，可以喺建置佢嘅 checkout 執行 `git describe --tags --always --dirty` 或 `git rev-parse HEAD`。如果 checkout 已經唔見咗，image ID 同 build date 就係唯一剩低嘅識別資料。

<a id="port-8787-or-8788-is-already-allocated"></a>
### Port 8787 或 8788 已被佔用

停止使用該 port 嘅程序（`ss -ltnp | grep 8787`），或者修改 `docker-compose.yml` 入面 mapping 嘅 host 側 port。Container 側維持 8787。

<a id="i-lost-the-setup-token"></a>
### 我唔見咗 setup token

Token 會喺 startup 印出。可以由目前 container log 再讀一次：

```bash
docker compose logs artex | grep -i "setup token"
```

如果首次設定已經完成，請改用 console password。重啟 stack 唔會重設現有密碼。

<a id="the-ghcr-image-cannot-be-pulled"></a>
### 無法 pull GHCR image

`ghcr.io/baarai/artex:0.7.1` 可以唔用 GHCR credentials 直接 pull。如果出現 `denied`，代表 tag 串錯字，或者早過首次公開發佈：請將 `ARTEX_IMAGE_TAG` 設為已發佈 tag（`0.7.1` 或 `latest`），或者使用 [方法 2](#option-2-docker-compose-manual) 嘅 checkout build。

<a id="update-and-back-up"></a>
## 更新及備份

Checkout build 可以用 `./update.sh` 更新；或者執行 `git pull` 之後，用 [方法 2](#option-2-docker-compose-manual) 嘅兩個 `docker compose … build` 指令重建 images（有 `--profile build-only` 嗰個亦會重建 per-task sandbox images），然後執行 `docker compose up -d`。請備份 PostgreSQL、`./data` 同 `./keys`：見 [Backups](README.zh-HK.md#backups)。冇 `keys/secret.key` 嘅資料庫 dump 無法還原加密封存嘅 secrets。

<a id="getting-help"></a>
## 尋求協助

請開 installation issue，提供你嘅 OS、Docker 設定、安裝方式、`docker compose ps`、完整錯誤訊息，以及最後 120 行 log。發佈前請移除 setup token、密碼、API keys 同目標資料。Issue form 會要求呢啲欄位。
