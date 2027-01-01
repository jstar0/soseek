<h1 align="center">soseek</h1>

<p align="center"><strong>為 AI 代理程式設計的整合式網頁搜尋</strong></p>

<p align="center"><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <strong>繁體中文</strong> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <a href="README.pt-BR.md">Português do Brasil</a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/zh-cn/">官網（簡體中文）</a> ·
  <a href="#快速上手">快速上手</a> ·
  <a href="#設定代理程式">設定代理程式</a> ·
  <a href="../PROVIDERS.md">支援的服務（英文）</a> ·
  <a href="https://github.com/jstar0/soseek/releases">下載</a>
</p>

<p align="center"><a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg" alt="持續整合檢查狀態"></a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/zh-cn/#film"><img src="../images/overview-zh-cn.webp" width="100%" alt="代理程式問「要不要強制使用者每 90 天更改密碼？」soseek 回答「不要」，並引用了 FTC、NIST 和英國 NCSC 的原文。"></a><br>
  <a href="https://soseek.jstar0.com/zh-cn/#film">▶ 觀看 35 秒示範影片（簡體中文）</a>
</p>

AI 代理程式可以指定一家搜尋服務，也可以一次查好幾家。soseek 會彙整搜尋結果、重新排序，同一個網頁只列一次。新增服務後，代理程式就能透過 CLI 查詢有哪些選項，不用重新安裝 Skill。

要確認某個設定值，代理程式可以只讀說明文件裡相關的幾段。接上模型後，也可以把整個問題交給 soseek，直接取得附有出處的答案。即使查閱了多個網頁，也不用把全文都放進代理程式的上下文。

## 快速上手

把這句話傳給 Claude Code、Codex 或其他能在你電腦上執行指令的代理程式。

> 按照 https://soseek.jstar0.com/install.md 的說明幫我裝好 soseek，再試著搜尋一次。

代理程式會安裝 CLI 和 Skill、設定搜尋服務，再實際搜尋一次給你看。

不必註冊就能開始搜尋。預設可以不填 API 金鑰使用 Exa、Tavily 和 Firecrawl。搜尋字詞和要讀取的網址會傳給處理要求的服務。如果有一家不接受要求，soseek 會改試下一家。

各家依 IP 位址限制用量。在 VPN、Proxy 或機房網路下，有些服務可能不接受未附金鑰的要求。想多搜尋一些，可以[申請免費的 API 金鑰](../KEYS.zh-CN.md)，再執行 `soseek setup` 加入。請把金鑰貼到本機的設定頁，不要傳給代理程式。

### 自行安裝

請在代理程式能執行指令的環境中安裝。

**macOS 和 Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

如果找不到 `soseek` 指令，請在 macOS 或 Linux 上確認 `PATH` 包含 `~/.local/bin`。在 Windows 上，請重新開啟終端機。

安裝 Skill，並開啟搜尋服務設定頁。

```sh
soseek skill install
soseek setup
```

可以先不填金鑰，直接試一次。

```sh
soseek search "Go HTTP client timeout"
```

