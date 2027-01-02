<h1 align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/sources-dark.webp">
  <img src="docs/images/sources-light.webp" width="100%" alt="soseek">
</picture>
</h1>

<p align="center"><strong>让 Agent 一次搜多家，把相关原文带回对话。</strong></p>

<p align="center">
  <a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/jstar0/soseek/releases"><img src="https://img.shields.io/github/v/release/jstar0/soseek?label=soseek" alt="soseek"></a>
  <a href="docs/getting-started.zh-CN.md"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-545863" alt="macOS, Linux, Windows"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/AGPL--3.0-545863" alt="AGPL-3.0"></a>
</p>

<p align="center"><a href="https://soseek.jstar0.com/zh-cn/">官网</a>　·　<a href="#快速开始">快速开始</a>　·　<a href="docs/README.zh-CN.md">文档</a>　·　<a href="https://soseek.jstar0.com/zh-cn/#film">观看 35 秒演示</a></p>

<p align="center"><sub><a href="README.md">English</a> · <b>简体中文</b> · <a href="docs/i18n/README.zh-TW.md">繁體中文</a> · <a href="docs/i18n/README.ja.md">日本語</a> · <a href="docs/i18n/README.ko.md">한국어</a> · <a href="docs/i18n/README.fr.md">Français</a> · <a href="docs/i18n/README.de.md">Deutsch</a> · <a href="docs/i18n/README.es.md">Español</a> · <a href="docs/i18n/README.pt-BR.md">Português do Brasil</a></sub></p>

soseek 是给 Claude Code、Codex 等 Agent 用的搜索工具。安装 CLI 和 Skill，就能搜索、阅读网页。接入研究模型后，还可以把整个问题交给 soseek，得到附有出处的回答。

## 快速开始

把这两行发给能在你电脑上运行命令的 Agent。

```text
按这份指南安装 soseek，再试着搜一次。
https://soseek.jstar0.com/install.md
```

无需注册就能试用。默认由 Exa、Tavily 或 Firecrawl 接收各自处理的搜索词和网页地址，免 key 用量受 IP 限制。 [隐私与费用](docs/privacy.zh-CN.md) · [领取 API key](docs/KEYS.zh-CN.md)

<details>
<summary>手动安装</summary>

**macOS / Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

新开一个终端，安装 Skill、设置搜索服务。密钥只在自己的电脑上填写。

```sh
soseek skill install
soseek setup
```

如果只用自己的 key，把最后一条 `soseek setup` 换成 `soseek setup --no-keyless`。

[安装、更新与卸载](docs/getting-started.zh-CN.md) · [遇到问题](docs/troubleshooting.zh-CN.md)

</details>

<a name="在-agent-中使用"></a>

**开个新会话试试**

> 用 soseek 查一下，Go 的 HTTP 客户端默认设置了超时时间吗？引用官方文档并附上链接。

[Agent 使用实录](docs/examples.zh-CN.md) · [服务与模型](docs/PROVIDERS.md)

## 从问题到原文

<div align="center"><video src="https://github.com/user-attachments/assets/5b0c9b54-93ad-4540-8d14-11b093ab2943" controls></video></div>

<p align="center"><sub><a href="https://soseek.jstar0.com/zh-cn/#film">观看 35 秒演示</a><br>每个会话连问 5 题，Claude Code 使用 <code>soseek answer</code> 时新增的 token 中位数比用自带网页工具时少了 68%。 <a href="evals/COMPARISON.md">测试方法与数据</a></sub></p>

### 一次搜多家

可以指定一家，也可以让几家同时搜。soseek 综合各家的排名，同一页只列一次。下面这次搜索里，B 和 C 的第七条指向同一个网页。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/search-dark.webp">
  <img src="docs/images/search-light.webp" width="100%" alt="三家各返回 8 条，去重后共 23 个不同网页。">
</picture>

<sub>三家各返回 8 条，去重后共 23 个不同网页。并行搜索受最慢的服务影响，用量按各家分别计算。</sub>

### 读到需要的那几行

