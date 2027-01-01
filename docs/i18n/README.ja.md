<h1 align="center">soseek</h1>

<p align="center"><strong>AI エージェント向けの横断ウェブ検索</strong></p>

<p align="center"><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <a href="README.zh-TW.md">繁體中文</a> · <strong>日本語</strong> · <a href="README.ko.md">한국어</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <a href="README.pt-BR.md">Português do Brasil</a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/">公式サイト（英語）</a> ·
  <a href="#クイックスタート">クイックスタート</a> ·
  <a href="#エージェントの設定">エージェントの設定</a> ·
  <a href="../PROVIDERS.md">対応サービス（英語）</a> ·
  <a href="https://github.com/jstar0/soseek/releases">リリース</a>
</p>

<p align="center"><a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg" alt="CI の実行状況"></a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/#film"><img src="../images/overview-en.webp" width="100%" alt="エージェントが「ユーザーに90日ごとのパスワード変更を義務付けるべきですか？」と質問します。soseek は「いいえ」と答え、FTC、NIST、英国の NCSC の原文を引用します。"></a><br>
  <a href="https://soseek.jstar0.com/en/#film">▶ 35 秒のデモを見る（英語）</a>
</p>

エージェントは検索サービスを 1 つ指定することも、複数のサービスを同時に検索することもできます。soseek は各サービスの結果をまとめて順位を付け、同じページは一度だけ表示します。サービスを追加すると、エージェントはスキルを更新しなくても、CLI でそのサービスのオプションを確認できます。

設定値を調べるだけなら、ドキュメントの該当箇所だけを読めます。モデルを接続すると、調査を丸ごと soseek に任せることもできます。出典付きの回答が返るので、調べたページの全文をエージェントのコンテキストに入れずに済みます。

## クイックスタート

次の文を Claude Code や Codex など、パソコン上でコマンドを実行できるエージェントに送ってください。

> https://soseek.jstar0.com/install.md の説明に従って soseek をインストールし、試しに一度検索してください。

エージェントが CLI とスキルをインストールして検索サービスを設定し、実際に検索した結果を見せてくれます。

アカウントを作らなくても検索を始められます。標準では、API キーなしで Exa、Tavily、Firecrawl を利用できます。検索語と読み取るページの URL は、リクエストを処理するサービスに送られます。あるサービスに断られた場合は、次のサービスを試します。

各サービスは IP アドレスごとに利用量を制限しています。VPN、プロキシ、データセンターからのキーなしのリクエストは受け付けないことがあります。もっと検索したい場合は[無料の API キーを取得](../KEYS.md)し、`soseek setup` で追加してください。キーはパソコン上の設定画面に貼り付けます。エージェントとの会話には入力しないでください。

### 自分でインストールする

エージェントがコマンドを実行する環境でインストールします。

**macOS と Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

`soseek` が見つからない場合、macOS と Linux では `~/.local/bin` が `PATH` に含まれているか確認してください。Windows ではターミナルを開き直します。

スキルをインストールし、検索の設定画面を開きます。

```sh
soseek skill install
soseek setup
```

キーは空欄のままでも検索できます。

```sh
soseek search "Go HTTP client timeout"
```

