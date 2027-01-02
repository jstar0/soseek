<h1 align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/sources-dark.webp">
  <img src="../images/sources-light.webp" width="100%" alt="soseek">
</picture>
</h1>

<p align="center"><strong>同時搜尋多家服務，把相關原文帶回 AI 代理程式。</strong></p>

<p align="center">
  <a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/jstar0/soseek/releases"><img src="https://img.shields.io/github/v/release/jstar0/soseek?label=soseek" alt="soseek"></a>
  <a href="../getting-started.zh-CN.md"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-545863" alt="macOS, Linux, Windows"></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/AGPL--3.0-545863" alt="AGPL-3.0"></a>
</p>

<p align="center"><a href="https://soseek.jstar0.com/zh-cn/">官網</a>　·　<a href="#start">快速上手</a>　·　<a href="../README.zh-CN.md">文件</a>　·　<a href="https://soseek.jstar0.com/zh-cn/#film">觀看 35 秒示範影片（簡體中文）</a></p>

<p align="center"><sub><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <b>繁體中文</b> · <a href="../../docs/i18n/README.ja.md">日本語</a> · <a href="../../docs/i18n/README.ko.md">한국어</a> · <a href="../../docs/i18n/README.fr.md">Français</a> · <a href="../../docs/i18n/README.de.md">Deutsch</a> · <a href="../../docs/i18n/README.es.md">Español</a> · <a href="../../docs/i18n/README.pt-BR.md">Português do Brasil</a></sub></p>

soseek 為 Claude Code、Codex 等代理程式提供命令列工具與 Skill。搜尋、讀取網頁都無須另外設定模型。接上研究模型後，就能把整個問題交給 soseek，取得附有出處的答案。

<a name="start"></a>

## 快速上手

把下面這段話傳給能在你電腦上執行指令的代理程式。

```text
請依照下面的指南安裝 soseek，再試著搜尋一次。
https://soseek.jstar0.com/install.md
```

不用註冊就能開始。依預設設定，搜尋字詞和網頁網址會傳給處理請求的 Exa、Tavily 或 Firecrawl。免金鑰的用量依 IP 位址限制。 [隱私與費用](../privacy.zh-CN.md) · [取得 API 金鑰](../KEYS.zh-CN.md)

<details>
<summary>手動安裝</summary>

**macOS / Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

開啟新的終端機，安裝 Skill 並設定搜尋。請在自己的電腦上輸入 API 金鑰。

```sh
soseek skill install
soseek setup
```

若要停用免金鑰搜尋，請將 `soseek setup` 改成 `soseek setup --no-keyless`。

[安裝、更新與移除](../getting-started.zh-CN.md) · [疑難排解](../troubleshooting.zh-CN.md)

</details>

**開個新對話試試看**

> 請用 soseek 查一下 Go 的 HTTP 用戶端有沒有預設的逾時限制。請引用官方文件並附上連結。

[代理程式使用範例](../examples.zh-CN.md) · [搜尋服務與模型](../PROVIDERS.md)

## 從問題到原文

<div align="center"><video src="https://github.com/user-attachments/assets/5b0c9b54-93ad-4540-8d14-11b093ab2943" controls></video></div>

<p align="center"><sub><a href="https://soseek.jstar0.com/zh-cn/#film">觀看 35 秒示範影片（簡體中文）</a><br>每個工作階段連問 5 題，使用 <code>soseek answer</code> 時，Claude Code 新增的 token 數中位數比使用內建網頁工具時少了 68%。 <a href="../../evals/COMPARISON.md">測試方法</a></sub></p>

### 同時搜尋多家服務

可以指定一家搜尋服務，也可以同時查詢多家。soseek 綜合各家的排名重新排序，同一個頁面只列一次。這次搜尋有兩家找到同一個頁面。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/search-dark.webp">
  <img src="../images/search-light.webp" width="100%" alt="三家服務各回傳 8 筆結果，合併 1 筆重複項目後，剩下 23 個不同的頁面。">
</picture>

<sub>三家服務各回傳 8 筆結果，合併 1 筆重複項目後，剩下 23 個不同的頁面。同時查詢時，必須等最慢的服務回應，並分別計入各家服務的用量。</sub>

