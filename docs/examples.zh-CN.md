# 在 Agent 里用 soseek

[English](examples.md) · [文档目录](README.zh-CN.md) · [开始使用](getting-started.zh-CN.md)

## Codex 读到相关原文

> 用 soseek 查一下 SQLite 的 WAL 文档。读写能同时进行吗？同一时刻最多有几个写入者？请引用回答这两个问题的原文小节。

已知文档地址时，Codex 可以用 `read --about` 直接找相关段落。这次返回的第 2.2 节说明，读写可以并发，同一时刻只能有一个写入者。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/agents/codex-zh-cn-dark.webp">
  <img src="images/agents/codex-zh-cn-light.webp" width="100%" alt="Codex 调用 soseek 的命令摘录，以及从 SQLite WAL 文档找到的并发读写说明。">
</picture>

```sh
soseek read https://sqlite.org/wal.html --about 'can readers and a writer run at the same time and how many writers can there be simultaneously'
```

`--about` 后面的内容可以用网页原文的语言来写，更容易匹配到相关词语。图中展示了实录里的命令和重新排版的输出节选。[命令和输出](images/agents/sqlite-read.txt) · [SQLite 文档第 2.2 节](https://sqlite.org/wal.html#concurrency)

## Claude Code 在一个会话里连续查五题

图中是一次公开评测的会话记录。Claude Code 先搜索，需要核对出处时再读取网页。遇到两个需要查多项事实的问题，它同时搜了几家。整场会话新增 6,676 个 token，其中 609 个用于加载技能。回答命中了事先列出的全部 13 项事实。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/agents/claude-code-zh-cn-dark.webp">
  <img src="images/agents/claude-code-zh-cn-light.webp" width="100%" alt="Claude Code 连续查五题，涉及 PostgreSQL、镓、curl、画作和欧洲杯。会话新增 6,676 个 token，命中 13 项预设事实。">
</picture>

可以把评测中的一道题发给自己的 Agent。

> curl 的 `--max-time` 和 `--connect-timeout` 分别限制什么，`--connect-timeout` 默认是多少秒？请用 soseek 查阅并引用 curl 文档。

这次会话里，Agent 用下面的命令读取 curl 文档。

```sh
soseek read https://curl.se/libcurl/c/CURLOPT_CONNECTTIMEOUT.html --about "default connect timeout value and what the connection phase includes"
```

图是单次会话的排版摘录，对应数据中的 `arm=soseek`、`group=0`、`pass=1`。其他会话和 Agent 自带工具的对照结果见评测报告。[问题和预设事实](../evals/final-questions.json) · [会话记录](../evals/sessions-2027-01-01.json) · [评测方法和结果（英文）](../evals/COMPARISON.md)

## 什么时候搜多家

直接运行 `soseek search` 时，soseek 每次尝试一家，优先使用已经配置 key 的服务。一家失败后会尝试下一家，输出会说明谁返回了结果。要指定一家并锁定本次搜索的服务，可以用 `--provider exa`。

如果第一轮没找全，或者想看看其他服务能找到哪些资料，可以指定几家一起查。`--providers all` 会并行搜索最多六家可用服务。已有至少两家其他搜索服务可用时，它会跳过 Grok。需要查 Grok 时，可用 `--providers exa,tavily,grok` 这样显式指定。

```sh
soseek search "Go HTTP client timeout" --providers exa,tavily
soseek search "Go HTTP client timeout" --providers all
```

同一个网页只列一次，结果会标明哪些服务找到了它，默认最多显示五条。各家费用分别计入本次任务。一家失败时，仍会返回其他服务找到的结果并说明失败情况。[服务说明（英文）](PROVIDERS.md#search-several-at-once) · [多家搜索实测（英文）](../evals/COMBINED.md)

## 接入研究模型

需要多轮搜索和网页阅读时，可以接入支持工具调用的 OpenAI 兼容模型。下面以 OpenRouter 为例。把 `MODEL` 换成要用的模型名，再按终端提示输入 OpenRouter key。也可以使用本机运行的模型。[模型配置说明（英文）](PROVIDERS.md#research-models)

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek research "小型任务服务应该测试哪些故障？"
soseek answer "小型任务服务应该测试哪些故障？"
```

`research` 返回模型搜集的资料，`answer` 还会写出带编号引用的回答。加上 `--providers all` 后，第一次搜索会查多家，接下来由模型决定还要查什么。

## 命令行示例

默认输出简短的文字摘要。`--json` 输出一份 JSON 结果，`--stream` 逐行输出 NDJSON 事件，最后给出结果。各种输出格式和退出状态见[命令行参考（英文）](USAGE.md)。

<details>
<summary>预览搜索计划、选择服务、读取网页</summary>

带 `--plan` 的命令会显示预计执行的操作，无需调用付费服务。其余命令会实际调用配置好的服务。

```sh
soseek search "Go HTTP client timeout" --plan --json
soseek search "Go HTTP client timeout" --json
soseek read https://go.dev/doc/ --json
```

```sh
soseek search "vector search papers" --provider exa --json
soseek search "SQLite write concurrency" --providers all --json
soseek search "recent Go releases" --provider grok --json
```

</details>

<details>
<summary>给研究设定预算和截止时间</summary>

以下参数只会收紧管理员设定的限制。任务能否在预算内完成取决于执行情况。可以用 `--mode pipeline` 选择固定的搜索和阅读流程。

```sh
soseek research "Compare SQLite and PostgreSQL for a small job service" \
  --budget-usd 0.50 --deadline 180s --json

soseek answer "What failure modes should a small job service test?" \
  --budget-usd 0.50 --deadline 180s --json
```

</details>

<details>
<summary>在后台运行任务并回看来源</summary>

把 `RUN_ID` 和 `SOURCE_ID` 换成结果中的任务和来源 ID。按 Ctrl-C 只会让命令行停止等待，任务仍会在服务上继续。

```sh
soseek research "Investigate a technical question" --detach --json
soseek runs wait RUN_ID --json
soseek runs get RUN_ID --json
```

任务仍在运行时，可以用任务 ID 请求取消。

```sh
soseek runs cancel RUN_ID
```

读取已保存的来源或取回完整的证据与任务记录。

```sh
soseek runs source RUN_ID SOURCE_ID --offset 0 --max-chars 4000 --json
soseek runs get RUN_ID --full --json
```

</details>
