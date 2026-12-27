<h1 align="center">soseek</h1>

<p align="center"><strong>面向 Agent 的聚合搜索</strong></p>

<p align="center"><a href="README.md">English</a> · <strong>简体中文</strong> · <a href="docs/i18n/README.zh-TW.md">繁體中文</a> · <a href="docs/i18n/README.ja.md">日本語</a> · <a href="docs/i18n/README.ko.md">한국어</a> · <a href="docs/i18n/README.fr.md">Français</a> · <a href="docs/i18n/README.de.md">Deutsch</a> · <a href="docs/i18n/README.es.md">Español</a> · <a href="docs/i18n/README.pt-BR.md">Português do Brasil</a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/zh-cn/">官网</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#在-agent-中使用">在 Agent 中使用</a> ·
  <a href="docs/PROVIDERS.md">支持的服务</a> ·
  <a href="https://github.com/jstar0/soseek/releases">下载</a>
</p>

<p align="center"><a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg" alt="持续集成状态"></a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/zh-cn/#film"><img src="docs/images/overview-zh-cn.webp" width="100%" alt="Agent 问「要不要强制用户每 90 天改密码？」soseek 回答「不要」，并引用了 FTC、NIST 和英国 NCSC 的原文。"></a><br>
  <a href="https://soseek.jstar0.com/zh-cn/#film">▶ 观看 35 秒演示</a>
</p>

Agent 可以指定一家搜索服务，也可以同时查几家。soseek 会把各家的结果合并排序，同一个网页只列一次。接入新服务后，Agent 通过 CLI 就能查到它的用法，不用重装 Skill。

查一个参数时，Agent 可以只读文档里相关的几段。需要查阅多个网页时，还可以把整个问题交给接入了模型的 soseek，直接拿到带出处的答案，减少上下文占用。

## 快速开始

把这句话发给 Claude Code、Codex 或其他能在你电脑上运行命令的 Agent。

> 按照 https://soseek.jstar0.com/install.md 的说明帮我装好 soseek，再试着搜一次。

Agent 会安装 CLI 和 Skill，设置搜索服务，再搜一次给你看。

不用注册就能开始搜。默认可以不填 API key 使用 Exa、Tavily 和 Firecrawl。搜索词和要读取的网址会发给处理请求的服务。一家不接受请求时，soseek 会试下一家。

各家按网络地址限制用量。在 VPN、代理或机房网络下，有些服务可能不接受免 key 请求。想多搜一些，可以[领取免费的 API key](docs/KEYS.zh-CN.md)，再运行 `soseek setup` 添加。把 key 贴到本机的设置页里，不用发给 Agent。

### 自己安装

在 Agent 能运行命令的环境里安装。

**macOS 和 Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

如果找不到 `soseek` 命令，macOS 和 Linux 用户请确认 `~/.local/bin` 已加入 `PATH`。Windows 用户请打开新的 PowerShell 窗口。

安装 Skill，打开搜索服务设置页。

```sh
soseek skill install
soseek setup
```

可以先不填 key，直接试一次。

```sh
soseek search "Go HTTP client timeout"
```

