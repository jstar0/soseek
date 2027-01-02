<h1 align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/sources-dark.webp">
  <img src="../images/sources-light.webp" width="100%" alt="soseek">
</picture>
</h1>

<p align="center"><strong>複数のサービスで同時に検索し、必要な箇所をエージェントに届けます。</strong></p>

<p align="center">
  <a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/jstar0/soseek/releases"><img src="https://img.shields.io/github/v/release/jstar0/soseek?label=soseek" alt="soseek"></a>
  <a href="../getting-started.md"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-545863" alt="macOS, Linux, Windows"></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/AGPL--3.0-545863" alt="AGPL-3.0"></a>
</p>

<p align="center"><a href="https://soseek.jstar0.com/en/">公式サイト</a>　·　<a href="#start">クイックスタート</a>　·　<a href="../README.md">ドキュメント</a>　·　<a href="https://soseek.jstar0.com/en/#film">35 秒のデモを見る（英語）</a></p>

<p align="center"><sub><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <a href="../../docs/i18n/README.zh-TW.md">繁體中文</a> · <b>日本語</b> · <a href="../../docs/i18n/README.ko.md">한국어</a> · <a href="../../docs/i18n/README.fr.md">Français</a> · <a href="../../docs/i18n/README.de.md">Deutsch</a> · <a href="../../docs/i18n/README.es.md">Español</a> · <a href="../../docs/i18n/README.pt-BR.md">Português do Brasil</a></sub></p>

soseek は、Claude Code や Codex などのエージェントで使える CLI とスキルです。検索とページの読み取りには追加のモデルは不要です。調査用モデルを接続すると、質問を丸ごと任せて出典付きの回答を受け取れます。

<a name="start"></a>

## クイックスタート

次の文を、パソコン上でコマンドを実行できるエージェントに送ってください。

```text
下のガイドに沿って soseek をインストールし、試しに検索してください。
https://soseek.jstar0.com/install.md
```

アカウント登録なしで始められます。標準設定では、Exa、Tavily、Firecrawl のうち、リクエストを処理するサービスに検索語やページの URL が送られます。キーなしの利用には IP アドレスごとの上限があります。 [プライバシーと費用](../privacy.md) · [API キーを取得する](../KEYS.md)

<details>
<summary>手動でインストール</summary>

**macOS / Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

新しいターミナルを開き、スキルを入れて検索を設定します。API キーは手元のパソコンで入力してください。

```sh
soseek skill install
soseek setup
```

キーなしでの利用を無効にする場合は、`soseek setup` の代わりに `soseek setup --no-keyless` を実行してください。

[インストール・更新・アンインストール](../getting-started.md) · [トラブルシューティング](../troubleshooting.md)

</details>

**新しい会話で試す**

> Go の HTTP クライアントにデフォルトのタイムアウトがあるか、soseek で確認してください。公式ドキュメントを引用してリンクを付けてください。

[エージェントでの使用例](../examples.md) · [サービスとモデル](../PROVIDERS.md)

## 質問から出典まで

<div align="center"><video src="https://github.com/user-attachments/assets/4f33106c-e51e-482d-8c1f-f337b704bf1f" controls></video></div>

<p align="center"><sub><a href="https://soseek.jstar0.com/en/#film">35 秒のデモを見る（英語）</a><br>1 セッションで 5 問続けて質問したところ、Claude Code のコンテキストに追加されたトークン数の中央値は、<code>soseek answer</code> を使うと標準のウェブツールより 68% 少なくなりました。 <a href="../../evals/COMPARISON.md">測定方法</a></sub></p>

### 複数のサービスで検索する

検索先を一つ選ぶことも、複数のサービスを並行して使うこともできます。soseek は各サービスの順位をもとに結果を並べ直し、同じページは一度だけ表示します。この例では、同じページが二つのサービスで見つかりました。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/search-dark.webp">
  <img src="../images/search-light.webp" width="100%" alt="3 つのサービスがそれぞれ 8 件を返し、重複する 1 件をまとめると 23 件の異なるページが残った。">
</picture>

<sub>3 つのサービスがそれぞれ 8 件を返し、重複する 1 件をまとめると 23 件の異なるページが残った。並行検索は最も遅いサービスの応答を待ち、利用した各サービスの利用枠を消費します。</sub>