### 只讀相關段落

SQLite 在 WAL 模式下可以同時讀寫嗎？這個範例中，soseek 擷取了能回答問題的段落，並保留小節標題。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/passage-dark.webp">
  <img src="../images/passage-light.webp" width="100%" alt="SQLite 文件約有 32,000 個字元。soseek 回傳了 2,277 個字元，其中包含解釋如何同時讀寫的段落。">
</picture>

<sub>SQLite 文件約有 32,000 個字元。soseek 回傳了 2,277 個字元，其中包含解釋如何同時讀寫的段落。這是 2026 年 12 月的範例。回傳的篇幅視網頁與問題而定。 <a href="https://sqlite.org/wal.html#concurrency">SQLite § 2.2</a></sub>

### 從答案回查原文

接上研究模型後，soseek 可以幫你搜尋、閱讀並比對不同來源。點開引用連結，就能確認原文怎麼說。

<a href="https://soseek.jstar0.com/zh-cn/#film"><img src="../images/overview-zh-cn.webp" width="100%" alt="代理程式依據三份第一手資料查核密碼政策。答案引用了三個網站，每滴墨水代表一個來源。"></a>

<details>
<summary>開個新對話試試看</summary>

> 請用 soseek 比對 SQLite 官方文件與另一個來源。WAL 模式下可以有兩個寫入者同時寫入同一個資料庫嗎？

**需要研究模型**

> 請用 soseek 查一下，小型工作佇列應該測試哪些故障情境？每項建議都請附上出處。

[代理程式使用範例](../examples.zh-CN.md)

</details>

## 會用掉多少上下文？

我們使用 Claude Code 與 Sonnet，在同一個工作階段連問 5 題。以下是 Claude Code 新增的 token 數量中位數，已計入載入 Skill 的用量。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/context-dark.webp">
  <img src="../images/context-light.webp" width="100%" alt="每個工作階段新增的 token 數量，內建網頁工具為 14,413，搜尋與閱讀為 6,678，交給 answer 則為 4,655。">
</picture>

| | 每個工作階段新增的 token 數 | 每題耗時中位數 |
|---|---:|---:|
| 內建網頁工具 | 14,413 | 11 秒 |
| `search` + `read` | 6,678 (−54%) | 6 秒 |
| `answer` | 4,655 (−68%) | 35 秒 |

每個工作階段只問一題時，內建網頁工具新增 token 數的中位數為 1,555，搜尋與閱讀為 1,724。answer 的數字未計入獨立研究模型的 token 用量與費用。

[測試方法](../../evals/COMPARISON.md) · [搜尋一家與多家服務的比較](../../evals/COMBINED.md)

## 查看來源與費用

執行 `soseek open`，就能查看代理程式查了什麼、用了哪些服務，以及各家收了多少費用。圖中為示範資料。

<a href="../ADMIN.zh-CN.md">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/ui/spending-zh-cn-dark.webp">
  <img src="../images/ui/spending-zh-cn-light.webp" width="100%" alt="查看來源與費用">
</picture>
</a>

## 延伸閱讀

[文件](../README.zh-CN.md) · [安裝、更新與移除](../getting-started.zh-CN.md) · [疑難排解](../troubleshooting.zh-CN.md) · [隱私與費用](../privacy.zh-CN.md) · [自行架設](../../deploy/README.md) · [參與開發](../../CONTRIBUTING.md) · [安全性](../../SECURITY.md)

另有英文版的相關文件。

<details>
<summary>授權條款</summary>

Copyright (C) 2026 King Star。soseek 是依 [GNU Affero 通用公眾授權條款第 3 版](../../LICENSE)授權的自由軟體。你可以使用、修改或販售 soseek。若將軟體散布給他人，或讓他人透過網路使用你修改過的版本，必須依相同的授權條款向他們提供原始碼。

</details>

<sub>示範影片引用 NIST 與 FTC 的資料（在美國屬於公眾領域），以及英國 NCSC 的資料（Open Government Licence v3.0）。soseek 是獨立專案，與這些機構或服務商沒有隸屬或合作關係。 <a href="https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/">OGL v3.0</a></sub>
