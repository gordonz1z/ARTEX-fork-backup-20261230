# 為 ARTEX 作出貢獻

[English](CONTRIBUTING.md) · [Deutsch](CONTRIBUTING.de.md) · [日本語](CONTRIBUTING.ja.md) · [Русский](CONTRIBUTING.ru.md) · [繁體中文（香港）](CONTRIBUTING.zh-HK.md)

> 本文件是 [CONTRIBUTING.md](CONTRIBUTING.md) 的繁體中文（香港）譯本。如有差異，以英文原文為準。

## 第一次貢獻

- **分享意見。** 喺 [open issues](https://github.com/BaaRai/ARTEX/issues) 睇下有冇相同問題或建議，再喺嗰度補充新資料。如果係新構思，請講清楚你想達成乜嘢，以及點樣可以令件事更容易做。
- **報告問題。** 請提供簡短重現步驟及相關環境。如果係 UI 問題，已清除敏感資料嘅截圖同瀏覽器版本會好有幫助。發佈前請移除憑證、私人 URL 同敏感 task 資料。
- **報告保安問題。** 唔好為漏洞開公開 issue；請跟 [SECURITY.zh-HK.md](SECURITY.zh-HK.md) 私下報告。
- **提交小型改動。** 文件修正或者針對性 UI 改善都係好嘅起步點。先睇 [open pull requests](https://github.com/BaaRai/ARTEX/pulls) 有冇重疊工作，並喺 PR 引用相關 issue，方便讀者搵到討論。

## Pull Requests

- **每位貢獻者最多同時有 7 個 open pull request。** 儲存庫會用 GitHub 嘅 pull request 建立上限執行呢條規則，draft 都計在內：到咗上限，就要先關閉或者合併其中一個，才可再開另一個。審核係人手逐項改動處理，一次過交太多會令隊列無法管理，連你自己在內所有人都會等得更耐。如果仲有其他改動排緊隊，請開一個 issue 列出全部，然後等目前嘅 PR 完成審核。
- **每個 PR 只做一個聚焦改動。** 如果改動有互相獨立嘅部分，請拆成少量 PR，並喺每個描述講清楚其他部分依賴乜嘢。
- **令每個 PR 都易於審核。** 請拆分獨立部分，並喺描述交代依賴關係。目標係每個 PR 有一個連貫改動，而唔係隨便定一個行數上限。大型機械式改動（本地化檔案、文件、產生嘅程式碼、測試 fixture）如果有效果相同嘅 key 校驗、schema 檢查或者測試驗證，就冇問題；但要講清楚你點樣驗證。如果 PR 太大，無法可靠審核或稽核，就會加上 `feature` label 暫時擱置，並要求你按子系統拆開。審核單位係 PR，而唔係整個功能。
- **保安、並行同資料庫改動要保持細小。** 呢類改動會逐行審核，合併前仲會有自動化稽核；請及早拆分，並將高風險部分隔離。
- **每個 PR 都會得到第一次回覆。** 被擱置嘅 PR 會保持開啟；處理咗拆分要求之後，可以再要求審核。重複或者已被取代嘅 PR 會關閉，並會寫明原因及取代佢嘅 PR 編號。
- **重疊工作先到先得。** 如果兩個或以上 PR 處理同一個 issue 或者同一個修正，最早嗰個會優先。請將審核結果貼喺該 PR，並畀原作者時間處理。只有在較早嘅 PR 被放棄或者無法修正時，才會合併較後嘅重複 PR，或者由維護者開替代 PR。取代時請喺關閉留言講明，並鳴謝原作者。
- **描述改動。** 講清楚問題、行為變化同你測試過乜嘢。冇描述嘅 pull request 會被視為要求修改。
- **供應商支援保持通用。** 任何 OpenAI 或 Anthropic 相容端點都可以透過 model profile 運作；供應商便利支援應該以中性 preset（名稱及 base URL）或者文件 recipe 形式加入，唔可以包含供應商 logo、推廣碼、硬編碼供應商端點或者供應商專用環境變數。新 wire format 需要 schema migration、profile 儲存／載入測試，以及 live connection test。

## 檢查 Web 應用程式

使用 Node 22，並喺儲存庫根目錄執行 `bash scripts/verify.sh --web-only --keep-going`。呢個指令會檢查 TypeScript，並執行 `web/package.json` 入面每一個 `test:*` script。失敗摘要會列出重新執行每個失敗檢查嘅指令。如果希望第一個失敗就停，請省略 `--keep-going`。

加入 `--full` 可以執行 Biome 同靜態建置。Biome 需要使用 LF 行尾嘅 checkout，靜態建置就需要 POSIX shell。想重現乾淨 CI 安裝，請先執行 `(cd web && npm ci)`。除非 lockfile 比現有安裝更新，否則驗證程式會重用現有 `web/node_modules`。

每次新增 `test:*` script，都要喺 `.github/workflows/ci.yml` 嘅 `web` job 加入對應嘅 `npm run test:…` 步驟。執行 `bash scripts/test-verify.sh` 可以在唔安裝依賴嘅情況下檢查本地同 CI 指令係咪一致。

## 檢查 Go 依賴

主要 CI job 同 release build 會使用 `go.mod` 指定嘅 Go 版本。建置前，CI 同 `scripts/verify.sh --go-only` 會執行 `go mod tidy -diff` 報告過時嘅 module 檔案，並執行 `go mod verify` 檢查已下載 module cache 有冇變動。如果第一個檢查顯示有 diff，請用專案指定嘅 Go 版本執行 `go mod tidy`，並一齊審閱 `go.mod` 同 `go.sum` 嘅改動。如果現有 Windows checkout 顯示 `go.sum` 每一行都變咗，請以 LF 行尾儲存，再重試檢查。

## 更新 Docker image pin

Dockerfile 同 `docker-compose.yml` 嘅 PostgreSQL service 會使用易讀 tag 加上 digest。請定期檢查呢啲 pin 有冇上游保安更新。更新 pin 時，執行 `docker buildx imagetools inspect <image>:<tag>`，並使用頂層 index digest。提出更新前，請確認 index 包含 `linux/amd64` 同 `linux/arm64`。喺 PR 記錄舊同新 digest，方便審核者驗證。

## Issues

- 每個 issue 只處理一個問題。請包括版本或 commit、你執行過乜嘢，以及預期結果。

## 保安

- 唔好為 ARTEX 本身嘅漏洞開公開 issue。請跟 [私下報告指示](SECURITY.zh-HK.md#reporting-a-vulnerability)。