### 必要な箇所だけを読む

SQLite の WAL モードでは読み取りと書き込みを同時に実行できるでしょうか。この例では、soseek が答えの載っている箇所を節見出しごと抜き出しました。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/passage-dark.webp">
  <img src="../images/passage-light.webp" width="100%" alt="約 32,000 文字の SQLite ドキュメントから、読み取りと書き込みの同時実行を説明する箇所を含む 2,277 文字が返った。">
</picture>

<sub>約 32,000 文字の SQLite ドキュメントから、読み取りと書き込みの同時実行を説明する箇所を含む 2,277 文字が返った。 2026 年 12 月の例です。返される分量はページと質問によって異なります。 <a href="https://sqlite.org/wal.html#concurrency">SQLite § 2.2</a></sub>

### 回答の根拠を原文で確認する

調査用モデルを接続すると、soseek が検索し、ページを読んで、情報源を照らし合わせます。引用リンクから元の文章を確認できます。

<a href="https://soseek.jstar0.com/en/#film"><img src="../images/overview-en.webp" width="100%" alt="エージェントが 3 つの一次資料をもとにパスワードの運用ルールを確認する様子 回答が 3 つのサイトを引用している。インクのしずくはそれぞれ一つの出典を表す。"></a>

<details>
<summary>新しい会話で試す</summary>

> soseek で SQLite の公式ドキュメントと別の情報源を照らし合わせてください。WAL モードで、同じデータベースに二つの処理から同時に書き込めますか？

**調査用モデルが必要です**

> 小規模なジョブキューでテストすべき障害ケースを soseek で調べてください。推奨するケースごとに出典を示してください。

[エージェントでの使用例](../examples.md)

</details>

## コンテキストはどのくらい増える？

Claude Code と Sonnet を使い、同じセッションで 5 問を続けて質問しました。以下は Claude Code のコンテキストに追加されたトークン数の中央値で、スキルの読み込み分も含みます。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/context-dark.webp">
  <img src="../images/context-light.webp" width="100%" alt="1 セッションの追加トークン数は、標準のウェブツールが 14,413、検索と読み取りが 6,678、answer への調査の委任が 4,655。">
</picture>

| | 1 セッションあたりの追加トークン数 | 1 問あたりの所要時間の中央値 |
|---|---:|---:|
| 標準のウェブツール | 14,413 | 11秒 |
| `search` + `read` | 6,678 (−54%) | 6秒 |
| `answer` | 4,655 (−68%) | 35秒 |

1 セッションで 1 問だけ質問したときの中央値は、標準のウェブツールが 1,555 トークン、soseek の検索と読み取りが 1,724 トークンでした。answer の数値には、別途動く調査用モデルのトークン数と料金を含みません。

[測定方法](../../evals/COMPARISON.md) · [一つのサービスと複数のサービスの比較](../../evals/COMBINED.md)

## 出典と費用を確認する

`soseek open` を実行すると、エージェントの調査内容、使用したサービス、各サービスの料金を確認できます。画像はサンプルデータです。

<a href="../ADMIN.md">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/ui/spending-en-dark.webp">
  <img src="../images/ui/spending-en-light.webp" width="100%" alt="出典と費用を確認する">
</picture>
</a>

## その他の情報

[ドキュメント](../README.md) · [インストール・更新・アンインストール](../getting-started.md) · [トラブルシューティング](../troubleshooting.md) · [プライバシーと費用](../privacy.md) · [セルフホスティング](../../deploy/README.md) · [開発に参加する](../../CONTRIBUTING.md) · [セキュリティ](../../SECURITY.md)

関連ドキュメントは英語で提供しています。

<details>
<summary>ライセンス</summary>

Copyright (C) 2026 King Star. soseek は [GNU Affero General Public License バージョン 3](../../LICENSE) に基づく自由ソフトウェアです。使用、改変、販売が可能です。他者に配布する場合や、改変版をネットワーク経由で他者に利用させる場合は、同じライセンスでソースコードを提供する必要があります。

</details>

<sub>デモでは NIST と FTC の資料（米国でパブリックドメイン）および英国 NCSC の資料（Open Government Licence v3.0）を引用しています。soseek は独立したプロジェクトで、各機関やサービス提供元との提携関係はありません。 <a href="https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/">OGL v3.0</a></sub>