不想使用免 key 服务，可以运行 `soseek setup --no-keyless`，再添加自己的 key。如果团队已经部署了 soseek，安装 CLI 和 Skill 后直接[连接服务器](#连接服务器)即可。

<a name="用在-claude-code-和-codex-里"></a>

## 在 Agent 中使用

装好后，新开一个会话，试试这个问题。

> 用 soseek 查一下，Go 的 HTTP 客户端默认设置了超时时间吗？请引用官方文档。

[soseek Skill](skills/soseek/SKILL.md) 告诉 Agent 怎样选择搜索服务、阅读网页和核对出处。搜索和阅读网页无需另配模型。要让 soseek 自己查阅资料、写出带出处的答案，再[接入模型](#接入模型)。

`soseek skill install` 会在本机查找 Claude Code 和 Codex 等客户端的技能目录。其他支持 Agent Skills 的客户端，可以指定技能目录。

```sh
soseek skill install --dir PATH_TO_SKILLS
```

把 `PATH_TO_SKILLS` 换成客户端存放技能的目录。更新 soseek 后，再运行一次 `soseek skill install` 即可更新 Skill。

以后添加搜索服务，Agent 可以直接通过 CLI 查询用法，无需重装 Skill。

## 选择搜索服务

默认情况下，soseek 优先使用你添加了 key 的搜索服务。同类服务按接入顺序使用。如果密钥被拒、额度用尽或请求超时，它会尝试下一家，并告诉你实际用了哪一家。用 `--provider` 指定一家，就可以使用它特有的搜索选项，失败时也不会切换到别家。

想多找些资料，可以同时查几家。比如，让 Exa 和 Tavily 一起搜。

```sh
soseek search "Go HTTP client timeout" --providers exa,tavily
```

soseek 会根据网页在各家结果中的排名重新排序。几家都找到的网页只列一次，并标明是哪几家找到的。某家搜索失败时，仍会返回其他结果并指出哪家出了问题。

用 `--providers all` 可以同时查最多六家。一起查要等最慢的一家返回，费用也按各家用量累加。除 Grok 外还有至少两家搜索服务可用时，`--providers all` 会跳过 Grok。要让 Grok 也参与搜索，请在服务列表里指定它，例如 `--providers exa,tavily,grok`。

```sh
soseek search "Go HTTP client timeout" --providers all
```

用 `soseek local` 查看本机配置。soseek 内置了 Exa、Tavily、Firecrawl、Serper、Brave、SearXNG、Jina 和 Grok 的接入配置，也支持 OpenAI 兼容模型。哪些服务能搜索、读网页或做研究，见[服务与模型](docs/PROVIDERS.md)。

后续还会增加内置服务。如果你使用的服务提供符合要求的 JSON API，现在就可以[用一个 JSON 文件接入](docs/PROVIDERS.md#add-another-service-without-code)。接入服务时，可以写明它能查哪些资料，比如团队手册。Agent 选用服务时能看到这条说明。

## 阅读网页

知道网址时，可以用 `--about` 写明想找的内容。soseek 会按关键词选取相关段落，并列出相关章节。用原文的语言描述问题，通常更容易匹配。

```sh
soseek read https://go.dev/doc/go1.27 --about "new packages, FIPS standard"
```

## 接入模型

接入支持工具调用的 OpenAI 兼容模型后，Agent 可以把整个问题交给 soseek。`research` 返回收集到的资料，`answer` 还会写出答案，用编号标注出处。加上 `--providers all` 后，第一次搜索会同时查多家，接下来由模型决定还要查什么。

下面以 OpenRouter 为例。把 `MODEL` 换成支持工具调用的模型名。也可以使用[本机运行的模型](docs/PROVIDERS.md#research-models)。

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek answer "小型任务服务应该测试哪些故障？"
```

## 实测

### 同时查几家，能多找到多少网页？

测试用了 13 个关于软件版本和设置的问题。按每题找到的网页数取中位数，一家找到 **6 个**，三家合并后找到 **17 个**。两种方式默认都只显示前五条，返回给 Agent 的文字量接近，但查三家耗时更长。

| 搜索方式 | 找到的网页 | 返回给 Agent 的字符数 | 耗时 |
| --- | ---: | ---: | ---: |
| 服务 A | 6 | 1,477 | 0.8 秒 |
| 服务 A、B、C 合并 | 17 | 1,413 | 6.3 秒 |

表中均为中位数。网页数按合并结果中标明的搜索服务统计。为比较输出长度和耗时，又单独用 A 查了一遍。这项测试没有评估答案准确性。[测试方法与数据](evals/COMBINED.md)

### 回答同样的问题，Agent 的上下文增加了多少？

另一项测试让 Claude Code 用三种方式回答同样的 13 个问题，每种方式每题两遍。用 `soseek answer` 时，Claude Code 新增上下文的中位数比自带网页工具少 **42%**。

| 方式 | 新增上下文中位数（token） | 单次最多（token） | 耗时中位数 |
| --- | ---: | ---: | ---: |
| `soseek answer` | **765** | 1,231 | 28 秒 |
| `soseek search` 和 `read` | 829 | 3,494 | **14 秒** |
| 自带网页工具 | 1,320 | 6,464 | 24 秒 |

78 次回答都通过了预设的事实检查。只查一两个事实时，`search` 和 `read` 最快。需要核对多项事实时，这种方式占用的上下文可能超过自带工具。

这里仅统计 Claude Code 自己新增的上下文，不含 soseek 调用研究模型消耗的 token。开发时用过这组题来改进输出，换一组题，差距可能更小。[测试方法、局限和全部答案](evals/COMPARISON.md)

## 网页和查询记录

你也可以在浏览器里搜索、阅读网页或提问。打开一条记录，就能核对答案引用的网页，查看每一步用了哪家服务、花了多长时间、费用是多少。

```sh
soseek open
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/console-dark.webp">
  <img alt="控制台中的答案和出处，每滴墨代表一个引用的网站" src="docs/images/console-light.webp">
</picture>

<sub>图中为示例数据。界面支持中文。连接服务器时，需要管理员权限才能打开控制台。</sub>

## 运行和管理

- **本机使用。** CLI 按需在本机启动服务，只监听回环地址，空闲 10 分钟后退出。配置和密钥保存在 `~/.config/soseek`，任务和结果保存在 `~/.local/state/soseek`。
- **团队共用。** 可以在服务器上[部署 `soseekd`](deploy/README.md)，为各成员分配令牌和预算。服务端保管上游密钥。使用服务器的[网页控制台](docs/ADMIN.zh-CN.md)需要管理员权限，管理员可以查看所有成员的任务和正文。
- **控制费用。** 每个任务和每天都有预算上限。服务商上报的费用、估算费用和暂时无法确认的金额分开显示。实际账单以服务商为准。
- **恢复任务。** 断线后可以凭任务 ID 取回结果。如果提交后没有收到确认，按 CLI 的提示恢复原请求，避免重复提交。已保存的网页可再次读取，无需重新请求上游。部分服务的结果[只会短期保留](docs/PROVIDERS.md#results-that-are-not-kept)。

### 连接服务器

向管理员获取服务地址和个人访问令牌。将下面的示例地址换成实际地址，按提示输入令牌。`doctor` 检查连接和身份验证，不调用付费搜索服务。

```sh
soseek auth login --server https://soseek.example.com
soseek doctor --json
soseek capabilities --json
```

## 从源码构建

需要 Go 1.27.1 或更高版本。要包含网页控制台，还需要 Node.js 24+ 和 pnpm。只用命令行时可以跳过构建网页的步骤。

```sh
./scripts/build-web.sh   # 可选，构建网页控制台
go build -trimpath -o ./bin/soseek ./cmd/soseek
mkdir -p "$HOME/.local/bin"
install -m 0755 ./bin/soseek "$HOME/.local/bin/soseek"
```

确认 `$HOME/.local/bin` 在 `PATH` 中，或直接运行 `./bin/soseek`。

## 更多文档

[命令](docs/USAGE.md) · [领取 API key](docs/KEYS.zh-CN.md) · [服务与模型](docs/PROVIDERS.md) · [费用与恢复](docs/COSTS-AND-RECOVERY.md) · [自部署](deploy/README.md) · [网页控制台](docs/ADMIN.zh-CN.md) · [更新日志](CHANGELOG.md) · [参与贡献](CONTRIBUTING.md) · [安全](SECURITY.md)

## 许可证

Copyright (C) 2026 King Star。soseek 是自由软件，采用 [GNU AGPL 第 3 版](LICENSE)。可以使用、修改，也可以收费；把它分发给别人，或者把改过的版本架成网络服务让别人用，就要按同样的协议向他们提供源码。

<sub>文中提及的商标归各自权利人所有。soseek 是独立的开源项目，与这些服务商没有隶属或合作关系。</sub>
