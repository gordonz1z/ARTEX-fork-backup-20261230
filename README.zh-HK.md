<div align="center">

<img src="web/public/brand/gordon-llm-agent-logo.png" width="84" alt="Gordon LLM Agent 標誌" />

# Gordon LLM Agent

**會保留證據嘅自主滲透測試。**


自架、多 agent 攻擊性保安平台。規劃器負責探索，workers 執行真實工具，
而每個 finding 都會綁定到證明佢嘅資產同 HTTP 流量。

[![Release](https://badgen.net/github/release/BaaRai/ARTEX?label=release&color=6b34db)](https://github.com/BaaRai/ARTEX/releases)
[![License](https://img.shields.io/github/license/BaaRai/ARTEX?color=6b34db)](LICENSE)
[![X](web/public/x-badge.svg)](https://x.com/racem_m3lm)
[![CI](https://github.com/BaaRai/ARTEX/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/BaaRai/ARTEX/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/BaaRai/ARTEX?color=6b34db)](go.mod)
[![Discord](https://img.shields.io/badge/Discord-join%20the%20server-5865F2?logo=discord&logoColor=white)](https://discord.gg/VKyvMTcgXh)

[English](README.md) · [Bahasa Indonesia](README.id.md) · [繁體中文（香港）](README.zh-HK.md)

[快速開始](#quick-start) · [安裝指南](INSTALL.zh-HK.md) · [截圖](#screenshots) · [運作原理](#how-it-works) · [安裝](#installation) · [設定](#configuration) · [保安](SECURITY.zh-HK.md)

[![Join us on Discord](https://img.shields.io/badge/JOIN%20US%20ON-DISCORD-5865F2?style=for-the-badge&logo=discord&logoColor=white)](https://discord.gg/VKyvMTcgXh) [![Follow me on X](web/public/x-badge-big.svg)](https://x.com/racem_m3lm)

</div>

---

> 本文件是 [README.md](README.md) 的繁體中文（香港）譯本。如有差異，以英文原文為準。

Gordon LLM Agent 係一個自架、由 LLM 驅動嘅滲透測試平台。佢唔係 scanner 外面包一層 chat：
規劃器會將一個目標拆成多個 intent，workers 會用真實工具執行，然後將結果寫返入
**兩個互相連結嘅圖**：一個記錄你對目標知道啲乜，另一個記錄測試進展到邊。每個 finding
都可以帶住證明佢嘅已擷取 request 同 response，而每個自主動作都要經過範圍規則、審批閘門同預算。

> **專案來源：** Gordon LLM Agent 係 [ARTEX](https://github.com/BaaRai/ARTEX) 嘅品牌衍生版本。
> 為保持相容，指令、環境變數、容器名稱同其他技術識別碼會繼續使用 ARTEX 名稱。

- **佢會探索，唔係齋傾計。** 目標拆解、intent 派發、worker 執行同寫回形成一個封閉循環，
  會持續推進直到目標被證明。
- **兩個圖，一條稽核軌跡。** 共用資產圖講明*有啲乜存在*；每個 task 嘅探索圖講明*試過啲乜、
  產生咗啲乜、同埋點解*。錨點會將兩者連埋。
- **有證據嘅 findings。** Recording MITM proxy 同 browser extension 會擷取真實流量；
  findings、evidence quotes 同 retests 都會綁定到實際 request／response。
- **有煞車嘅自主性。** Human-in-the-loop 審批、argv-prefix 規則、scope／deny gates、
  token 同回合預算、目標噪音調節器，以及針對工具輸出嘅 prompt-injection 框架。
- **自架兼 model-agnostic。** 一個嵌入 Next.js UI 嘅 Go binary、PostgreSQL，配合你自己嘅
  Anthropic／OpenAI 相容 endpoint，或者本地 Ollama。

---

> **第一次安裝 ARTEX？** [INSTALL.md](INSTALL.zh-HK.md) 有三個指令完成嘅 Docker 設定、
> 用 setup token 首次登入嘅方法，以及最常見安裝錯誤嘅修正。

<a id="quick-start"></a>
## 快速開始

```bash
git clone https://github.com/BaaRai/ARTEX.git
cd ARTEX
cp .env.example .env            # 設定 POSTGRES_PASSWORD、ARTEX_RUNNER_TOKEN（可選 LLM key）
docker compose build artex artex-runner
docker compose --profile build-only build artex-worker artex-egress-proxy
docker compose up -d            # 啟動 PostgreSQL、panel 同 runner
```

`artex-worker` 同 `artex-egress-proxy` images 係 build-only services：runner 會由 Docker socket
按 task 即時建立佢哋，而單純嘅 `docker compose up -d --build` 唔會 build 佢哋，所以全新安裝嘅
第一個 task 會失敗，出現 `No such image: artex-egress-proxy:local`（#900）。

打開 **http://localhost:8787**。第一次進入時，`/setup` 會要求 startup 印出嘅一次性 setup token：

```bash
docker compose logs artex | grep "Setup token"
```

> **Windows 或 macOS 上面嘅 Docker Desktop**，請加上 Desktop overlay，先可以保持 agent isolation：
> 先執行上面兩個 build 指令，再用
> `docker compose -f docker-compose.yml -f docker-compose.desktop.yml up -d` 啟動。冇佢嘅話，
> `artex` container 會喺 isolation self-test 不斷 crash-loop。見
> [Windows 同 macOS 上面嘅 Docker Desktop](#docker-desktop-on-windows-and-macos)。

> Multi-arch release images（`linux/amd64`、`linux/arm64`）會發佈到 GitHub Container
> Registry：`ghcr.io/baarai/artex`；`0.7.1` 或之後可以匿名 pull。想用預先建置 image 同其他
> 安裝方式（script、binaries、source、release archives），見 [安裝](#installation)。

---

<a id="multi-provider-workers"></a>
## 多 provider workers

喺 **System → LLM** 設定你想用嘅 profiles。喺 **System → Settings**，將 concurrent worker
數量設為至少 **2**，之後再啟動 task（數量只會套用到之後啟動嘅 task）。喺
**System → Agents → Worker**，將 model 保持跟隨 task；固定嘅 Worker model 會優先於 rotation。

建立 task 時，喺 **LLM config chain** 揀選兩個 profiles，排好次序，然後啟用
**Enable multi-LLM worker rotation**。如果係現有 task，打開佢嘅 LLM config 控制項，改 switch
或者 profile 次序，再儲存。

Rotation 會按次序將 worker intents 分配為 A、B、A、B，同完成次序無關。唔同 intents 可以同時喺
唔同 providers 上面執行；每個 intent 會保留佢揀選嘅 provider，除非發生 failover。Planner 同其他
未綁定 roles 會繼續使用 task 目前嘅 profile。關閉 rotation 會還原有次序嘅 task-level failover。
被排除嘅 provider 會被略過，所以綁定到已耗盡 profile 嘅 intent 會 fallback 去 task 目前嘅
profile，而唔會重試已耗盡嗰個；rotation 會繼續循環成個清單，唔會圍繞死咗嘅 provider 重新平衡。
儲存 chain 會重設佢哋嘅 failure state。改動唔會中斷進行中嘅 calls。Server 重啟後 rotation cursor
會重新開始，而儲存 chain 唔會重設 cursor；profile 次序同 switch 會保持保存。

Task 建立 API 同 `PUT /api/tasks/{id}/llm` 會接受 `llm_rotate: true`，配合有次序嘅
`llm_profile_ids`。更新時省略 `llm_rotate` 會保留佢原有值。

<a id="screenshots"></a>
## 截圖

| Tasks（任務） | Findings（發現） |
| :---: | :---: |
| ![Tasks](screenshots/tasks.png) | ![Findings](screenshots/findings.png) |

| Task execution：sessions 同 tool calls | 探索圖 |
| :---: | :---: |
| ![Execution](screenshots/sessions.png) | ![Exploration graph](screenshots/graph.png) |

| 資產覆蓋圖 | 流量擷取 |
| :---: | :---: |
| ![Asset coverage graph](screenshots/assets_test.png) | ![Traffic](screenshots/traffic.png) |

| Human-in-the-loop chat（人手介入對話） | Interception approvals（攔截審批） |
| :---: | :---: |
| ![Chat](screenshots/chat.png) | ![Interception](screenshots/intercept.png) |

<details>
<summary>更多截圖（assets、agents、LLM、logs）</summary>

| Assets（資產） | Agent management（Agent 管理） |
| :---: | :---: |
| ![Assets](screenshots/assets.png) | ![Agent](screenshots/agents.png) |

| LLM 設定 | Backend logs |
| :---: | :---: |
| ![LLM](screenshots/llm.png) | ![Logs](screenshots/logs.png) |

</details>

---

<a id="how-it-works"></a>
## 運作原理

<a id="dual-graph-architecture-exploration-graph--asset-graph"></a>
### 雙圖架構：探索圖 + 資產圖

ARTEX 將*目標係乜*同*測試進展到邊*分開成兩個獨立圖，並用 anchors 連埋：

- **資產圖（跨 task 共用）。** 對 `root_domain / subdomain / ip / service / app / endpoint`
  嘅單一真實來源，由 companies 擁有。Parent-child 關係同 deduplication keys 由程式計算；
  agents 只會提交原始觀察。
- **探索圖（每個 task 一個）。** Task 嘅推理同進度：`goal / intent / fact / finding / hint`
  nodes，用 `spawns / derived_from / yields / proves` edges 連成 lineage chain。
- **Anchors 連起兩者。** `exploration_anchors(node_id, asset_id)` 會將 intents、facts 同
  findings 綁定到具體 assets：某個方向掂過邊啲 assets，以及邊啲 intents 測過某個 asset。
  呢個亦驅動 **asset test coverage** 同 coverage graph。

```mermaid
flowchart LR
  subgraph EG["Exploration graph (per-task · advance chain)"]
    direction TB
    G["goal"]
    I1["intent A"]
    F1["fact"]
    I2["intent B"]
    FD["finding (vulnerability)"]
    G -->|spawns| I1
    I1 -->|yields| F1
    F1 -->|derived_from| I2
    I2 -->|proves| FD
  end
  subgraph AG["Asset graph (globally shared · source of truth)"]
    direction TB
    RD["root_domain"]
    SD["subdomain"]
    SV["service"]
    EP["endpoint"]
    RD --> SD --> SV --> EP
  end
  I1 -. anchor .-> SD
  F1 -. anchor .-> SV
  I2 -. anchor .-> EP
  FD -. anchor .-> EP
```

**Planner（規劃器）** 會讀取探索圖、判斷 goals，並只喺有未覆蓋方向時派發 intents；
**worker** 會認領一個 intent、執行佢、將 assets／facts／findings 寫返兩個圖，然後停止。

<a id="the-engine-loop"></a>
### 引擎循環

引擎由事件驅動：任何圖變動都會喚醒 planner，workers 會認領同執行 intents，寫回會觸發下一輪，
直到 `prove_goal` 關閉 task。

```mermaid
sequenceDiagram
  autonumber
  participant EV as graph-change debounce
  participant P as planner
  participant FR as frontier intent queue
  participant W as worker
  participant PX as recording proxy
  participant DB as dual graphs + activity

  EV-->>P: wake up
  P->>DB: read situation (graph_overview prefetch + coverage/scope)
  P->>FR: dispatch 0..N intents (with asset_ids)
  Note over P,FR: most wake-ups dispatch 0 (no new direction means done)
  W->>FR: claimNext claims one intent
  W->>DB: fetch the raw assets of the intent's asset_ids
  W->>PX: real tool execution (Kali / Bash / HTTP)
  PX-->>W: response (fully traced + CA verified)
  W->>DB: write back fact / asset / finding + per-step activity
  DB-->>EV: graph change
  EV-->>P: wake again (closed loop)
```

<a id="durable-attack-chains-shared-worker-memory"></a>
### 持久攻擊鏈、共享 worker 記憶

真實攻擊鏈係多步而且有次序嘅（搵到 injection → 取得憑證 → 橫向移動）。Planner 會保持一份
**每個 task 跨 wake-up 保留嘅 todolist**：佢會記錄一次成條鏈，然後只有當前置條件已被 facts
滿足時，才派發下一步。

Workers 亦可以**搜尋彼此嘅 execution traces**（`search_all_worker_traces`、
`list_worker_traces`、`get_worker_trace`）。從來冇成為正式 facts 嘅觀察（錯誤訊息、
response 片段、隱藏參數）仍然可以被下一個 worker 重用，而每個 worker 會繼續局限於自己認領嘅 intent。

---

<a id="features"></a>
## 功能

<a id="evidence-not-chat-logs"></a>
### 證據，而唔係 chat logs

- **Recording MITM proxy**（`:8788`）配自動產生嘅 CA：每個 Bash／HTTP tool call 都會被追蹤，
  而 request／response 證據可以綁定到 finding。喺 sandbox mode，worker 經 proxy 嘅 HTTP(S)
  流量亦會被記錄：task 嘅 egress proxy 會先按 task scope 檢查每個 request，再交畀 recording
  proxy（[docs/SANDBOX.md](docs/SANDBOX.md#traffic-capture-of-worker-commands)）。
- **Browser extension**（`extension/`）用於已登入目標：登入一次（包括 captcha、email OTP、
  2FA），擷取 session，然後 requests／responses 會進入同一個 traffic store。

  <details>
  <summary>使用流量擷取 extension</summary>

  - 由 `extension/` 載入未打包 extension（Chrome/Edge：Developer Mode → Load unpacked）；
  - 喺 popup 設定 ARTEX URL 同 token，然後喺你瀏覽中嘅 tab 按 **Start capture**；
  - 正常使用網站；文字 requests／responses 會分批送到 `POST /api/traffic/ingest`
    （需要認證）。Binary bodies（圖片、字型）會被略過，bodies 會截斷到 256 KiB，
    batches 最多 50 項；
  - 完成後按 **Stop**。所有嘢都會留喺你本地 traffic store。

  </details>
- **可選共享 browser，支援即時檢視同接管**（Function → Browser）：預設停用
  （每次 agent run 都會啟動自己嘅私人 headless browser）。用 `-shared-browser` 或
  `ARTEX_SHARED_BROWSER=true` 啟用，就可以即時睇 browser 並介入處理 CAPTCHA、email／SMS
  code、2FA 或登入。唔會套用 anti-bot stealth flags（`AutomationControlled` 或
  `HeadlessChrome` user-agent rewriting）：當出現人類驗證 challenge，負責操作嘅 tools 會被拒絕，
  agent 會經 `ask_operator` 交棒；按 **Take over**，喺畫面完成驗證，再按 **Hand back**，
  agent 就會喺同一個 tab 繼續（閒置嘅 operator lock 或 `ask_operator` hold 會喺
  `-shared-browser-lock-timeout`／`ARTEX_SHARED_BROWSER_LOCK_TIMEOUT` 後自動到期，
  預設 `15m`）。共享 browser 預設以 headless 運行。如果想操作員完成需要真實 browser window
  嘅互動登入（MFA、SSO、WebAuthn、anti-automation widgets），請以 `-shared-browser-headed` 或
  `ARTEX_BROWSER_HEADED=true` 啟動 ARTEX，並為 server host 提供 `DISPLAY`（掛載 X socket，
  或者用 Xvfb + VNC/noVNC sidecar）。Headed mode 如果冇 `DISPLAY`，會喺 start 時失敗，
  而唔會 fallback 去 headless。原生 window 唔受 ARTEX take-over hold 管理：喺嗰個 window 輸入
  唔會續期 hold，Hand back 亦唔會關閉 window。當 agent 要喺原生互動期間保持暫停，請使用 web
  上面嘅 Take over 控制項。Profiles 會按 task 或 chat session 隔離喺
  `<data>/browser-profiles/<scope>`；CDP 經 `--remote-debugging-pipe`（Unix）隔離，並藏喺
  每個 run 有 token 認證嘅 server proxy 後面，所以 agent 嘅 `Bash` 唔可以直接驅動 Chromium；
  traffic capture 只信任 ARTEX 嘅 recording CA SPKI pin，而唔係停用憑證驗證。殘餘風險：因為
  Playwright MCP 同 agent `Bash` 以同一個 executor UID 執行，Playwright MCP 嘅
  `--cdp-endpoint` argv 入面嘅 per-run token 喺 run 進行期間可以被相同 UID 嘅 agent processes
  讀取；run 完結時 token 會即刻撤銷，Chromium 喺 Unix 唔會綁任何 TCP port，而 server CDP proxy
  會喺每個 HTTP request 同 WebSocket message 執行 operator hold 同 active lease，所以 operator
  take-over 無法被繞過。已知限制：喺 Linux，共享 browser 同 Playwright MCP、`playwright-cli`
  一樣會以 `--no-sandbox` 執行 Chromium。Image 冇 setuid sandbox helper（setuid bits 已移除，
  而 panel 以 `no-new-privileges` 運行），Docker 預設 seccomp profile 亦唔畀 executor 使用
  user namespaces。因此 renderer exploit 只會受 container 同 executor uid 限制，而 executor uid
  可以讀取每個 task 嘅 transcripts 同 workspaces：只打開你願意曝露畀佢哋嘅頁面，並保持 image
  使用最新 Chromium 保安版本。
- **已驗證 findings**：findings 會帶有 POE level、verification status 同 note；只有當綁定嘅
  proof／response 同逐字 evidence quotes 支持，finding 先會係 `verified`。Gzip／deflate bodies
  會喺 quote check 之前解碼。Findings table 支援批量更新狀態，而 report 同 export 會同時顯示
  每個 finding 嘅 proof strength 同 status。
- **Traffic replay**：打開已擷取 exchange，就可以喺 traffic detail 重播已記錄 request
  （method、URL、headers 同已儲存 body）；只有 body preview 載入時，replay 會保持停用。
- **漏洞重測循環**：專用 `retester` agent 會重新執行 finding，可以選擇指定已修正版本／條件，
  記錄 `Still reproducible / Fixed / Cannot confirm`，並可以自動將 finding 移到 `Fixed`。
  原有證據同 reports 會被保留。
- **Reports 同 exports**：findings、evidence 同 task archives，流量 snapshots 會以加密方式
  儲存於靜態媒體。

<a id="control-without-slowing-down"></a>
### 有控制但唔拖慢速度

- **Interception gate**：每個 tool call 都可以要求人手批准，規則可以用 `string`、`regex` 或
  **argv prefix**。Argv rule 係由 1 至 8 個 tokens 組成嘅 JSON array（只限 Bash，例如
  `["git","push"]`）；佢只會匹配單一 simple command，而且解析出嚟嘅 prefix 必須完全等於 pattern。
  Pipes、lists、redirections、prefix assignments、subshells、background jobs、wrapper programs
  同 command／parameter substitutions 都唔會匹配；flags 按設計會被忽略
  （`["git","push"]` 涵蓋 `git push --force`，但 `git -C /repo push` 唔會匹配任何嘢）。
  每次 approval 都會記錄決定者：`human`、`rule`、`model`、`system` 或 `turbo`。
- **Scope 同 target gate**：scope rows 定義 coverage denominator；申報範圍以外嘅 assets 唔會被探索。
  Target gate（有連結 company 或 asset rules 嘅 task 預設開啟，否則關閉；建立 task 時或者喺
  task overview 設定）可以拒絕未獲批准嘅已申報目標。佢管嘅係 tool call 申報嘅目標，而唔係
  sandboxed worker 嘅 sockets；後者由 sandbox egress list 決定。每次切換都會連同操作員、
  client address、新舊設定記錄喺 task activity history。
- **Turbo mode**：每個 task 一個 switch，預設關閉，可以喺建立時或者 task overview 設定。
  開啟期間，該 task 嘅 approval requests（target approvals 同 interception approvals）會自動
  接受，而唔會等操作員。每個決定都會經過同操作員點擊一樣嘅流程，並以 `decided_by: turbo` 記錄；
  target approval 會好似手動點擊咁為 task pin addresses，但唔會建立 rule 或 exemption。
  Turbo 唔係 target gate switch：gate 會保持開啟，被 block 或 deny rule 拒絕嘅 target 或 call
  會繼續被拒絕，而 sandbox egress、platform exemptions 同其他所有網絡控制都不變。只有當
  Task Scope entry 落喺操作員已批准範圍之內，Turbo 才會批准：已批准 domain 嘅 subdomain、
  已批准 range 入面嘅 address 或 range、操作員已授予嘅 company。Agent 要求嘅其他嘢都會等操作員，
  因為 agent 會讀取由目標控制嘅內容，唔應該自行擴大 engagement scope。有兩類 request 仍然要等
  操作員：被 deny rule 匹配或者可能匹配嘅 command approval（ask 代表 deny rule，或者優先於佢），
  以及 persistent changes 嘅內建 approvals（custom tools、MCP servers、skills）。關閉 Turbo 會
  停止之後嘅自動決定；已記錄嘅決定同 pins 會保留直到撤銷。每次 switch 都會好似 gate flip
  咁記錄喺 task activity history。
- **Budgets**：`ARTEX_TASK_BUDGET_TOKENS`／`ARTEX_TASK_BUDGET_TURNS` 限制成個 task
  （planner 同 workers）；`ARTEX_INTENT_BUDGET_TOKENS`／`ARTEX_INTENT_BUDGET_TURNS` 限制一次
  worker run。接近上限時，task 會進入強制 wrap-up；如果剩餘預算唔夠涵蓋 worker，就唔會啟動。
  只有剩餘預算足以涵蓋 planner estimate 同下一個 worker 時，才會開始正常 planner round；
  超出 task budget 加 reserve 之後，最後 goal judgment 會被跳過，所以超支 task 唔可以再花更多。
  `llm_usage` 入面已花費嘅金額會喺重啟後還原。已經身處 wrap-up reserve 嘅 task 只剩低嗰個 reserve，
  所以 revived run 會 wrap up，而唔會再開另一個 worker。Per-worker cost estimate 會由預設值
  （50,000 tokens 同 10 turns）重新開始，直到本 process 入面有 worker 完成為止。
- **Noise governor**：`ARTEX_NOISE_PROFILE=quiet|balanced|aggressive` 會調節 ARTEX 發送畀目標嘅
  requests（per-host rate、burst、in-flight limit、jitter、429/503 backoff、短暫 GET caching）。
  設定 profile 之後，agents 亦會收到已安裝 scanners 嘅 low-and-slow flags。
- **Untrusted-output boundary（預設開啟）**：tool results 會被 nonce-tagged markers 包住，
  令 model 將佢哋當作資料，而唔係指示。用 `ARTEX_UNTRUSTED_BOUNDARY=0` 停用。

<a id="assets-and-coverage"></a>
### 資產與覆蓋範圍

- **Coverage ledger 同 force-directed coverage graph**：in-scope assets 會以已測或未測
  高亮顯示，每個 node 都連到相關 intents、facts 同 findings。
- **Company-scoped asset graph**：跨 task 共用，由程式去重，並有
  domain → subdomain → service → endpoint containment。
- **ScopeSentry sync**：可以按 project 或 task 從
  [ScopeSentry](https://github.com/Autumn-27/ScopeSentry) instance 拉取資產資料，再按 company
  scope 合併入 asset graph 畀 agents 探索。

  <details>
  <summary>由 ScopeSentry 同步</summary>

  - 喺 **Asset Sync** 頁面輸入 ScopeSentry address 同 API key；
  - 按 **project** 或 **task** 揀選目標同資產類型（domains／subdomains／IPs／ports／sites／endpoints…）；
  - Import：rows 會按 company asset scope 合併，成為 asset graph 一部分。

  </details>
- **Task categories、templates、relations 同 archives**，方便重複進行 engagements。

<a id="platform"></a>
### 平台

- **LLM profiles 配 failover**：Anthropic、OpenAI、OpenAI-compatible relays 同免 key Ollama；
  每個 task 可以有多個 profiles 並自動 failover。
- **Token accounting**：per-task 同 per-session usage、cache reads／writes，以及每個 call 嘅
  LLM record view。
- **MCP servers、skills、memory 同 workspace**：用 remote tools 同可重用 prompt／playbook
  material 擴展 agent。
- **可選 Ghidra 靜態分析**：自架 sidecar 為 agent 提供 `ghidra_*` tools，可以反編譯 functions、
  抽取 strings，並為 native binaries 嘅 attack surface 排序；見
  [`docs/ghidra.md`](docs/ghidra.md)。
- **Web search**：agent 嘅 search tool 可以用 Brave、Tavily 或者可選 Keenable backend，
  喺 **System → Settings** 設定，key 會以加密方式存放；search 亦可以經自己嘅 proxy 出網。
- **單一 binary**：Next.js UI 會用 `go:embed` 嵌入；PostgreSQL 係唯一外部依賴。

---

<a id="installation"></a>
## 安裝

> 需要 **PostgreSQL**；探索需要 **LLM**（`ANTHROPIC_API_KEY` 或 `OPENAI_API_KEY`，
> 亦可以喺 UI 設定）。

<a id="option-1-one-click-install-script-recommended"></a>
### 方法 1：一鍵安裝 script（建議）

```bash
git clone https://github.com/BaaRai/ARTEX.git
cd ARTEX
./install.sh
```

Script 會偵測或者安裝 Docker，然後提供 **① all-Docker**（寫入 `.env`、建置 panel、runner 同
sandbox images、啟動 stack）或者 **② local build and run**（產生 `config.json`、建置內嵌
binary、啟動佢）。

打開 **http://localhost:8787**；`/setup` 會要求 startup 印出嘅一次性 setup token
（`docker compose logs artex | grep "Setup token"`）。

UI 預設監聽 `127.0.0.1`。想由另一部機（或者 Windows 入面 WSL 嘅 ARTEX）存取，請喺 `.env`
設定 `ARTEX_BIND_ADDR=0.0.0.0`（setup token 仍然保護首次認領），或者保持 loopback 並使用
reverse proxy 或 SSH tunnel。

<a id="option-2-docker-compose-checkout-build-or-prebuilt-ghcr-image"></a>
### 方法 2：Docker（Compose checkout build 或預先建置 GHCR image）

由 checkout 用 Docker Compose build：

```bash
git clone https://github.com/BaaRai/ARTEX.git
cd ARTEX
cp .env.example .env            # 設定 POSTGRES_PASSWORD，可選 ANTHROPIC_API_KEY
docker compose build artex artex-runner
docker compose --profile build-only build artex-worker artex-egress-proxy
docker compose up -d
# → http://localhost:8787
```

兩個 build 指令都需要：`artex-worker` 同 `artex-egress-proxy` 係 build-only services，runner
會按 task 即時建立，而單純嘅 `docker compose up -d --build` 會跳過佢哋（之後第一個 task 會失敗，
出現 `No such image: artex-egress-proxy:local`，#900）。

Checkout build 需要 Docker **buildx** plugin（BuildKit）。Docker Desktop 同 get.docker.com
已包含；distro packages 同 Homebrew 嘅 docker CLI（Colima）可能冇。如果
`docker buildx version` 失敗，安裝 `docker-buildx-plugin` 或 `docker-buildx`；macOS 可以
`brew install docker-buildx`。冇佢嘅話，build 會喺第一階段停喺 `failed to parse platform`。

Release workflow 會喺每個 `v*` tag 發佈 multi-arch image（`linux/amd64`、`linux/arm64`）
到 GitHub Container Registry，tag 包括 `:latest`、`:v<version>` 同 `:<version>`。`0.7.1`
已發佈，下面嘅 `docker pull` 可以唔用 GHCR credentials；release workflow 會驗證每個已發佈
image 可以匿名 pull，否則 job 會失敗。

獨立 container 需要一個 container 可以到達嘅現有 PostgreSQL database。設定下面嘅
`ARTEX_PG_*` variables。例子用 Docker Desktop 嘅 `host.docker.internal` 連接 host 上面嘅
PostgreSQL。喺原生 Linux Docker Engine，如果要連 host database，請喺 `docker run` 加上
`--add-host=host.docker.internal:host-gateway`，或者使用 database server 可到達嘅 hostname。

```bash
docker pull ghcr.io/baarai/artex:latest

mkdir -p data keys
docker run -d --name artex \
  --security-opt no-new-privileges:true \
  -p 127.0.0.1:8787:8787 \
  -p 127.0.0.1:8788:8788 \
  -e ARTEX_PG_HOST=host.docker.internal \
  -e ARTEX_PG_PORT=5432 \
  -e ARTEX_PG_USER=artex \
  -e ARTEX_PG_PASSWORD='yourpass' \
  -e ARTEX_PG_DBNAME=artex \
  -e ARTEX_PG_SSLMODE=disable \
  -e ARTEX_JWT_KEY_DIR=/app/keys \
  -v "$PWD/data:/app/data" \
  -v "$PWD/keys:/app/keys" \
  ghcr.io/baarai/artex:latest
# → http://localhost:8787  (docker logs artex | grep "Setup token")
```

喺 `docker-compose.yml` 同 `docker-compose.ghcr.yml`，`POSTGRES_PASSWORD` 會以獨立 variable
傳畀 ARTEX。Server 會將佢 percent-encode 入 connection URL，所以密碼可以包含 `/`、`?`、
`%`、`@`、`:` 或者空格。喺 `.env`，包含 `#` 嘅值要加引號；字面 `$` 要寫成 `$$`。
`ARTEX_PG_*` variables 會接收原始密碼；喺 shell 入面請加引號。

Image 包括 scanner toolchain（`nmap`、`nuclei`、`httpx`、`katana`、`ffuf`、`dalfox`、
`sqlmap`、`ripgrep`、`curl`、`npm` 等）、內置 nuclei templates
（`$NUCLEI_TEMPLATES_DIR=/opt/nuclei-templates`）、bundled ffuf wordlists
（`$WORDLISTS_DIR=/opt/wordlists`：`common.txt`、`api.txt`、`subdomains.txt`、
`params.txt` — 見 `wordlists/README.md`；更大嘅上游集合可以用
`wordlists/fetch-seclists.sh`）同內置 `/app/skills`。下面嘅 GHCR Compose file 會持久保存
`./keys` 同 `./data`；佢唔會掛載 host 嘅 `skills/` directory，所以會使用 image 內置 skills。

<a id="compose-stack-from-the-prebuilt-image"></a>
#### 由預先建置 image 建立 Compose stack

`docker-compose.ghcr.yml` 會直接用已發佈 image 運行同一個 ARTEX + PostgreSQL stack，唔需要
checkout build。除非 `ARTEX_IMAGE_TAG` 覆寫，否則會 pin 用 `0.7.1`。第一次安裝時，下載該檔案同
`.env.example`：

```bash
curl -fsSLO https://raw.githubusercontent.com/BaaRai/ARTEX/main/docker-compose.ghcr.yml
curl -fsSLO https://raw.githubusercontent.com/BaaRai/ARTEX/main/.env.example
cp .env.example .env            # 設定 POSTGRES_PASSWORD、ARTEX_RUNNER_TOKEN (openssl rand -hex 32)
docker compose -f docker-compose.ghcr.yml --profile build-only pull
# --profile build-only 亦會 pull artex-worker 同 artex-egress-proxy。Runner
# 會按 task 啟動佢哋；冇佢哋嘅話，stack 睇落健康，但第一個 task 會失敗。
docker compose -f docker-compose.ghcr.yml up -d
# → http://localhost:8787  (docker compose -f docker-compose.ghcr.yml logs artex | grep "Setup token")
```

升級 image 之前，請將目標 release 嘅 `docker-compose.ghcr.yml` 改動合併到你本地副本。
保留你嘅 `.env` 同本地 overrides。至於 Landlock，`artex-runner` 環境需要
`ARTEX_LANDLOCK: ${ARTEX_LANDLOCK:-enforce}`。單純 pull images 唔會更新舊 Compose files。
Runner 嘅 startup log 會顯示已設定 mode。
[Interactive results](docs/LANDLOCK.md#interactive-sessions) 會喺 worker 報告 enforcement
降級時包括 `landlock_warning`。如果 workers 必須喺冇 Landlock 時拒絕執行，請設定
`ARTEX_LANDLOCK=required`。

改變 mode 會喺每個 task 下一個 command 時替換現有 workers。想即時執行，請喺升級期間停止同
移除受影響 workers。否則佢哋嘅背景程序同 interactive sessions 會繼續使用舊 policy。見
[Landlock 升級步驟](docs/LANDLOCK.md#upgrading)。

```bash
docker compose -f docker-compose.ghcr.yml --profile build-only pull
# --profile build-only 亦會更新 artex-worker 同 artex-egress-proxy，runner
# 會按 task 啟動佢哋；單純 pull 會保留舊 sandbox images。
docker compose -f docker-compose.ghcr.yml up -d
```

`docker-compose.ghcr.yml` 入面嘅 `ARTEX_IMAGE_TAG` 預設係 `0.7.1`；可以設成較新 tag
（例如 `ARTEX_IMAGE_TAG=v0.7.2`）明確 pin，或者設成 `latest` 跟隨最新版本。想用自訂 skills，
請將 skills 複製到 host directory，並為 `artex` volumes 加入 `- ./skills:/app/skills`，
覆寫內置 `/app/skills`；亦要為 `artex-runner` volumes 加入 `- ./skills:/app/skills:ro`，
令 sandboxed commands 讀到相同 skills。

<a id="docker-desktop-on-windows-and-macos"></a>
#### Windows 同 macOS 上面嘅 Docker Desktop

Docker Desktop 會喺 Linux VM 入面運行 containers，並將專案嘅 `./data`、`./keys` 同
`./skills` host directories 以 server 無法鎖定嘅 bind mounts 提供畀 container。Agent-isolation
self-test（fail-closed privilege drop）因此會拒絕啟動，所以 `artex` container 會喺 startup
crash-loop，錯誤為 `self-test failed ... Bash can create files in /app/data`。Startup 時，
server 會以 root 執行並 `chown`／`chmod` 呢啲路徑，令 uid-10001 agent executor 無法寫入；
喺 Docker Desktop 上面佢做唔到：Windows/WSL 會強制 bind mount 變成 world-writable（`0777`）
並忽略 `chown`／`chmod`；而 macOS 會以 `fakeowner` filesystem 提供，container 入面報告
`root:root 0755` 但唔會真正執行，所以 uid 10001 仍然可以建立檔案。
（呢個亦係點解 `chmod -R go-w` workaround 對 WSL 有效，但喺 Mac 上面冇用。）

加一層 `docker-compose.desktop.yml` 喺 base file 之上，將呢三個 host bind mounts 換成
Docker-managed named volumes；佢哋住喺 VM 自己嘅檔案系統，server 嘅權限收緊會真正生效，
所以 isolation 會保持**啟用**（唔使 `-dev-insecure-no-isolation`）：

如果你係遷移一個 **現有 bind-mount 部署**，而 Postgres database 已經有加密封存嘅 secrets，
請喺第一次 `up` 之前 seed named `keys` 同 `data` volumes（或者設定 `ARTEX_SECRET_KEY`），
否則 ARTEX 會因為 database 有 sealed secrets 但 `keys` volume 空白而拒絕啟動：

```bash
docker compose -f docker-compose.yml -f docker-compose.desktop.yml create artex
docker compose -f docker-compose.yml -f docker-compose.desktop.yml cp ./keys/. artex:/app/keys
docker compose -f docker-compose.yml -f docker-compose.desktop.yml cp ./data/. artex:/app/data
```

然後啟動 stack：

```bash
# 由呢個 checkout — build-only sandbox images 需要明確 build（#900）：
docker compose build artex artex-runner
docker compose --profile build-only build artex-worker artex-egress-proxy
docker compose -f docker-compose.yml -f docker-compose.desktop.yml up -d
# 或者由預先建置 image（上面遷移指令亦要改用 -f docker-compose.ghcr.yml）：
docker compose -f docker-compose.ghcr.yml -f docker-compose.desktop.yml up -d
```

之後每個 `docker compose` 指令（`logs`、`up -d artex`、`down`、`cp`）都要用同一對 `-f`：
本地 build 用 `-f docker-compose.yml -f docker-compose.desktop.yml`；預先建置 GHCR image
就用 `-f docker-compose.ghcr.yml -f docker-compose.desktop.yml`。Named volumes 會跨 rebuild
保留，但 `data` 同 `keys` 唔再可以直接喺 project path 瀏覽 — 用
`docker compose -f docker-compose.yml -f docker-compose.desktop.yml cp artex:/app/data ./data`
檢查或者備份（`/app/keys` 相同，GHCR 就將 `-f docker-compose.yml` 換成
`-f docker-compose.ghcr.yml`）。`/app/skills` 會喺 volume 第一次建立時由 image 內置 skills
seed；本地 checkout 可以用
`docker compose -f docker-compose.yml -f docker-compose.desktop.yml cp ./skills/. artex:/app/skills`
更新；冇 checkout 嘅 GHCR-only 安裝可以停止 stack（`down`）並移除 `skills` volume，令下一次
啟動由新 image 重新 seed 內置 skills，或者 bind-mount 一個 host directory 放自訂 skills。
**原生 Linux 檔案系統上面嘅 Linux 安裝唔需要呢層 overlay** — host bind mounts 會執行 POSIX
ownership 同 modes，所以預設 `docker-compose.yml` 已經通過 self-test，並將 `./data`、
`./keys` 同 `./skills` 保留喺 host。（注意：WSL2 入面嘅 Docker Engine 如果 repo 喺 `/mnt/c`
下面，會遇到同 Docker Desktop 一樣嘅 `0777` bind-mount 限制 — 可以用呢層 overlay，或者將 repo
搬去 WSL2 原生 Linux ext4 檔案系統。）

Remote MCP 可以喺 system settings 揀 `http`（Streamable HTTP）或 `sse`（legacy SSE）。
Legacy SSE servers 通常用 `GET /sse` 建立 event stream，並經 `/message?sessionId=...` 接收
JSON-RPC；請將 URL 設為 `/sse`，並傳送 `Authorization: Bearer <token>`。

<a id="optional-ghidra-static-binary-analysis"></a>
### 可選：Ghidra 靜態 binary 分析

可選 sidecar 會將 Ghidra 嘅 `analyzeHeadless` 加入內置 `ghidra_*` tools 同 `ghidra` skill：
由 run directory 上傳 binary、查詢分析進度，然後反編譯 functions、列出 strings，並為 attack
surface 排序。Binaries 只會被分析，永遠唔會被執行。

```bash
docker compose -f docker-compose.yml -f docker-compose.ghidra.yml up -d
```

可選 overlay 會喺隔離嘅 `internal: true` Compose network 上面啟動 digest-pinned
`ghidra-headless-rest` image（冇 host port、冇 outbound egress、`read_only`、`cap_drop: ALL`、
`no-new-privileges`、`pids_limit`／`mem_limit`／`cpus`），並將 `artex` 同時連到 `default` 同
`ghidra-internal`（`ARTEX_GHIDRA_URL=http://ghidra:9090`）。冇 overlay 時乜都唔變，tools 會報告
service 未設定。信任邊界、tool list、資源使用同 troubleshooting 見
[`docs/ghidra.md`](docs/ghidra.md)。

<a id="option-3-prebuilt-binaries-releases"></a>
### 方法 3：預先建置 binaries（Releases）

由 [Releases](https://github.com/BaaRai/ARTEX/releases) 下載適合你平台嘅 zip。入面有
`artex`、`start.sh`（Windows 係 `start.bat`）、`skills/` 同 `config.example.json`：

```bash
cp config.example.json config.json   # 填入 database connection
./start.sh                           # → http://localhost:8787
```

用 `start.sh`／`start.bat` 啟動，唔好直接跑 `./artex`：佢係 daemon script，程式 crash 之後會
按 backoff 重啟。想放喺背景執行：`nohup ./start.sh >artex.log 2>&1 &`。

<a id="verifying-a-release"></a>
#### 驗證 release

每個 release 都會喺 zips 旁邊附上 `SHA256SUMS` 同 CycloneDX SBOM
`artex-<tag>.cdx.json`（Linux/amd64 binary 入面嘅 Go modules、frontend `package-lock.json`、
`go.mod`／`go.sum`）。Zips 亦會帶有 GitHub build provenance attestation。喺加入呢啲附件之前
發佈嘅 release 就兩樣都冇。

```bash
sha256sum -c SHA256SUMS                           # 只下載部分 zips 就加 --ignore-missing
gh attestation verify <zip> --repo BaaRai/ARTEX   # 由呢個 repo 嘅 release workflow 建置
```

<a id="option-4-build-the-single-binary-from-source"></a>
### 方法 4：由原始碼建置單一 binary

需要 Node.js >= 20.9（建議 Node 22 LTS；frontend 使用 Next.js 16）同 Go。`./build.sh` 會
一開始就檢查 Node 版本。

```bash
cd web && npm ci && npm run build:static && cd ..
rm -rf server/webui/dist && mkdir -p server/webui && cp -r web/out server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
./start.sh
```

只有 `-tags embedui` 會將 frontend 嵌入 binary。

<a id="option-5-cross-platform-release-archives"></a>
### 方法 5：跨平台 release archives

`build.sh` 會建置並嵌入 frontend、移除 debug info，並預設為 Linux amd64/arm64、macOS
amd64/arm64 同 Windows amd64 產生 zips：

```bash
./build.sh --release
# 輸出：dist/artex-<version>-*.zip

ARTEX_TARGETS=linux/amd64,windows/amd64 ./build.sh --release
./build.sh --target linux/amd64 --upx
```

UPX 預設停用：self-extracting binaries 可能同部分 kernels、virtualization environments 或者
安全政策唔相容。確認目標 runtime 支援之後才傳 `--upx`。

---

<a id="configuration"></a>
## 設定

**Database**（`config.json`、`ARTEX_PG_DSN` 或 `ARTEX_PG_*` environment variables — 見 [外部 PostgreSQL](#external-postgresql)）：

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "yourpass",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

**LLM**：`export ANTHROPIC_API_KEY=sk-...`（或者 `OPENAI_API_KEY`），或者喺 UI 嘅
"LLM Configuration" 頁面設定；該頁面亦可以加入本地 Ollama server 作為免 key provider
（format "Ollama"，預設 base URL `http://127.0.0.1:11434/v1`）。可選：
`ARTEX_LLM_PROVIDER`（`anthropic | openai | openai-responses | ollama | bedrock-gateway`）、
`ARTEX_LLM_MODEL`、`ARTEX_LLM_BASE_URL`、`ARTEX_LLM_PROXY`。Model list 同 connection test
只會到達公共位址；要測試本地 server，請將其 exact `host:port` 加入
`ARTEX_LLM_PRIVATE_ENDPOINTS`（逗號分隔，例如 `host.docker.internal:11434`）。如果使用
自架 model，見 [docs/local-models.md](docs/local-models.md)，了解決定 task 能否以 proof 完成嘅
四個設定。

**Base URL 陷阱**：Anthropic format 要輸入 host，**唔好**加 `/v1`（例如
`https://api.anthropic.com`）；ARTEX 會附加 `/v1/messages`。OpenAI-format providers 會附加
`/chat/completions`（`openai-responses` 就係 `/responses`），所以佢哋嘅 base **要**以 `/v1`
結尾（例如 `https://api.openai.com/v1`）。

**Responses extra arguments**：如果係 **OpenAI (Responses API)** profile，可以喺
**Extra arguments (JSON)** 輸入 JSON object，為每個 request 加入 top-level fields。ARTEX 會拒絕
佢已經控制嘅 fields，包括 `store` 同 `prompt_cache_key`。例如，一個已獲批准嘅
[Daybreak Blue](https://developers.openai.com/api/docs/guides/daybreak) 專案使用
`gpt-5.6-sol`，可以輸入 `{"access_programs":{"cyber":"daybreak_blue"}}`。請由連結指南揀選
model 同 access-program 值；UI 唔會由 model 名稱推斷 program。使用 profile 之前請先測試連線。

**OpenAI-compatible gateways**：任何提供 OpenAI 風格 `/v1/chat/completions` endpoint 嘅
provider 都可以用 **OpenAI** format — 唔需要專用 format。建立 format 為 **OpenAI** 嘅 profile，
將 **Base URL** 設為 gateway 嘅 `/v1` root，貼上 key，然後按 *Model* 旁邊嘅 **↻** button，
載入 provider catalog（`GET /v1/models`）並揀 model；provider 之後新增嘅 models 會喺下一次
refresh 出現。例如，位於 `https://api.example.com/v1` 嘅 gateway 會使用佢 console 提供嘅
API key。

**Bedrock gateway**：喺 System → LLM 揀 **Bedrock gateway**，適用於曝露 Bedrock
`InvokeModel` 同 `InvokeModelWithResponseStream` 路徑、並接受 bearer-token authentication 嘅
gateway。輸入 gateway base URL（例如 `https://gateway.example.com/bedrock`）、完整 Bedrock
model ID，以及 **Bearer token** 入面嘅 token。如有需要，喺 **Custom gateway headers**
以每行一個 `Name: Value` 輸入 static headers。ARTEX 會加入
`/model/{model}/invoke`（或 `/invoke-with-response-stream`）、傳送
`anthropic_version: bedrock-2023-05-31`，並解碼 Bedrock binary event stream。InvokeModel
可以返回 Anthropic message 或者 OpenAI chat completion（`choices[].message.content`，
reasoning 喺 `message.reasoning`）；ARTEX 會將 chat completion 調整成相同 message shape，
包括以 `chat.completion.chunk` frames 到達嘅情況。如果 gateway 以 HTTP 400 拒絕 Anthropic
request body，ARTEX 會用 OpenAI chat-completion body 重試一次，之後嘅 requests 亦會保持該
format。請手動輸入 model ID；呢個 gateway format 冇 model-list operation。Token 同 custom
header values 會加密儲存喺 database，並喺 UI 只可寫入。修改 gateway URL 需要重新輸入 token，
所以已儲存 credentials 無法藉更改 URL 傳送去另一個 host。呢個 format 用於
bearer-authenticated gateways；直接使用 SigV4 credentials 嘅 AWS Bedrock 唔支援。

Environment-based setup 請設定 `ARTEX_LLM_PROVIDER=bedrock-gateway`、
`ARTEX_LLM_BASE_URL`、`ARTEX_LLM_MODEL` 同 `ARTEX_LLM_API_KEY`。可選嘅
`ARTEX_LLM_CUSTOM_HEADERS` 使用相同嘅 newline-separated `Name: Value` format。

**Task archive storage**：預設用本地磁碟。設定 `ARTEX_ARCHIVE_STORAGE=s3` 可以將 cold task
packages 儲存喺 S3-compatible bucket，並喺驗證後釋放本地 package space。現有本地 archives
仍然可用。設定、權限、完整性檢查、臨時磁碟要求同復原方法見
[Task archive storage](docs/task-archive-storage.md)。

**Concurrency**：每個 task 嘅 work agents 數量，喺 "System Settings" 設定（預設 3）。

**Untrusted-output boundary（預設開啟）**：worker、planner、chat 同 main agent 嘅 tool results
會用 nonce-tagged markers 包住，令 model 將佢哋當作資料，而唔係指示。未設定或者空白時，
boundary 會開啟；設定 `ARTEX_UNTRUSTED_BOUNDARY=0`（或者 `false`／`off`／`no`）可停用。
成本：每個 tool result 約 154 bytes，加一段 system note。

**Polling 同 failure loops**：如果 worker 重複執行相同嘅 read-only Bash 或 WebFetch call，
call 之間有 sleep，而且得到相同 response，就會暫停並等操作員輸入。相同 guard 亦涵蓋
`ExecuteExtraTool`（所有 deferred custom tool 同所有 MCP tool）以及直接 `mcp__…` call。
Signature 係 tool name 加上 parameters 嘅 canonical JSON fingerprint，所以 key 次序同空白
唔會隱藏重複；而 wrapped Bash 或 WebFetch call 會保留該 tool 原有規則。預設情況下，
response 改變會開始新 streak，連 browser reads 都係。自動分類只會用
`mcp__<server>__<tool>` 嘅 tool 部分辨認 waits 同 writes。多一個 `__` 會令 boundary 含糊，
並重設 streak。Writes（例如 `click`、`type`、`fill`、`submit`，或者 HTTP
`POST`／`PUT`／`PATCH`／`DELETE`）會中斷 streak。`SearchExtraTools`、`ask_operator`、
`record_fact` 同其他 platform tools 會繼續重設佢。預設重複三次
（`ARTEX_ANTIPOLL_REPEAT`，整數 2–100；未設定或無效就保持 3）。
設定 `ARTEX_ANTIPOLL_EXTRA_RESPONSE_HASH=0`（或者 `false`／`off`／`no`）可以只按 call
signature 計算 extra-tool reads。否則 responses 必須一致。
`ARTEX_ANTIPOLL_EXTRA_TOOLS` 係以逗號分隔嘅額外 exact tool names 或結尾有 `*` 嘅 prefixes
（`browser_*`），用於喺 `ExecuteExtraTool` 同 `mcp__…` 外面執行嘅 tools。
想覆寫自動分類，請列出完整 tool names，以逗號分隔。呢啲 lists 預設空白、唔區分大小寫，
亦唔接受 wildcards。直接 call 同 `ExecuteExtraTool` 入面嘅 tool 要用相同名稱。唔需要另外
加 `ARTEX_ANTIPOLL_EXTRA_TOOLS` entry。

```dotenv
ARTEX_ANTIPOLL_READ_TOOLS=mcp__foo__get_status
ARTEX_ANTIPOLL_WAIT_TOOLS=mcp__foo__wait
ARTEX_ANTIPOLL_MUTATE_TOOLS=mcp__foo__custom_action
```

Read 會使用正常 response check。Wait 好似 `Sleep`：佢嘅 result 就算係 `OK` 或者空字串，
都唔會取代之前嘅 read。Write 會重設 streak。如果同一個名稱出現喺多個 lists，write 會優先於
wait，wait 又優先於 read。`Bash`、`WebFetch`、`Sleep` 同保留名稱（例如 `record_fact`、
`knowledge_lookup`）嘅固定規則仍然適用。

另一個獨立 failure loop 會喺相同 call 連續三次出現相同錯誤之後暫停 worker
（`ARTEX_FAILLOOP_REPEAT`，相同預設值同範圍），而 `ExecuteExtraTool` 或 MCP failure 會以
內層 tool name 計數。兩個 knob 都唔會改變 Bash 或 WebFetch matching。

**Noise profile（預設關閉）**：`ARTEX_NOISE_PROFILE` 會調節 ARTEX 發送畀目標嘅 requests
（WebFetch、HTTP custom tools、enrich probe）。未設定或者 `off` 會維持現時行為：冇限制、
冇 cache。`quiet` = 每個 host 2 req/s（burst 4、1 in flight）、`balanced` = 5 req/s
（burst 10、2 in flight）、`aggressive` = 20 req/s（burst 40、4 in flight）。Profile 會加入
jitter、喺 429/503 時 back off（遵守 `Retry-After`、有限次數重試，只限 GET/HEAD/OPTIONS）、
將完全相同嘅 in-flight GETs 去重，並短暫 cache（60/30/10 秒；永遠唔 cache
POST/PUT/PATCH/DELETE），而且每分鐘記錄一行 per-host noise。`ARTEX_TARGET_USER_AGENT` 會為
本身冇 User-Agent 嘅 target requests 設定一個。開咗 traffic capture 時，使用 proxy 嘅 Bash
commands（curl、wget、python-requests）亦會由同一 rate 同 jitter 按 host 調節，並計入相同嘅
per-host lines。In-flight caps、retries 同 cache 只適用於 ARTEX 自己嘅 requests。呢個係
best effort，唔係保安邊界。Nmap 等 raw scanners 唔會受到調節，繞過 proxy 嘅 command
（`--noproxy`、移除 proxy variable）亦唔會。關閉 capture 時，Bash 啟動嘅任何嘢都唔會調節。
Low-and-slow prompt block 喺所有情況都會提供 rate flags。
System settings 入面嘅 **Target noise** card 會喺 runtime 設定 profile（唔使重啟），並顯示
per-host counters；儲存之後，該設定會優先於 `ARTEX_NOISE_PROFILE`。

**Target backoff 同 sterile sweeps（預設開啟，配合 traffic capture）**：無論 noise profile
係乜，如果 host 對 proxied request 回覆 rate limit（429、503 加 `Retry-After`、bot check），
就會暫停（`Retry-After`，最多 30 秒），然後一次只發一個 request，並喺 host 正常回覆後恢復全速。
`ARTEX_TARGET_BACKOFF=off` 會停用。如果 worker 對一個 host 嘅唔同 paths 連續收到 400
「not found」回覆，而且冇發現任何新 route，佢嘅 Bash result 會講明；去到 1600 次就會停止 command。
新 route 會令計數重新開始。如果 host 對每個未知 path 都回覆同一頁，亦會當作「not found」。
`ARTEX_NOT_FOUND_STORM` 會設定 400 門檻，`off` 就關閉偵測。

**CTF／lab mode（每個 task 可選）**：`"task_mode": "ctf"`，或者 task form 入面嘅
**CTF / lab**，會為一個位於你擁有嘅隔離目標上面嘅 task 關閉 production target pacing rules。
Scope、network policy、credential handling 同 sandbox 會保持。見
[docs/ctf-mode.md](docs/ctf-mode.md)。

**Tool hints（預設開啟，配合 traffic capture）**：當 worker 喺 Bash 手動做一件已有 compiled
tool 可以準確做到嘅事，command result 會指出該 tool。同一個 endpoint 上面被 WAF 拒絕嘅三個
唔同 requests（403/406）會指向 RawHTTP `waf_differential`；同一個會變嘅 request 嘅並行副本，
或者對 `/redeem`、`/transfer` 等 route 嘅三個會變 requests，會指向 RaceHTTP；同一個 request
入面手寫互相衝突嘅 framing（`Transfer-Encoding` 配 `Content-Length`，或者兩者任何一個出現
兩次）會指向 RawHTTP `desync_probe`。每個 hint 每個 intent 只會畀一次（WAF 就每個 endpoint
一次），而且永遠唔會停止 command。`ARTEX_BASH_PREEMPT_REPEAT=off` 會連 loop detection 一齊
關閉 hints。

**DNS enrichment egress（自己嘅邊界）**：async enrichment engine 會直接查 DNS，唔會經
recording proxy，所以已設定嘅 HTTP proxy 唔會攜帶或者隱藏嗰啲 lookups。
`ARTEX_DNS_RESOLVERS` 揀選 resolvers：未設定就用 deployment 嘅 `/etc/resolv.conf`；
`off` 停用 DNS enrichment；以逗號分隔嘅 `IP`、`IP:port` 或 `host:port` 清單就會限制只用呢啲
resolvers。冇可用 resolver 時，enrichment 會保持停用，而唔會 fallback 去 public resolver。

**Scanner User-Agent（每個 task 可選）** 會為支援嘅 target requests 加入穩定嘅 ARTEX
User-Agent，方便防禦者將請求和已批准評估關聯。見
[設定及 WAF triage 指南](docs/scanner-user-agent.md)。

**Low-and-slow agent guidance（預設關閉）**：設定 noise profile 之後，planner、worker、
main agent 同 chat agents 會收到一段由程式控制嘅 prompt block，內容包括 profile 嘅 per-host
limits，以及已安裝 scanners 嘅精確 rate／delay flags。佢會指示 agents 一次只測試一個 host、
喺 429/503 時 back off，並且永遠唔好為趕 deadline 而提高 rate。

**Run budgets（預設關閉）**：`ARTEX_TASK_BUDGET_TOKENS`／`ARTEX_TASK_BUDGET_TURNS` 限制 task
總開支（planner rounds 同 workers）；`ARTEX_INTENT_BUDGET_TOKENS`／`ARTEX_INTENT_BUDGET_TURNS`
限制一次 worker run。未設定或 `0` 代表無限。如果剩餘 task budget 唔夠涵蓋 worker 預估成本
（已完成 workers 嘅平均，否則 50,000 tokens 同 10 turns），就唔會啟動 worker。接近
wrap-up reserve（5% 同 20,000 tokens 之中較大者，以及 2 turns）時，task 會進入強制 wrap-up：
planner 會寫 summary 同 final goal judgment，workers 只可以寫回。之後如果 goals 已滿足，
task 會以 `done` 完結，否則 `timeout`。只有剩餘 budget 足以涵蓋 planner estimate 同下一個
worker 時，才會開始正常 planner round；一旦開支超出 task budget 加 reserve，最後 planner
round 會被略過，task 會在冇 final goal judgment 下結算（`timeout`）。實際最低要求：低於
50,000 tokens 唔會啟動 worker；50,000–70,000 通常只夠一個 worker 然後 wrap-up；真正探索
請揀遠高於 70,000。Planner、worker、judge 同 compactor 喺 `llm_usage` 嘅 rows 會喺建立
ledger 時計返入 cap，包括重啟之後以及 revived run 放棄 ledger 之後。已還原而又身處
wrap-up reserve 嘅 task 唔會再得到 worker：只剩該 reserve，run 會 wrap up。由 agent tools
（`set_goals`、`add_intent`）自動 revival 會拒絕 timed-out、settling 同 budget-exhausted
tasks；只要冇 run budget 耗盡，操作員由 console 或 chat 手動 resume 仍然有效。
Chat、goal decomposition 同 side questions 會儲存喺同一個 task，但唔計入預算。
Per-worker average 唔會還原（usage rows 冇 run boundary），所以 estimate 會由預設值開始，
直到本 process 入面有 worker 完成為止。

**World model sidecar（預設關閉）**：`ARTEX_JEPA_MODE`（`off | shadow | active`）讓 panel
要求可選 `artex-jepa` sidecar 為 task 嘅 recording proxy 擷取流量評分，評分來自無秘密嘅
結構描述。佢永遠唔會擴大 scope 或者禁止 request，而 slow 或 dead sidecar 亦永遠唔會阻擋
task。Model 一開始未訓練：用 `ARTEX_JEPA_RECORD=true` 記錄 transitions 並先訓練，或者下載已
發佈 checkpoint。用 `docker-compose.jepa.yml` overlay（或 Helm 嘅 `jepa.enabled`）啟動；
見 [docs/jepa.md](docs/jepa.md)。

**常用 flags**：`./start.sh -addr :8787 -proxy :8788`（`-addr` frontend／API，`-proxy` traffic
recording proxy）。

<a id="external-postgresql"></a>
### 外部 PostgreSQL

ARTEX 已經支援外部 PostgreSQL 16+ instance — `docker-compose.yml` 入面嘅 `postgres` service
只係 bundled 預設值。由於 database 係 startup configuration，亦係系統單一真實來源，UI 冇
runtime database switcher：要指向另一個 instance，請改 environment variables 然後重啟 server。

可以用完整 connection string 或者個別部分設定連線：

- **`ARTEX_PG_DSN`**：完整 PostgreSQL connection URL（例如
  `postgres://artex:pass@db.example.internal:5432/artex?sslmode=require`）。設定咗就會優先於
  `ARTEX_PG_*` variables，而 username 或 password 入面任何 URL-special characters 要由你負責
  percent-encode。
- **`ARTEX_PG_*` parts**（當密碼包含 `/`、`?`、`%`、`@`、`:` 或空格時建議用 —
  ARTEX 會 percent-encode username 同 password，並喺 startup 由 environment 移除
  `ARTEX_PG_PASSWORD`）：
  - `ARTEX_PG_HOST` — PostgreSQL host
  - `ARTEX_PG_PORT` — PostgreSQL port（預設 `5432`）
  - `ARTEX_PG_USER` — database user
  - `ARTEX_PG_PASSWORD` — database password（原始值，唔係 URL-encoded）
  - `ARTEX_PG_DBNAME` — database name
  - `ARTEX_PG_SSLMODE` — TLS mode（`disable`、`require`、`verify-ca`、`verify-full`）

<a id="compose-without-the-bundled-postgres-service"></a>
#### 唔用 bundled `postgres` service 嘅 Compose

想用 Docker Compose 對外部 PostgreSQL server 執行 ARTEX，請由 `docker-compose.yml` 移除
`postgres` service、`depends_on` block 同 `pgdata` volume，並將 `artex` 指向你嘅 database：

```yaml
services:
  artex:
    image: ghcr.io/baarai/artex:latest
    security_opt:
      - "no-new-privileges:true"
    environment:
      # Option A: 個別部分（建議；會 percent-encode 特殊字元）
      ARTEX_PG_HOST: ${ARTEX_PG_HOST:?Set ARTEX_PG_HOST in .env}
      ARTEX_PG_PORT: ${ARTEX_PG_PORT:-5432}
      ARTEX_PG_USER: ${ARTEX_PG_USER:-artex}
      ARTEX_PG_PASSWORD: ${ARTEX_PG_PASSWORD:?Set ARTEX_PG_PASSWORD in .env}
      ARTEX_PG_DBNAME: ${ARTEX_PG_DBNAME:-artex}
      ARTEX_PG_SSLMODE: ${ARTEX_PG_SSLMODE:-require}
      # Option B: 完整 DSN（設定後會覆寫 ARTEX_PG_*）
      # ARTEX_PG_DSN: ${ARTEX_PG_DSN}
      ARTEX_JWT_KEY_DIR: /app/keys
    ports:
      - "${ARTEX_BIND_ADDR:-127.0.0.1}:8787:8787"
      - "127.0.0.1:8788:8788"
    volumes:
      - ./data:/app/data
      - ./keys:/app/keys
    restart: unless-stopped
```

<a id="local-disk-usage-data"></a>
#### 本地磁碟使用量（`data/`）

將 PostgreSQL 搬去外部 host **唔會**令 runtime `data/` directory 離開本地磁碟。`data/` 仍然
會儲存 spilled HTTP／TCP traffic blobs（`data/traffic/_blobs`）、LLM transcripts、task
working files 同本地 task archives，所以如果 `data/` 喺細 volume 上面，高負載仍然可能填滿
host 磁碟。請將 `data/` 掛載到容量合適嘅 volume，並考慮設定 `ARTEX_ARCHIVE_STORAGE=s3`
（見 [Task archive storage](docs/task-archive-storage.md)），將 cold task archives 轉移到
object storage。

<a id="reverse-proxy-deployment-https--exposing-only-443"></a>
### Reverse proxy 部署（HTTPS／只公開 443）

Frontend、API 同 SSE stream 共用 port 8787（binary 預設監聽 `127.0.0.1:8787`；Docker
container 發佈到 `127.0.0.1`），而 activity stream 預設同源，所以**唔需要
`NEXT_PUBLIC_SSE_BASE`**：公開 443，8787 保持內部就得。

SSE 會維持長時間連線並持續推送，所以 proxy **必須停用 buffering**；否則瀏覽器會連接但永遠
收唔到 events。

先 redirect 普通 HTTP，令 bookmark 咗嘅 `http://` URL 永遠唔會未加密到達 app：

```nginx
server {
    listen 80;
    server_name your.domain.com;
    return 301 https://$host$request_uri;
}
```

然後 TLS server：

```nginx
server {
    listen 443 ssl;
    server_name your.domain.com;
    # ssl_certificate / ssl_certificate_key ...

    location / {
        # 512 MiB combined file limit 加上 1 MiB multipart metadata。
        client_max_body_size 513m;
        proxy_request_buffering off;

        proxy_pass http://127.0.0.1:8787;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;

        # SSE 必要設定：停 buffering、長 timeout、HTTP/1.1
        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 3600s;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
    }
}
```

**Proxy 後面嘅登入 rate limit**：登入每個 client IP 每分鐘允許 10 次嘗試。放喺 proxy 後面時，
所有 request 都嚟自 proxy 地址，所以冇進一步設定嘅話，所有用戶會共用同一 budget；攻擊者
失敗 10 次登入就可以令所有人（包括 admin）被封鎖最多 15 分鐘。保留 `X-Forwarded-For` 一行，
並將 `ARTEX_TRUSTED_PROXIES`（逗號分隔 CIDRs，預設空白）設為 ARTEX 見到 proxy 連入嚟嘅地址：

- **nginx 同 ARTEX 都喺 host 上面**（binary、`./start.sh`）：peer 係 `127.0.0.1`；用
  `ARTEX_TRUSTED_PROXIES=127.0.0.1/32` 啟動 ARTEX。
- **nginx 喺 host，ARTEX 喺 Docker**（`docker-compose.yml`）：連線會由 Docker bridge gateway
  （`172.x` 地址）到達 container，而唔係 `127.0.0.1`。用
  `docker network inspect artex_default --format '{{(index .IPAM.Config 0).Gateway}}'`
  搵佢（network 係 `<project directory>_default`），將 `ARTEX_TRUSTED_PROXIES=<gateway>/32`
  放入 `.env`，然後執行 `docker compose up -d`。

對於清單入面嘅 peer，ARTEX 會由右邊讀 `X-Forwarded-For`，並取第一個唔係 trusted proxy 嘅
address；其他 peer 嘅 header 會被忽略。只可以信任你自己運行嘅 proxies：trusted peer 可以
聲稱任何 client address。

**保安 headers**：每個 response 都會帶 `X-Content-Type-Options: nosniff`、same-origin
referrer policy，以及 `frame-ancestors 'self'` CSP；console documents 另外會有
`Permissions-Policy` 同 COOP/CORP。只有當 request 已知係 HTTPS（直接 TLS，或者嚟自 trusted
proxy 嘅 `X-Forwarded-Proto: https`）時，才會傳送 `Strict-Transport-Security`。上面相同清單
會啟用佢，所以前端有 nginx 時，設定 `ARTEX_TRUSTED_PROXIES` 之後，443 server 就會回覆 HSTS。

**嵌入 console**：設定 `ARTEX_FRAME_ANCESTORS` 為以逗號分隔嘅 HTTPS parent origins
（例如 `https://console.example.com`），讓 control plane 可以喺 iframe 顯示 console。
清單非空時，CSP `frame-ancestors` 會帶呢啲 origins，並省略 `X-Frame-Options`。空白（預設）
會保留 `frame-ancestors 'self'` 同 `X-Frame-Options: SAMEORIGIN`。只可以列出你控制嘅
origins：其中一個 origin 上面嘅頁面可以用已登入操作員 session frame console。Plain HTTP
唔會被接受（CSP 亦會配對其 HTTPS upgrade）。

> 只有當 SSE 需要同頁面唔同 origin（例如專用 subdomain）時，才應該喺 **build time** 設定
> `NEXT_PUBLIC_SSE_BASE`（佢會喺 `next build` 期間烘入 static bundle；container runtime
> 設定冇效）。

---

<a id="operations"></a>
## 操作

<a id="troubleshooting-an-empty-tool-call"></a>
### 排解空嘅 tool call

喺 task 嘅 session transcript，展開受影響嘅 tool call，並比較 **Command** 同 **Output**。
`UNTRUSTED_OUTPUT` markers 會標示 tool output 周圍嘅 boundary。佢哋係預期存在，排解期間應該
保持啟用。

- **Command 顯示 `{}`。** 已記錄 tool input 係空 JSON object。對需要 command 嘅 tool 嚟講，
  即係 command argument 缺失。請檢查產生 call 嘅 model 同版本。
- **Command 顯示 `(empty)` 或 `(failed to load)`。** Transcript 冇 input detail 可以顯示，
  或者無法擷取。如果 session record 包含 command，請將呢個差異包括喺報告。
- **Output 顯示 `[]`。** 呢個係已記錄 result body。判斷實際執行咗乜之前，請分別檢查該 row
  嘅 success／failure indicator 同 input。

如果問題重複發生，請分享 ARTEX 版本或 commit、model 同版本，以及受影響 input 同 result 嘅
已清除敏感資料節錄。分享前請移除憑證、目標資料同其他敏感內容。

<a id="reviewing-a-published-vulnerability-advisory"></a>
### 審閱已發佈漏洞 advisory

CVE 同 GHSA 審閱流程見
[Reviewing a published vulnerability advisory](docs/operator-advisory-review.md)。

<a id="backups"></a>
### 備份

`scripts/backup.sh` 會 dump Postgres database（並可選 data directory），輸出有 timestamp，
並會 rotation：

```bash
scripts/backup.sh --with-data          # db dump + host data/ archive，保留 14 份
scripts/backup.sh --keep 7             # 只備份 db，保留 7 份
```

> **使用 `docker-compose.desktop.yml`（named volumes）時：** `--with-data` 會 archive host
> `./data` directory，而唔係 Docker-managed `data` volume。請直接用
> `docker compose -f docker-compose.yml -f docker-compose.desktop.yml cp artex:/app/data ./data`
> 備份 named volume（GHCR 就改用 `-f docker-compose.ghcr.yml -f docker-compose.desktop.yml`），
> 或者用
> `docker run --rm -v <project>_data:/from:ro -v "$PWD/backups":/to alpine tar -czf /to/artex-data.tar.gz -C /from .`
> archive 佢（`<project>_data` 係 Compose project 嘅 `data` volume — 用
> `docker compose -f docker-compose.yml -f docker-compose.desktop.yml config --volumes` 同
> `docker volume ls` 檢查 volume names；project 嘅 `keys` volume 亦要用相同方法備份）。

當 `postgres` service 正在運行而且目標 database 係空白，可以還原 dump：

```bash
gunzip -c backups/artex-db-<timestamp>.sql.gz | docker compose exec -T postgres \
  sh -c 'exec psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
```

已儲存 secrets（LLM API keys、proxies 同 gateway custom headers、MCP env、task credentials、
notification channel config、chat bot token、Brave／Tavily search keys、web search 同 global
proxies、custom tools execution spec、capture-proxy rewrite rules）會用 `keys/secret.key`
（首次啟動時產生、mode 0600，放喺 `jwt.key` 旁邊）加密儲存喺 database。
**冇呢條 key 嘅 database backup 無法還原嗰啲 secrets**：請將 `keys/` 同 dump 分開備份。
冇 persistent disk 嘅部署要設定 `ARTEX_SECRET_KEY`（32 bytes，base64 或 hex，例如
`openssl rand -base64 32`）。當 database 有加密封存 secrets 但冇可用 key，ARTEX 會拒絕啟動。

每日 cron 例子（03:20，operator crontab）：

```
20 3 * * * cd /path/to/ARTEX && scripts/backup.sh --with-data >> backups/backup.log 2>&1
```

<a id="updating-and-upgrading"></a>
### 更新同升級

> 升級會替換程式，但永遠唔會掂資料：Postgres volume `pgdata`、`./data`（traffic index、
> task files、transcripts）、`./keys`（`jwt.key`、`secret.key`）同 `./skills` 都會保留。
> **唔需要手動 database step**：每次啟動 ARTEX 都會先套用內嵌 `schema.sql` baseline，然後
> 按次序套用 `db/migrations/` 入面任何 pending numbered migration，每個 migration 各自喺一個
> transaction 執行。重啟新 binary 就係升級。升級前請備份 `./data`、`keys/` 同 database。

> **喺 [Docker Desktop overlay](#docker-desktop-on-windows-and-macos)（Windows／macOS）上面**，
> `data`、`keys` 同 `skills` 係 named volumes，而唔係 host directories。`data` 同 `keys`
> 會以相同方式跨升級保留，但 `skills` volume 只有第一次建立時才會由 image seed，所以較新
> image 更新咗嘅內置 skills 唔會到達現有 volume。升級之後，可以喺本地 checkout 用
> `docker compose -f docker-compose.yml -f docker-compose.desktop.yml cp ./skills/. artex:/app/skills`
> 更新；或者，對冇 checkout 嘅 GHCR 安裝，先停止 stack
> （`docker compose -f docker-compose.ghcr.yml -f docker-compose.desktop.yml down`，本地 build
> 就用 `-f docker-compose.yml`），再移除 volume（`docker volume rm <project>_skills`，並用
> `docker compose ... config --volumes`／`docker volume ls` 檢查 project 嘅 volume name），
> 令下次啟動由新 image 重新 seed 內置 skills（另一選擇係 bind-mount 一個 host directory
> 放自訂 skills）。

**Update banner（可選，預設關閉）**：用 `ARTEX_UPDATE_CHECK=1` 啟動 ARTEX，會向公開 GitHub
releases API 查詢最新 tag，最多每 24 小時一次（cache 喺記憶體；失敗檢查喺該 window 內唔會
重試）。如果有較新 release，web UI 會顯示可關閉嘅 strip，連去 Releases。Request 只會傳送
`User-Agent: artex-update-check`。未設定時，ARTEX 唔會發出 update request，亦唔會顯示 banner。

<a id="upgrading-from-a-clone-made-before-2026-10-23"></a>
#### 由 2026-10-23 之前建立嘅 clone 升級

Repository history 喺嗰日被改寫，以移除 commit metadata 入面一個個人電郵地址。喺嗰日之前
建立嘅 clone 無法 fast-forward，而 `./update.sh` 而家會停止，唔會靜靜咁 rebuild 過時程式碼。
請做一次復原，然後正常升級：

```bash
git stash                 # 只有你有本地改動時才做
git fetch origin
git reset --hard origin/main
git stash pop             # 只有你 stash 過才做
```

你嘅資料唔受影響：`./data`、`pgdata` volume 同 `./skills` 都唔屬於 git history。

<a id="option-1-one-click-update-script"></a>
#### 方法 1：一鍵 update script

```bash
cd ARTEX
./update.sh
```

Script 可以選擇性執行 `git pull`，然後提供 **① Docker update**（重建 panel、runner 同
sandbox images，再 recreate `artex` 同 `artex-runner`）或者 **② local build update**（重建
frontend static assets，再重新 compile `./artex`；要重啟 process 才生效）。

<a id="option-2-docker-compose-or-ghcr-image"></a>
#### 方法 2：Docker（Compose 或 GHCR image）

```bash
cd ARTEX
git pull
docker compose build artex artex-runner
docker compose --profile build-only build artex-worker artex-egress-proxy
docker compose up -d artex artex-runner
docker image prune -f            # 可選
```

`--profile build-only` build 會令 per-task sandbox images 跟隨 checkout 更新，同 `./update.sh`
做法一樣；冇佢嘅話，如果 pull 改動咗 `Dockerfile.worker` 或 `Dockerfile.egress-proxy`，
運行中 stack 會繼續使用舊 images（#900）。

如果你直接運行預先建置 `ghcr.io/baarai/artex` container，請 pull 新 tag
（`docker pull ghcr.io/baarai/artex:latest` 或者固定 `:v<version>`），並用相同
`/app/data` 同 `/app/keys` mounts recreate container。如果係用預先建置 Compose stack，更新指令係：

```bash
docker compose -f docker-compose.ghcr.yml --profile build-only pull
docker compose -f docker-compose.ghcr.yml up -d
```

<a id="option-3-prebuilt-binaries"></a>
#### 方法 3：預先建置 binaries

下載新 zip、停止舊 process、覆寫 `artex` 同 `skills/`（保留 `config.json` 同 `data/`），
然後重啟：

```bash
cp -r <extracted dir>/skills ./ && cp <extracted dir>/artex ./
./start.sh
```

<a id="option-4-build-from-source"></a>
#### 方法 4：由原始碼 build

```bash
git pull
cd web && npm ci && npm run build:static && cd ..
rm -rf server/webui/dist && mkdir -p server/webui && cp -r web/out server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
# 重啟 ./start.sh
```

---

<a id="development"></a>
## 開發

```bash
./dev.sh    # backend(:8787) + traffic proxy(:8788) + frontend next dev(:5173) → http://localhost:5173
```

- Backend：`go run ./cmd/artex`（冇 `-tags embedui` 就唔會嵌入 frontend）
- Frontend：`cd web && npm run dev`（`/api` 會 reverse-proxy 去 backend，有 hot reload）
- Tests：`go test ./...`
- 本地重現快速 CI checks：`./scripts/verify.sh`（加 `--full` 執行 `-race` 同 static web build；
  加 `--security` 執行 `govulncheck`）
- 保安掃描：安裝 `govulncheck` 然後執行 `./scripts/verify.sh --security`（CI 每次 push 同 pull
  request 都會執行）
- Mock preview（冇 backend）：`cd web && NEXT_PUBLIC_MOCK=1 npm run dev`

---

<a id="architecture"></a>
## 架構

ARTEX 係一個 **由 LLM 多 agent 驅動嘅自主滲透測試系統**：Go monolith backend（內嵌 Next.js
UI）加 PostgreSQL。Agent 能力嚟自 [`norma`](https://github.com/Autumn-27/norma) SDK
（`agentcore`／`tool`／`permission`／`harness`／`memory`／`transcript`）。核心係
**雙圖架構**，加上兩個自主機制：**workers 之間嘅 process-level information exchange**
同 **planner 嘅多輪共享 todolist**。

```mermaid
flowchart TB
  subgraph FE["Frontend Next.js (go:embed embedded single binary)"]
    UI["Dashboard · Tasks · Assets · Coverage graph · Traffic · Workspace · System settings"]
  end
  subgraph SRV["server (Go net/http)"]
    API["REST /api/*  JWT auth  SSE"]
    ENG["engine scheduling loop"]
    MGR["Manager  task/engine/store lifecycle"]
  end
  subgraph AG["agent (norma SDK)"]
    GO["goals  goal decomposition + scope extraction"]
    PL["planner  the planner (sole intent generator)"]
    WK["worker  executor ×N"]
    MA["mainagent  human-in-the-loop"]
  end
  subgraph DB["PostgreSQL"]
    AGRAPH["Asset graph  assets / companies / task_scope"]
    EGRAPH["Exploration graph  exploration_nodes / anchors / activity"]
  end
  subgraph SUB["Supporting subsystems"]
    PROXY["Traffic recording proxy  MITM + CA tracing"]
    GUARD["guard / intercept  tool approval gate"]
    ENR["enrich  DNS / HTTP async enrichment"]
    EXT["MCP · skills · memory · report"]
  end

  UI -->|HTTP| API
  API --> MGR --> ENG
  ENG --> PL
  ENG --> WK
  API --> MA
  API --> GO
  PL --> DB
  WK --> DB
  MA --> DB
  GO --> DB
  WK -->|"Bash / HTTP fully traced"| PROXY
  WK --> GUARD
  WK --> ENR
  PL -.-> EXT
  WK -.-> EXT
  MA -.-> EXT
```

| 層 | 職責 |
| --- | --- |
| **Frontend** | 經 `go:embed` 嵌入嘅 Next.js static export；tasks、assets、exploration 同 coverage graphs、traffic、human-in-the-loop chat |
| **server** | `net/http` routing、JWT auth、SSE；`Manager` 擁有 tasks、engines 同 DB stores |
| **engine** | 每個 task 一個 `plannerLoop` 加 N 個 worker goroutines；intent claiming、timeout／pause／drain |
| **agent** | goals／planner／worker／mainagent；`ToolSet` 將雙圖曝露成 LLM tools |
| **db** | PostgreSQL persistence（pgx）；startup 時套用內嵌 schema 同 numbered migrations |
| **Supporting** | Recording MITM proxy、approval gate、async enrichment、MCP／skills／memory／report |

想睇程式碼層面嘅地圖（執行流程、信任邊界、決策），見
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)；startup、configuration precedence、backup 同 key
rotation 見 [docs/OPS.md](docs/OPS.md)。

---

<a id="security"></a>
## 保安

請經 GitHub Security Advisories 私下回報漏洞；見 [SECURITY.zh-HK.md](SECURITY.zh-HK.md)。

營運保安特性：

- **靜態 secrets**：LLM keys／proxies／gateway headers、MCP environment、task credentials、
  notification config、chat bot token、search keys、proxies、custom-tool execution specs、
  capture-proxy rewrite rules 同 traffic evidence snapshots 會用 AES-256-GCM 加密，
  key 係 `keys/secret.key`（或者 `ARTEX_SECRET_KEY`）。當有加密資料但冇可用 key 時，
  ARTEX 會拒絕啟動。
- **首次認領**：`/setup` 需要 startup 印出嘅一次性 token；UI 預設綁定 `127.0.0.1`。
- **登入保護**：每個 client IP 每分鐘 10 次嘗試，並用 `ARTEX_TRUSTED_PROXIES` 喺 reverse
  proxy 後面正確識別 client。
- **Untrusted tool output**：每個 agent 預設都會將 tool output 框成資料（prompt-injection
  boundary）。
- **Release integrity**：release archives 有 SHA-256 sums、CycloneDX SBOM 同 GitHub build
  provenance attestations。

---

<a id="about-this-project"></a>
## 關於本專案

呢個 repository 係 ARTEX 嘅積極維護社群延續版本，原版由 [Autumn-27](https://github.com/Autumn-27)
建立。佢同原版有自己嘅功能同修正，記錄喺 [CHANGELOG.md](CHANGELOG.md)，並沿用相同 AGPL-3.0
授權。原本嘅 repository 已經唔再公開，所以該連結指向作者個人檔案。

---

<a id="references-and-prior-art"></a>
## 參考及先前作品

- [Cairn](https://github.com/oritera/Cairn)
- Approval-details UI 靈感嚟自 [AegisHook](https://github.com/RuoJi6/AegisHook)

---

<a id="license-and-disclaimer"></a>
## 授權及免責聲明

<a id="open-source-license"></a>
### 開源授權

本專案以 **GNU Affero General Public License v3.0（AGPL-3.0）** 授權；完整條款見
[LICENSE](LICENSE) 檔案。

任何人都可以使用、修改同散佈呢個專案，但**衍生作品亦必須以 AGPL-3.0 開源**；尤其係，
**如果你修改咗呢個專案並透過網絡提供畀用戶（例如作為網上服務），你必須向嗰啲用戶提供相應嘅
完整源代碼**。

> **重要**：開源授權唔會限制軟件點樣被使用。下面嘅使用限制同免責聲明係維護者附加嘅條款。

**ARTEX 係攻擊性保安工具。只可以對你擁有、或者你明確獲授權測試嘅系統使用（你自己嘅實驗室、
你組織嘅資產，或者 bug bounty／漏洞披露計劃已公開範圍同 engagement rules 之內嘅目標）。
任何未獲授權嘅使用都會違反呢啲條款。**

<a id="permitted-use"></a>
### 允許使用

- 閱讀、學習同研究本專案源代碼；
- 對你擁有嘅系統或者隔離實驗室環境執行；
- 對獲授權嘅 bug bounty／漏洞披露目標執行，並遵守其公開範圍同 engagement rules；
- 學術研究同 code review。

<a id="prohibited-actions"></a>
### 禁止行為

- 未經網站、網上服務或者聯網系統擁有者明確授權，就掃描、探測、利用或者攻擊佢；
- 喺計劃公開範圍以外測試，或者違反其 engagement rules；
- 非法入侵、資料盜竊、勒索、denial of service，或者任何破壞性或犯罪活動；
- 任何違反你所屬國家或地區法律法規嘅使用。

<a id="compliance-responsibility"></a>
### 合規責任

用戶必須遵守所屬國家或地區有關網絡安全、資料保護同電腦罪行嘅所有法律法規。
**使用本工具所產生嘅所有法律責任同後果，均由用戶承擔。**

<a id="disclaimer"></a>
### 免責聲明

本專案按「現狀」提供，不附任何明示或隱含保證。作者及貢獻者毋須為使用本工具（無論使用正確與否）
所造成嘅任何直接或間接損失、資料損失、系統損壞或法律糾紛負責。
**下載、安裝或使用本專案，即表示你已閱讀、理解並同意上述全部條款。**

<a id="container-sandbox-artex_sandboxrequired-default"></a>
## Container Sandbox（`ARTEX_SANDBOX=required` 預設）

> **Breaking change：** `ARTEX_SANDBOX` 預設係 `required`。Agent commands
> （`Bash`、shell、custom command／script tools）會經 `artex-runner` 喺每個 task 即棄嘅
> `artex-worker` containers 入面執行，而唔係喺 panel container。如果 `artex-runner` 不可用，
> ARTEX 會拒絕啟動 tasks，並暫停正在運行嘅 tasks，冇本地 fallback。想喺本地開發明確退出，
> 請設定 `ARTEX_SANDBOX=off`（會喺 startup 印出明顯 banner，並將 `sandbox=off` 寫入每個
> task 嘅 event log）。

Runner、worker 同 proxy services 係 `docker-compose.yml` 同 GHCR compose file 嘅一部分。
`install.sh` 同 `update.sh` 會產生 `ARTEX_RUNNER_TOKEN` 並 build 呢三個 images：

```bash
./install.sh          # 首次安裝
./update.sh           # 現有 checkout
```

由 source checkout 手動執行：

```bash
# 喺 .env 設定一次 ARTEX_RUNNER_TOKEN：將下一個指令印出嘅值貼喺
# ARTEX_RUNNER_TOKEN= 後面。Compose 唔會執行喺 .env 搵到嘅 command。
openssl rand -hex 32
docker compose build artex artex-runner
docker compose --profile build-only build artex-worker artex-egress-proxy
docker compose up -d
```

好似 `ARTEX_RUNNER_TOKEN=$(openssl rand -hex 32)` 咁嘅 `.env` 一行，會令嗰啲字元本身成為
token，而且每次安裝都一樣。Panel 同 `artex-runner` 會拒絕以包含 `$(` 或 `${` 嘅 token 啟動。

由已發佈 images 啟動：

```bash
# ARTEX_RUNNER_TOKEN 必須喺 .env 設定。
docker compose -f docker-compose.ghcr.yml --profile build-only pull
docker compose -f docker-compose.ghcr.yml up -d
```

`docker-compose.sandbox.yml` 仍然作為現有 commands 嘅兼容 overlay；但已經唔再需要。

Runner API、per-task internal network、HTTP／SOCKS5 egress allowlist proxy 同保安邊界見
[`docs/SANDBOX.md`](docs/SANDBOX.md)。