キーなしの利用をやめるには `soseek setup --no-keyless` を実行し、自分のキーを追加します。チームで soseek を導入済みなら、CLI とスキルをインストールして[サーバーに接続](#サーバーへの接続)してください。

## エージェントの設定

新しいセッションを開き、次のように質問してみてください。

> Go の HTTP クライアントにデフォルトのタイムアウトが設定されているか、soseek で調べてください。公式ドキュメントを引用してください。

[soseek のスキル](../../skills/soseek/SKILL.md)には、検索サービスの選び方、ページの読み方、出典の確認方法が書かれています。検索とページの読み取りに別のモデルは必要ありません。soseek 自身に調査させ、出典付きの回答を受け取るには、[モデルを接続](#モデルの接続)してください。

`soseek skill install` は、Claude Code や Codex など対応エージェントのスキルディレクトリをパソコン上で探します。別のディレクトリを使うエージェントでは、場所を指定してください。

```sh
soseek skill install --dir PATH_TO_SKILLS
```

`PATH_TO_SKILLS` は、エージェントがスキルを置くディレクトリに置き換えます。soseek を更新したら、もう一度 `soseek skill install` を実行するとスキルも更新されます。

あとから検索サービスを追加しても、エージェントは CLI で使い方を確認できるため、スキルを入れ直す必要はありません。

## 検索サービスの選択

標準では、自分のキーを追加したサービスを優先し、そのうえで追加した順に使います。キーの拒否、利用枠の超過、タイムアウト、エラーが発生すると、soseek は次のサービスを試し、どこから結果を取得したかを表示します。`--provider` で指定すれば、そのサービス固有のオプションを使えます。この場合、失敗しても別のサービスには切り替わりません。

検索範囲を広げるには、複数のサービスを同時に検索します。ここでは Exa と Tavily を使います。

```sh
soseek search "Go HTTP client timeout" --providers exa,tavily
```

各サービスでの掲載順位をもとに結果を並べ替えます。複数のサービスで見つかったページは 1 件にまとめ、該当するサービス名を併記します。一部が失敗した場合も、ほかの結果と失敗したサービス名を確認できます。

`--providers all` では最大 6 サービスを並行して検索します。最も遅いサービスの応答を待ち、各サービスの料金が予算に計上されます。ほかに 2 つ以上のサービスが使える場合、Grok は対象外です。含めるには `--providers exa,tavily,grok` のように明示します。

```sh
soseek search "Go HTTP client timeout" --providers all
```

ローカルの設定は `soseek local` で確認できます。Exa、Tavily、Firecrawl、Serper、Brave、SearXNG、Jina、Grok の設定が用意されています。ページの読み取りや調査など、各サービスの対応機能は[検索サービスとモデル](../PROVIDERS.md)を参照してください。

対応サービスは今後も追加予定です。互換性のある JSON API なら、今でも [JSON ファイル 1 つで追加](../PROVIDERS.md#add-another-service-without-code)できます。`about` に「チームの業務マニュアル」などと検索対象を書いておくと、エージェントがサービスを選ぶ際の手がかりになります。

## ページの一部を読む

URL がわかっている場合は、`--about` で調べたい内容を指定すると、該当する段落と関連する見出しが返ります。単語で照合するため、ページと同じ言語で指定してください。

```sh
soseek read https://go.dev/doc/go1.27 --about "new packages, FIPS standard"
```

## モデルの接続

何度も検索が必要な調査には、ツール呼び出しに対応した OpenAI 互換モデルを接続できます。以下は OpenRouter の例です。`MODEL` をモデル名に置き換えてください。[ローカルで動かすモデル](../PROVIDERS.md#research-models)も使えます。

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek answer "What failure modes should a small job service test?"
```

`research` はモデルが集めた資料を返します。`answer` では出典番号を添えた回答も得られます。`--providers all` で最初の検索を複数のサービスに依頼し、その後はモデルが追加の調査内容を決めます。

## ベンチマーク

### 複数の検索サービスを併用すると、どんなときに役立つか

複数のサービスをまとめて検索すれば、どのサービスがその質問に向いているかを事前に判断する必要がありません。今回の測定では、一度にいくつもの項目を尋ねたときに併用の効果が最も大きくなりました。

1 問で 4 項目以上を尋ねた 33 問では、事前にリストアップした **172 項目中 148 項目**が 3 サービスの併用で見つかりました。A は 144 項目、B は 137 項目、C は 120 項目でした。残りの比較的簡単な 75 問では、併用時に見つかったのは 114 項目中 112 項目で、B 単独より 1 項目少ない結果でした。

| 検索サービス | 全項目が見つかった問題数 | 見つかった項目数 | ページ数 | 所要時間 |
| --- | ---: | ---: | ---: | ---: |
| A | 92/108 | 254/286 | 7 | 0.63 秒 |
| B | 87/108 | 250/286 | 8 | 0.46 秒 |
| C | 70/108 | 221/286 | 8 | 0.68 秒 |
| A、B、C | 93/108 | 260/286 | 20 | 1.13 秒 |

ページ数と所要時間は 1 問あたりの中央値です。どの検索方法でも既定では上位 5 件までを表示し、エージェントに返す文章量は同程度でした。併用時は各サービスの利用料金が合算されます。

soseek の改善に一度も使っていない 20 問に限ると、併用時と A 単独のどちらも 65 項目中 58 項目が見つかりました。必要な項目がすべて揃ったのは、A 単独で 17 問、併用時で 15 問でした。

評価したのは、必要な情報がエージェントに返された文章に含まれているかどうかです。エージェントの最終回答の正確さは評価していません。各検索方法につき 1 問 1 回ずつ測定しました。[測定方法とデータ](../../evals/COMBINED.md)

### Claude Code のコンテキストはどれくらい増えたか

同じセッションで 5 問を続けて質問したところ、Claude Code のコンテキストに追加されたトークン数の中央値は、標準のウェブツールを使った場合と比べて、`soseek answer` では **68%**、`soseek search` と `read` では **54%** 少なくなりました。どちらもセッションごとに soseek のスキルを 1 回読み込む際の約 619 トークンを含めています。

| 方法 | セッションあたりの追加トークン数の中央値 | 1 セッションの最大値 | 1 問あたりの所要時間の中央値 | チェックを通過した回答 |
| --- | ---: | ---: | ---: | ---: |
| `soseek answer` | 4,655 | 6,756 | 35 秒 | 80/80 |
| `soseek search` と `read` | 6,678 | 9,174 | 6 秒 | 80/80 |
| 標準のウェブツール | 14,413 | 21,661 | 11 秒 | 80/80 |

1 セッションで 1 問だけ質問した場合、`search` と `read` の追加トークン数は、標準ツールと比べて中央値では多く（1,724 対 1,555）、平均値では少なくなりました（1,911 対 2,243）。新しいセッションを始めるたびにスキルの読み込みが必要です。

Claude Code と Sonnet を使い、soseek の改善に一度も使っていない 20 問を 4 回ずつ測定しました。自動チェックの対象は事前に決めた事実です。数値は Claude Code 自身のコンテキストの増加量で、`soseek answer` が利用するリサーチモデルのトークンは含みません。

12 月 24 日にソフトウェア関連の 13 問で行った以前の測定には、スキルの読み込みに使うトークンを含めていません。[測定方法とデータ](../../evals/COMPARISON.md)

## 検索履歴と費用

ウェブコンソールから直接検索したり、ページを読んだり、質問したりできます。過去のタスクを開くと、出典のほか、各手順で使ったサービス、所要時間、費用を確認できます。

```sh
soseek open
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/console-dark.webp">
  <img alt="ウェブコンソールの回答画面。インクのしずくが引用元のサイトを表しています。" src="../images/console-light.webp">
</picture>

<sub>画面はサンプルデータです。共有サーバーのコンソールには管理者権限が必要です。</sub>

## 実行環境と予算

- **ローカル実行** — CLI が必要に応じてサービスを起動します。ループバックアドレスでのみ待ち受け、アイドル状態が 10 分続くと終了します。設定とキーは `~/.config/soseek`、タスクと結果は `~/.local/state/soseek` に保存されます。
- **チームでの利用** — [`soseekd` を自分で運用](../../deploy/README.md)し、複数の端末で共有できます。トークンと予算はユーザーごとに設定し、各サービスのキーはサーバーが保管します。
- **費用の上限** — タスクごと、日ごとに予算を設けます。サービスから報告された料金、見積額、請求額が未確定のために確保した金額を区別して記録します。最終的な金額は各社の請求書で確認してください。
- **復旧** — 接続が切れてもタスク ID で結果を取得できます。送信後に応答がなければ、CLI の案内に従って元のリクエストを再開します。保存済みのページは再取得せずに読み直せます。[一部の結果は短期間で削除されます](../PROVIDERS.md#results-that-are-not-kept)。

## サーバーへの接続

管理者からサーバーの URL と個人用アクセストークンを受け取ります。例の URL を置き換え、画面の案内に従ってトークンを入力してください。入力内容は表示されません。`doctor` は有料サービスを呼び出さずにアクセスを確認します。

```sh
soseek auth login --server https://soseek.example.com
soseek doctor --json
soseek capabilities --json
```

リモート接続には HTTPS が必要です。HTTP は `localhost` または `http://127.0.0.1:8080` のようなループバック IP でのみ使えます。ローカル環境も設定済みなら、`soseek local on` で手元の環境に切り替え、`soseek local off` でサーバーに戻せます。

## ソースからビルド

Go 1.27.1 以降が必要です。ウェブコンソールを含める場合は Node.js 24+ と pnpm を用意し、先にウェブ部分をビルドします。`soseekd` はサーバーを運用する場合のみ必要です。

```sh
./scripts/build-web.sh   # optional web console
go build -trimpath -o ./bin/soseek ./cmd/soseek
go build -trimpath -o ./bin/soseekd ./cmd/soseekd   # only for a server

mkdir -p "$HOME/.local/bin"
install -m 0755 ./bin/soseek "$HOME/.local/bin/soseek"
```

`$HOME/.local/bin` に `PATH` が通っていることを確認するか、`./bin/soseek` を直接実行します。[インストーラー](../../scripts/install.sh)は公開済みのリリースをダウンロードし、チェックサムを検証します。

## 関連ドキュメント

以下の資料は英語です。

[CLI の応用例](../../README.md#cli-examples) · [コマンド一覧](../USAGE.md) · [API キー](../KEYS.md) · [検索サービスとモデル](../PROVIDERS.md) · [費用と復旧](../COSTS-AND-RECOVERY.md) · [セルフホスティング](../../deploy/README.md) · [ウェブコンソール](../ADMIN.md) · [バックアップと復元](../../deploy/README.md#backup-restore-upgrade) · [開発・テスト・リリース](../../README.md#development) · [変更履歴](../../CHANGELOG.md) · [開発への参加](../../CONTRIBUTING.md) · [セキュリティ](../../SECURITY.md) · [ソースコード](https://github.com/jstar0/soseek)

## ライセンス

Copyright (C) 2026 King Star. soseek は [GNU Affero General Public License バージョン 3](../../LICENSE) に基づく自由ソフトウェアです。使用、改変、販売が可能です。他者に配布する場合や、改変版をネットワーク経由で他者に利用させる場合は、同じライセンスでソースコードを提供する必要があります。

<sub>各商標はそれぞれの権利者に帰属します。soseek は独立したオープンソースプロジェクトで、対応サービスの提供元との提携関係はなく、各社の推奨も受けていません。</sub>