SQLite 在 WAL 模式下写入时，还能读吗？把问题和文档地址一起交给 soseek，它就能找出回答这个问题的段落，保留小节标题。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/passage-dark.webp">
  <img src="docs/images/passage-light.webp" width="100%" alt="一篇约 3.2 万字符的 SQLite 文档，返回 2,277 个字符。其中一段说明读写可以并发，同一时刻只能有一个写入者。">
</picture>

<sub>一篇约 3.2 万字符的 SQLite 文档，返回 2,277 个字符。其中一段说明读写可以并发，同一时刻只能有一个写入者。 2026 年 12 月实测。返回篇幅因网页和问题而异。 <a href="https://sqlite.org/wal.html#concurrency">SQLite § 2.2</a></sub>

### 顺着引用核对答案

接入研究模型后，soseek 能替你查找、阅读和比对多个来源。点击答案中的引用，就能回到原文。

<a href="https://soseek.jstar0.com/zh-cn/#film"><img src="docs/images/overview-zh-cn.webp" width="100%" alt="Agent 查阅三份原文，核对密码策略。回答旁边是三个来源，每滴墨代表一个网站。"></a>

<details>
<summary>开个新会话试试</summary>

> 用 soseek 对照 SQLite 官方文档和另一个来源，查一下两个写入者能不能同时写入同一个 WAL 数据库。

**需要研究模型**

> 用 soseek 研究一下，小型任务队列应该测试哪些故障？每项建议都附上出处。

[Agent 使用实录](docs/examples.zh-CN.md)

</details>

## 能省多少上下文？

我们用 Claude Code 和 Sonnet，在同一个会话里连续问五题。每种方式测了 16 个会话，比较每个会话新增的 token 中位数，计入加载 Skill 的开销。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/context-dark.webp">
  <img src="docs/images/context-light.webp" width="100%" alt="自带网页工具 14,413 个 token，搜索和阅读 6,678 个，委托作答 4,655 个。">
</picture>

| | 每个会话新增 token | 每题耗时中位数 |
|---|---:|---:|
| 自带网页工具 | 14,413 | 11 秒 |
| `search` + `read` | 6,678 (−54%) | 6 秒 |
| `answer` | 4,655 (−68%) | 35 秒 |

如果每开一个会话只问一题，自带工具反而用得更少，中位数为 1,555 个 token，搜索加阅读为 1,724 个。`answer` 还会调用研究模型，其用量和费用另计。

[测试方法与数据](evals/COMPARISON.md) · [什么时候值得搜多家？](evals/COMBINED.md)

## 查看来源和费用

运行 `soseek open`，能看到 Agent 查过什么、用了哪些服务、花了多少钱。下图使用示例数据。

<a href="docs/ADMIN.zh-CN.md">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/ui/spending-zh-cn-dark.webp">
  <img src="docs/images/ui/spending-zh-cn-light.webp" width="100%" alt="查看来源和费用">
</picture>
</a>

<a name="连接服务器"></a>

## 更多

[文档](docs/README.zh-CN.md) · [安装、更新与卸载](docs/getting-started.zh-CN.md) · [遇到问题](docs/troubleshooting.zh-CN.md) · [隐私与费用](docs/privacy.zh-CN.md) · [自部署](deploy/README.md) · [参与贡献](CONTRIBUTING.md) · [安全](SECURITY.md)

[命令示例](docs/examples.zh-CN.md#命令行示例) · [连接服务器](docs/getting-started.zh-CN.md#连接服务器) · [更新记录](CHANGELOG.md)

<details>
<summary>许可证</summary>

Copyright (C) 2026 King Star。soseek 是自由软件，采用 [GNU AGPL 第 3 版](LICENSE)。可以使用、修改，也可以收费；把它分发给别人，或者把改过的版本架成网络服务让别人用，就要按同样的协议向他们提供源码。

</details>

<sub>短片引用了 NIST 和 FTC 的美国公共领域资料，以及英国 NCSC 按《开放政府许可 3.0》发布的内容。soseek 是独立的开源项目，与这些机构和服务商没有隶属或合作关系。 <a href="https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/">OGL v3.0</a></sub>
