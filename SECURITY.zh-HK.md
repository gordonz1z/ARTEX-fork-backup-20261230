# 保安政策

[English](SECURITY.md) · [日本語](SECURITY.ja.md) · [Русский](SECURITY.ru.md) · [繁體中文（香港）](SECURITY.zh-HK.md)

> 本文件是 [SECURITY.md](SECURITY.md) 的繁體中文（香港）譯本。如有差異，以英文原文為準。

<a id="supported-versions"></a>
## 支援版本

ARTEX 係一個自主滲透測試工具。保安修正只會提供畀最新官方 release line。`main` 分支唔視為穩定版本，隨時可能改動。

只有最新 release line 會收到保安修正。較舊版本唔會收到修正；請升級到最新版本。

注意：
- 回報漏洞之前，請先升級到最新版本。
- Fork、由任意 commit 建置嘅自訂版本，以及被修改過嘅版本，都唔在官方支援範圍內。

<a id="reporting-a-vulnerability"></a>
## 回報漏洞

**唔好為保安漏洞開公開 issue。**

登入 GitHub，然後使用 [私人漏洞回報表格](https://github.com/BaaRai/ARTEX/security/advisories/new)。你亦可以喺儲存庫嘅 **Security and quality** 分頁，經 **Advisories** → **Report a vulnerability** 進入。呢個係唯一回報渠道。

請包括：
- 漏洞描述及其預期影響。
- ARTEX 版本及／或 commit hash。
- 執行環境（OS、Docker／本地、PostgreSQL、LLM provider 等）。
- 最精簡嘅重現步驟（PoC）。
- 已**移除敏感資料**嘅 log、截圖或者流量樣本。
- 可行嘅修正建議（如有）。

**唔好傳送**真實第三方資料、憑證、token、客戶資料或者未遮蔽嘅敏感內容。

<a id="scope-and-authorized-testing"></a>
## 範圍及授權測試

ARTEX 係攻擊性保安工具。只可以測試：
- 你自己喺實驗室或本地環境部署嘅 ARTEX；
- 你擁有嘅系統；
- 有明確書面授權嘅目標（bug bounty、滲透測試合約等）。

未經明確授權而測試、掃描或利用第三方系統，係嚴格禁止嘅。違反呢個原則嘅回報可能會不作處理直接關閉。

<a id="trusted-inputs-and-scope-enforcement"></a>
## 受信任輸入及範圍執行

ARTEX 信任 `ingest_bbot` 讀取嘅 scanner 輸出檔案（`output.json`）。範圍相關事件上面嘅 `scope_distance` 欄位係 scanner 自己嘅判斷，會原樣攝入：如果 scanner 按自身 `-s`／`--no-scope` 設定將某事件標記為 in scope，ARTEX 就會當佢 in scope，唔會再按 ARTEX 嘅規則集重新檢查。

資產插入嘅實際信任邊界係 `insert_assets`；佢會令每個候選資產經過 `EvaluateAssetGate`：block rules 一律生效，而 task allow-list 有設定時亦會執行。被拒嘅候選會為該資產返回 `insertion forbidden` 錯誤，而且永遠唔會被插入，所以亦到唔到 task execution。`ingest_bbot` 結果入面嘅 `in_scope_not_asset` 係另一個計數：佢係 in-scope 但唔屬於資產類型嘅事件（例如 findings）。

已接受嘅缺口：當 task 冇 allow-list，就冇 allow rule 可以套用（block rules 仍然會執行），而任何 in-scope 事件上面、未被阻擋嘅 host 都會以資產形式進入 graph。只依賴 scanner 範圍規則嘅操作者，應該為每個 task 設定 allow-list，或者喺餵 `output.json` 畀 ARTEX 之前先審閱內容。將已攝入事件同 ARTEX 自己嘅規則集交叉檢查，會改變現有 scanner 設定對呢類操作者嘅意義，所以呢點被視為刻意留待討論嘅設計問題（見 #317），而唔係已接受嘅漏洞。

<a id="outbound-model-listing-post-apillmmodels"></a>
## 對外列出模型（`POST /api/llm/models`）

`POST /api/llm/models` 會從 request 提供嘅 provider endpoint 及可選 HTTP proxy 擷取 model list。預設情況下，ARTEX 只允許 `http` 同 `https` URL，而且 host 必須只解析到公共 IP 位址（阻擋 loopback、RFC1918 私人網絡、IPv6 unique-local `fc00::/7`、link-local／cloud metadata 例如 `169.254.169.254`、unspecified、multicast、carrier-grade NAT `100.64.0.0/10`、benchmarking range `198.18.0.0/15`、`192.0.0.0/24` 同保留區塊 `240.0.0.0/4`；NAT64 `64:ff9b::/96` 或 6to4 `2002::/16` 位址會根據佢內嵌嘅 IPv4 位址判斷），並會對 redirect 同實際 dial 套用相同檢查。Endpoint 非 200 回覆只會報告 status，唔會返回 body。內建本地 Ollama 預設值（`http://127.0.0.1:11434/v1`）只有喺 `ollama` provider 嘅 request 留空 `base_url` 時才獲允許。

喺 LAN 或 Docker bridge 上面運行自架 LLM gateway 或 Ollama 嘅操作者，可以用 `ARTEX_LLM_PRIVATE_ENDPOINTS` 允許指定 endpoint；呢個係以逗號分隔嘅 exact `host:port` 清單（例如 `127.0.0.1:11434,host.docker.internal:11434,192.168.1.10:11434`）。如果 URL 嘅 `host:port` 符合清單項目，就可以解析到 loopback、私人位址、`100.64.0.0/10` 或 `198.18.0.0/15`（overlay network、fake-IP resolver），但 scheme 限制、link-local／cloud metadata 阻擋、上述其他保留範圍，以及 redirect 驗證仍然生效；其他所有情況繼續拒絕。`ARTEX_LLM_PRIVATE_ENDPOINTS` 留空或未設定時，會保持嚴格嘅 public-only policy。

<a id="agent-process-isolation"></a>
## Agent 程序隔離

### 管理網絡目的地

喺 `ARTEX_SANDBOX=required` 模式下，task egress 會拒絕 `100.64.0.0/10` 同 `fd7a:115c:a1e0::/48`，包括 IPv4-mapped 及標準 NAT64／6to4 形式。即使 task CIDR 精確列出，或者設為 `0.0.0.0/0`／`::/0`，都無法打開呢啲範圍。呢項限制適用於 worker proxy 同使用 `sandbox.EgressPolicy` 嘅 panel tools；但唔會為關閉 sandbox 嘅執行模式或者外部 browser／MCP service 增加網絡隔離。請自行將嗰啲 service 放喺獨立網絡政策後面。

Notification HTTP/SMTP 同 Telegram chat bridge 亦會喺連線時拒絕相同範圍。如要使用自架整合，請將 `ARTEX_NOTIFY_PRIVATE_ENDPOINTS` 設為以逗號分隔嘅 exact `host:port` 項目，例如 `relay.example:443,[fd7a:115c:a1e0::42]:8443`。加入或移除項目之後，請用更新咗嘅環境重新建立 panel；使用 Compose 時要 recreate panel container，因為 `docker compose restart` 會保留舊環境。例外 hostname 必須係 ASCII（國際化域名請用 Punycode），並唔區分大小寫；結尾嘅點必須完全一致，因為佢會改變 DNS search 行為。Port 係必需嘅，包括預設 port。IPv6 literal 可以包含 interface zone，例如 `[fd7a:115c:a1e0::42%eth0]:443`（請用字面 `%`，唔好 URL encode 成 `%25`）。Zone 區分大小寫，必須完全一致；有 zone 嘅項目唔會授權存取無 zone 位址或者其他 interface。無效項目唔會授權任何嘢。呢個設定只會打開管理範圍，唔會打開 loopback／link-local／metadata 目的地。`ARTEX_NOTIFY_ALLOW_LOCAL` 亦唔會打開管理範圍。解析去已設定 resolver 嘅 DNS，以及訊息入面嘅 dashboard link，會繼續運作。

LLM 整合會保留獨立嘅 `ARTEX_LLM_PRIVATE_ENDPOINTS` 政策。兩個 service allowlist 都唔會授予 task tools 存取權。升級套用之後，之前已納入範圍嘅 management-network 目標會被拒絕。

升級時，請停止受影響嘅 task execution，並終止佢舊有嘅 worker 同 proxy container／Pod，確認真係已終止；保留 workspace volumes。請一齊升級所有 panel replica、runner、proxy images 同 Kubernetes chart，並確認冇任何舊 panel process 留低。單獨重啟 runner 唔夠：Kubernetes 可以沿用舊 image 同環境嘅 live proxies，Docker recovery cleanup 亦可能失敗。恢復受影響 task command 之前，請重新建立並驗證佢哋嘅 sandbox：proxy 必須使用更新後嘅 image，而 `ARTEX_NEVER_CIDRS` 必須包含上述 management ranges 同 embedded forms。喺 Kubernetes 上面，亦要確認 per-task NetworkPolicy 排除呢啲範圍；Helm admission 只會檢查 object write，唔會更新現有 Pod。單靠 readiness 唔足以驗證呢啲拒絕規則：請用受控 fixture 測試。亦要驗證 panel tool 即使 task scope 包含相關目的地，仍然會拒絕受控嘅 management destination，以及冇相符 endpoint exception 時 panel notification 會拒絕。如果替換或者驗證失敗，請保持 task 停止。

CGNAT 會同其他網絡共用；呢啲範圍唔代表每一條 tailnet route。Subnet router 可能曝露其他 prefix。自訂 protected CIDR 同 task-specific exception 唔屬於呢個初始政策；無關嘅 RFC1918 scope 同 notification 行為維持不變。

### Executor 隔離

Server 會以 root 運行，但 agent 啟動嘅程序（Bash、interactive shell、custom tools 同 stdio MCP servers）會以 `-exec-uid` 同 `-exec-gid` 設定嘅非特權 uid／gid 執行（預設 10001）。只有 run directories 同佢哋自己嘅 home（`<data>/exec-home`）可以寫入。冇任何 agent working directory 係另一個嘅 ancestor：main agent 同 planner 喺 `tasks/<id>/main` 工作，worker 喺 `tasks/<id>/i<N>`，chat 喺 `sessions/<id>`。佢哋嘅 parent（`tasks/`、`sessions/` 同 `tasks/<id>`）係 root:root 0755，所以 executor 唔可以喺嗰度建立、改名或者移除項目；只有 leaf 會以 setgid、0775 同 executor group 共用。Privilege drop 啟用時，server 建立每一層都唔會跟隨 symlink。喺 `ARTEX_SANDBOX=required` 下，`tasks/<id>` 亦係 task containers 嘅 `/workspace`，而 container 會以 executor uid 執行：當 task 嘅 agent 啟動時，server 會令 `tasks/<id>` 變成 root 配合 executor group、3775（setgid 加 sticky），所以 container 可以喺嗰度新增項目，但唔可以改名或者移除 run directory。`artex-runner` 啟動 container 時仍然會將目錄交給該 uid；喺 task 下一次啟動 agent 之前，佢嘅程序亦可以改名 run directories。呢個 layout 之前已經直接存在喺 `tasks/<id>/` 下面嘅項目（uploads、main agent 喺嗰度寫嘅檔案）唔會被搬走，而且喺 startup 同 archive restore 時會再次同 executor group 共用，包括進行中嘅 task；`tasks/<id>` 本身仍然係 root:root 0755：main agent 嘅新 run directory `main/` 喺第一回合係空嘅，之前嘅 artifacts 會保留喺 `tasks/<id>/`，只可以經 Bash 存取。`keys/`（`jwt.key`、`secret.key`）、config file 同 MITM CA key 只限 root；server 嘅 environment block 亦唔再帶有 `ARTEX_PG_DSN`、`ARTEX_SECRET_KEY`、LLM API keys、LLM proxy 同 base URLs（Linux）。

Agent 嘅 file tools（Read、Write、Edit、MultiEdit、LS、Glob、Grep）喺 server 入面運行，但只可以到達 run 嘅 working directory：路徑會經 `os.Root` 開啟，所以其他地方嘅 absolute path、`..`，以及指向外面嘅 symlinks 都會被拒絕；經任何 symlink 到達嘅 working directory 亦會被拒絕。Executor 唔可以替換 run directory 或者其 parent，所以剩低嘅 race 係 `EvalSymlinks` 檢查同開啟 run directory 內檔案之間嘅替換；executor 只可以喺 leaf 入面咁做（所有 executor process 都有相同 identity，所以係任何 leaf，而唔係 leaf 本身或者 parent）。`ingest_bbot` 讀取檔案時亦受同樣限制。Custom-tool scripts 只有喺 executor privilege drop 啟用時才受保護：嗰時佢哋會寫入 `<data>/exec-scripts`，呢個 root-owned directory executor 可以讀但唔可以改；停用 drop 時，佢哋仍然會去 run directory 下面嘅 `.tools/`。Command-output spill（工具呼叫完整輸出超過大小上限時由 server 入面 Norma 寫入）亦跟從相同規則：drop 啟用時，佢哋會去 run directory 外面、每個 task 或 chat session 一個嘅 root-owned directory，即 `<data>/spill/tasks/<id>` 或 `<data>/spill/sessions/<id>`（root 配 executor group、0750，喺 root:root 0755 parents 之下），並會跟 task 一齊刪除同 archive，或者跟 conversation 一齊刪除。Executor 唔可以喺嗰度建立、改名或者移除項目。Norma 會以 0600 寫入 spill file，而 server 喺工具呼叫返回時會令佢變成 root 配 executor group、0640；agent 要用 Bash 讀取，而唔係用 file tools，因為 file tools 到唔到 run directory 外面。停用 drop 時，spills 仍然會去 run directory 下面嘅 `cmd-output/`。

仍未封閉嘅殘餘風險：其他由 root 按路徑執行嘅讀寫仍然開放，而 executor 放置嘅 symlink 可以將佢哋重新導向，所以 root 可能讀寫 workspace 外面。呢啲包括 `ingest_scan_output`（root 按路徑讀取）、`tasks/<id>/main/uploads/` 或 `sessions/<id>/uploads/` 目錄下面嘅 chat uploads、task archive packaging（`lstat` 之後按路徑 open），以及 Norma 喺 server 入面寫入 `os.TempDir()/norma`（`<tmp>/norma/<session>/tasks/`）嘅背景 task output；呢個路徑唔係 ARTEX 選擇嘅。Drop 啟用時，server 會喺 startup、任何 agent process 執行之前以 root:root 0755 建立該目錄，並會喺佢係 symlink、唔係 directory，或者預先存在嘅 `<tmp>/norma` 係 executor 可寫時拒絕啟動（呢個情況可能令之前成功啟動嘅安裝而家拒絕啟動；操作者補救方法係移除該目錄，或者將 `TMPDIR` 設為 executor 唔可以寫入嘅目錄；ARTEX 永遠唔會修改或刪除該目錄），但如果目錄已經存在而屬於另一個 owner，就會照原樣使用，並喺 log 發出警告。`TMPDIR` 必須係 root-controlled path：startup 檢查只會跟隨 `TMPDIR`，並檢查 `<tmp>/norma` 及其直接 parent；所以如果 symlink 或者係 executor 可寫目錄下面嘅 ancestor，就唔會偵測到，POSIX ACLs 亦唔會檢查。

`ask_operator` 嘅 image staging 比上述情況更窄。佢用 `Mkdir` 建立 `tasks/<id>/uploads`，並用 `Lstat` 檢查（symlink 或者任何唔係 directory 嘅嘢都會拒絕），然後以 `O_EXCL` 同 mode 0640 建立隨機名稱 `ask-operator-<unixnano>-<8 hex>.<ext>` 嘅副本，所以永遠唔會覆蓋檔案；只有當路徑嘅 `Lstat` 同已開啟檔案嘅 `Stat` 一致（`os.SameFile`）時，才會開啟來源。仲有嘅風險：run directory 入面嘅 directory component 可能喺檢查同 open 之間被換成 symlink，所以 root 仍然可以讀取 run directory 外面嘅檔案並 stage 副本；喺 startup 或者 archive restore 之前已存在嘅 `uploads/` directory 會同 executor group 共用，並保持 group-writable，所以 staged copy 寫入之後可以被替換，操作者可能見到另一張 image；當 `fs.protected_hardlinks=0` 時，executor 唔可以讀取嘅檔案都可以經 hard link 被複製；而喺 `Lstat` 之後換入 FIFO 會令呼叫卡住。Docker image 冇 setuid programs，而 `docker-compose.yml` 設定咗 `no-new-privileges`。呢啲係 containment layer，而唔係 sandbox：executor 仍然可以讀取 data directory 下面 world-readable 嘅檔案、喺網絡允許時到達 loopback API 同資料庫，並使用平台畀佢嘅任何憑證。Persistence tools（custom tools、MCP servers、skills）預設需要操作者批准。

<a id="what-to-expect"></a>
## 可以預期乜嘢

呢個係以 best-effort 方式維護嘅開源專案。我哋目標係大約一星期內確認收到報告，並持續更新你；但冇法保證特定回覆或修正時間。

<a id="if-a-report-is-accepted"></a>
## 如果報告被接納

- 我哋會開一個私人 **GitHub Security Advisory** 作協調用途。
- 修正發佈時，我哋會指出包含修正嘅版本。
- 如果漏洞符合資格，我哋可能會申請 **CVE**。
- 如果你願意，我哋會喺 advisory 鳴謝你或者你嘅組織。
- 預設披露時間：修正推出後 **90 日**，或者雙方同意下提早披露。如果漏洞已經喺野外面被利用，我哋可能會提早披露。

<a id="if-a-report-is-declined"></a>
## 如果報告被拒絕

我哋會解釋原因，例如：
- 呢個唔係保安漏洞，而係預期行為。
- 超出 ARTEX 範圍（例如 LLM provider、PostgreSQL、Docker 或 browser 嘅問題）。
- 資訊不足，無法重現。
- 報告只係話「工具可以被濫用」，但冇指出 ARTEX 入面具體嘅技術缺陷。

喺合適情況下，我哋可能會將報告轉成公開 hardening issue 或 feature request。

<a id="out-of-scope"></a>
## 範圍以外

以下情況一般**唔會**視為 ARTEX 保安漏洞：
- 攻擊或掃描你唔擁有、或者未獲授權測試嘅系統。
- 冇實際影響嘅 self-XSS、spam 或 brute-force。
- 大規模 DoS／DDoS 或資源耗盡攻擊。
- 針對維護者或者用戶嘅社會工程。
- 只存在於第三方依賴、而唔影響 ARTEX 嘅問題。
- 用戶有有效授權時，報告「ARTEX 可以用嚟攻擊系統」——呢個係滲透測試工具本質，而唔係漏洞。
- 冇具體保安影響嘅缺失 header 或 hardening 設定。

<a id="safe-harbor"></a>
## 安全港

我哋歡迎合乎道德嘅保安研究。如果你跟從呢份政策，並只喺授權範圍內測試，我哋唔會因為你嘅善意研究而採取法律行動。呢項承諾並唔會免除你遵守所屬司法管轄區適用法律嘅責任。

<a id="disclosure-policy"></a>
## 披露政策

- 喺修正推出之前，或者協調披露期結束之前，唔好公開披露漏洞細節。
- 未經維護者同意，唔好發佈公開 PoC。
- 如果你喺合理時間內未收到回覆，請喺披露之前先經上述聯絡渠道提醒我哋。

多謝你協助令 ARTEX 更安全。

<a id="key-rotation--fail-closed-startup"></a>
## 密鑰輪換及 fail-closed 啟動

- **Fail-closed 啟動**：ARTEX 會喺 startup 將 key directory 收緊到 `0700`（抵銷會遮蔽 image `0700` 權限嘅 host bind mounts），並喺 `IsolationSelfTest` 驗證 `keys/`、`jwt.key`、`secret.key` 同 `config.json` 係 executor UID 無法讀取。除非明確設定 `ARTEX_ALLOW_UNISOLATED=1`，否則 isolation 檢查失敗時會拒絕啟動。
- **密鑰輪換**：使用 `scripts/rotate-secrets.sh`（見 `docs/OPS.md`）以原子方式輪換 `jwt.key` 同 `secret.key`，喺單一 transaction 入面重新加密資料庫所有靜態 secrets，並令所有現有 JWT session 失效。