不想使用免金鑰服務，可以執行 `soseek setup --no-keyless`，再加入自己的金鑰。如果團隊已架好 soseek，安裝 CLI 和 Skill 後[連線到伺服器](#連線到伺服器)即可。

## 設定代理程式

開啟新對話，試試看這個問題。

> 請用 soseek 查一下，Go 的 HTTP 用戶端預設有沒有逾時限制？請引用官方文件。

[soseek Skill](../../skills/soseek/SKILL.md) 會告訴代理程式如何選擇搜尋服務、讀取網頁和核對出處。搜尋和讀取網頁都不必另外設定模型。想讓 soseek 自己查資料、寫出附有出處的答案，請[接上模型](#接上模型)。

`soseek skill install` 會在本機尋找 Claude Code、Codex 等軟體的技能資料夾。如果你的代理程式使用其他資料夾，請直接指定。

```sh
soseek skill install --dir PATH_TO_SKILLS
```

請把 `PATH_TO_SKILLS` 換成代理程式存放技能的資料夾。更新 soseek 後，再執行一次 `soseek skill install`，就會一併更新 Skill。

之後加入搜尋服務時，代理程式可以透過 CLI 查詢用法，不必重新安裝 Skill。

## 選擇搜尋服務

soseek 預設優先使用你加入了金鑰的搜尋服務，同類服務依加入順序使用。若金鑰遭拒、額度用完、要求逾時或服務回報錯誤，soseek 會改試下一家，並告訴你最後由哪一家回覆。用 `--provider` 指定一家，就能使用該服務特有的選項。這次查詢即使失敗也不會換別家。

想擴大搜尋範圍，可以同時查幾家，例如 Exa 和 Tavily。

```sh
soseek search "Go HTTP client timeout" --providers exa,tavily
```

soseek 會依照各家搜尋結果的排名重新排序。若多家服務找到同一個網頁，清單上只會列一次，並註明是哪幾家找到的。若其中一家查詢失敗，仍會列出其他結果，並註明是哪一家出了問題。

`--providers all` 最多可同時查六家。整體耗時取決於最慢的服務，各家的費用都會計入預算。若另有至少兩家搜尋服務可用，soseek 會略過 Grok。要一併查詢，請明確指定，例如 `--providers exa,tavily,grok`。

```sh
soseek search "Go HTTP client timeout" --providers all
```

執行 `soseek local` 可查看本機設定。soseek 內建 Exa、Tavily、Firecrawl、Serper、Brave、SearXNG、Jina 和 Grok 的設定範本。哪些服務能讀取網頁或進一步查證，請見[搜尋服務與模型](../PROVIDERS.md)。

之後還會加入更多範本。只要服務的 JSON API 格式相容，現在就能[用一個 JSON 檔案新增服務](../PROVIDERS.md#add-another-service-without-code)。新增時可用 `about` 註明搜尋範圍，例如「團隊手冊」，方便代理程式選擇。

## 閱讀網頁

已經知道網址時，用 `--about` 寫下想找的內容，就能取得相關段落和章節標題。soseek 會比對字詞，建議使用網頁原文的語言。

```sh
soseek read https://go.dev/doc/go1.27 --about "new packages, FIPS standard"
```

## 接上模型

問題需要分好幾次查詢時，可以接上相容於 OpenAI API 且支援工具呼叫的模型。以下以 OpenRouter 為例，請將 `MODEL` 換成模型名稱。也可以[在自己的電腦上執行模型](../PROVIDERS.md#research-models)。

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek answer "What failure modes should a small job service test?"
```

`research` 會傳回模型蒐集的資料，`answer` 還會整理答案，並以編號標示出處。加上 `--providers all` 後，第一次搜尋會同時查詢多家服務，後續由模型決定還要查什麼。

## 實測結果

### 什麼時候值得同時查幾家搜尋服務？

同時查幾家，就不用事先猜哪一家更適合眼前這個問題。在這次測試裡，一次問好幾件事時，合併搜尋能多找到一些事實。

有 33 道題，每題問四件事以上。事先列出的 172 項事實，三家一起查找到了 **148 項**，A 找到 144 項，B 找到 137 項，C 找到 120 項。其餘 75 題比較簡單，要查的 114 項事實，三家一起查找到了 112 項，比單獨使用 B 少一項。

| 搜尋服務 | 事實齊全的題數 | 找到的事實 | 找到的網頁 | 耗時 |
| --- | ---: | ---: | ---: | ---: |
| A | 92/108 | 254/286 | 7 | 0.63 秒 |
| B | 87/108 | 250/286 | 8 | 0.46 秒 |
| C | 70/108 | 221/286 | 8 | 0.68 秒 |
| A、B、C 合併 | 93/108 | 260/286 | 20 | 1.13 秒 |

網頁數和耗時取每題的中位數。四種方式預設都最多顯示前五筆結果，傳給代理程式的文字量相近。同時查詢多家服務時，各家的費用會累加。

單看從未用來改進 soseek 的 20 道新題，三家一起查和單獨使用 A 都找到了 65 項事實中的 58 項。事實齊全的題目，A 有 17 道，三家一起查有 15 道。

測試檢查的是這些事實有沒有出現在傳給代理程式的文字裡，沒有評估代理程式最後是否答對。每種方式每題只測了一次。[測試方法與資料](../../evals/COMBINED.md)

### 使用 soseek 時，Claude Code 的上下文增加了多少？

在同一個工作階段裡連問五題，Claude Code 每個工作階段新增的上下文以中位數計算，使用 `soseek answer` 比使用內建網頁工具少 **68%**，使用 `soseek search` 和 `read` 少 **54%**。兩種方式都計入了每個工作階段讀取一次 Skill 的開銷，約 619 個 token。

| 方式 | 每個工作階段新增 token 中位數 | 單一工作階段最多 | 每題耗時中位數 | 通過檢查的回答 |
| --- | ---: | ---: | ---: | ---: |
| `soseek answer` | 4,655 | 6,756 | 35 秒 | 80/80 |
| `soseek search` 和 `read` | 6,678 | 9,174 | 6 秒 | 80/80 |
| 內建網頁工具 | 14,413 | 21,661 | 11 秒 | 80/80 |

如果每個工作階段只問一題，`search` 和 `read` 新增的上下文以中位數計算較多（1,724 對 1,555 個 token），以平均數計算較少（1,911 對 2,243 個 token）。每開一個新的工作階段，都要重新載入 Skill。

我們用 Claude Code 和 Sonnet 測試了四輪，每輪 20 題。這些題目先前都沒有用來改進 soseek。程式只檢查事先列出的事實。表中只統計 Claude Code 自己新增的上下文，不含 `soseek answer` 呼叫研究模型所用的 token。

12 月 24 日的舊測試用了 13 個軟體問題，當時沒有計入載入 Skill 的開銷。[測試方法與資料](../../evals/COMPARISON.md)

## 查詢紀錄與費用

你可以直接在瀏覽器裡搜尋、讀取網頁或提問。開啟過去的工作紀錄，就能核對出處，查看代理程式每一步用了哪家服務、花了多久、費用多少。

```sh
soseek open
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/console-dark.webp">
  <img alt="網頁管理介面中的答案與出處，每滴墨水代表一個引用的網站。" src="../images/console-light.webp">
</picture>

<sub>畫面使用範例資料。連線到共用伺服器時，須具備管理員權限才能開啟網頁管理介面。</sub>

## 執行環境與費用管理

- **本機執行。** CLI 會視需要啟動服務，只接受本機迴路位址的連線，閒置 10 分鐘後自動結束。設定和金鑰存放在 `~/.config/soseek`，工作紀錄和結果則在 `~/.local/state/soseek`。
- **團隊共用。** 可以[自行架設 `soseekd`](../../deploy/README.md)，讓多人或多台電腦共用。每位使用者都有自己的權杖和預算，由伺服器保管各家服務的金鑰。
- **費用上限。** 每項工作和每天都設有預算。服務商回報的費用、估算金額、尚未確認而暫時預留的金額會分開列出。實際費用以服務商的帳單為準。
- **工作復原。** 斷線後可以用工作 ID 取回結果。若送出後沒收到確認，請依 CLI 提示繼續處理原先的請求。已儲存的網頁可重複閱讀，不必再次呼叫服務。[部分結果只會短暫保留](../PROVIDERS.md#results-that-are-not-kept)。

## 連線到伺服器

向管理員索取伺服器網址和個人存取權杖。將範例網址換成實際網址，再依提示輸入權杖。輸入的內容不會顯示在畫面上。`doctor` 會檢查連線和權限，不會呼叫付費服務。

```sh
soseek auth login --server https://soseek.example.com
soseek doctor --json
soseek capabilities --json
```

遠端連線須使用 HTTPS。只有 `localhost` 或本機迴路 IP 位址可用 HTTP，例如 `http://127.0.0.1:8080`。如果也設定了本機服務，可用 `soseek local on` 切到本機，用 `soseek local off` 切回伺服器。

## 從原始碼建置

需要 Go 1.27.1 以上版本。若要包含網頁管理介面，請先安裝 Node.js 24+ 和 pnpm，再建置網頁。只有伺服器需要 `soseekd`。

```sh
./scripts/build-web.sh   # optional web console
go build -trimpath -o ./bin/soseek ./cmd/soseek
go build -trimpath -o ./bin/soseekd ./cmd/soseekd   # only for a server

mkdir -p "$HOME/.local/bin"
install -m 0755 ./bin/soseek "$HOME/.local/bin/soseek"
```

請確認 `PATH` 包含 `$HOME/.local/bin`，或直接執行 `./bin/soseek`。[安裝指令碼](../../scripts/install.sh)會下載已發行的版本並驗證檢查碼。

## 延伸閱讀

以下文件以英文撰寫。[網頁管理介面](../ADMIN.md)另有[簡體中文版](../ADMIN.zh-CN.md)。

[進階指令範例](../../README.md#cli-examples) · [CLI 使用說明](../USAGE.md) · [API 金鑰](../KEYS.zh-CN.md) · [搜尋服務與模型](../PROVIDERS.md) · [費用與工作復原](../COSTS-AND-RECOVERY.md) · [自行架設](../../deploy/README.md) · [備份與還原](../../deploy/README.md#backup-restore-upgrade) · [開發、測試與發行](../../README.md#development) · [更新紀錄](../../CHANGELOG.md) · [參與開發](../../CONTRIBUTING.md) · [安全性](../../SECURITY.md) · [原始碼](https://github.com/jstar0/soseek)

## 授權條款

Copyright (C) 2026 King Star。soseek 是依 [GNU Affero 通用公眾授權條款第 3 版](../../LICENSE)授權的自由軟體。你可以使用、修改或販售 soseek。若將軟體散布給他人，或讓他人透過網路使用你修改過的版本，必須依相同的授權條款向他們提供原始碼。

<sub>所有商標均屬各自權利人所有。soseek 是獨立的開放原始碼專案，與支援的服務商沒有隸屬關係，也未獲其背書。</sub>
