# soseek

soseek 替编程 Agent 上网查资料，少占它的上下文。可以只取相关段落，也可以直接拿到带出处的答案。搜索服务和模型自己选，花费有上限。在终端里也能直接用。

[English](README.md)

## 快速开始

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
soseek local add exa
soseek search "Go HTTP client timeout"
```

Windows 用这条命令安装：`irm https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | iex`

`local add` 会让你输入 key；如果设置了 `EXA_API_KEY`，就直接使用。没有 key，可以免费接自己的 [SearXNG](docs/PROVIDERS.md)。本机模式需要 0.3.0 或更高版本。

带着问题读网页，只拿需要的部分：

```sh
soseek read https://go.dev/doc/go1.27 --about "new packages, FIPS standard"
```

想让 Agent 自己来查，见[用在 Claude Code 和 Codex 里](#用在-claude-code-和-codex-里)。

再加一个模型，就能把整个问题交给它。支持函数调用的 OpenAI 兼容接口都可以，包括你自己电脑上的模型：

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek answer "小型任务服务应该测试哪些故障？"
```

想看 Agent 查过什么、花了多少、哪个服务出了问题，打开网页控制台：

```sh
soseek open
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/console-dark.webp">
  <img alt="控制台：一个答案和它的来源；每个水滴是答案依据的一个网站" src="docs/images/console-light.webp">
</picture>

<sub>图中为示例数据。界面支持中文。</sub>

`soseek local` 查看当前配置。Exa、Tavily、Firecrawl、Serper、Brave、SearXNG、Jina、Grok 和 OpenAI 兼容模型可以直接按名字添加，其他服务[写一个 JSON 文件](docs/PROVIDERS.md)就能接入。

## 用在 Claude Code 和 Codex 里

先按上面的步骤让 `soseek search` 能用，再把 [Skill](skills/soseek/SKILL.md) 放进 Agent 的 skills 目录。

Claude Code：

```sh
curl -fsSL --create-dirs -o ~/.claude/skills/soseek/SKILL.md https://raw.githubusercontent.com/jstar0/soseek/main/skills/soseek/SKILL.md
```

Codex：

```sh
curl -fsSL --create-dirs -o ~/.agents/skills/soseek/SKILL.md https://raw.githubusercontent.com/jstar0/soseek/main/skills/soseek/SKILL.md
```

新开一个会话，试着问：“用 soseek 查一下，Go 的 HTTP 客户端默认有没有超时？”其他 Agent 用同一个文件，放进各自的 skills 目录。

## 在哪里运行

- **自己的电脑**：执行命令时自动在本机启动服务，空闲 10 分钟后退出。key 和结果保存在 `~/.config/soseek` 和 `~/.local/state/soseek`，只有你能读。
- **服务器**：`soseekd` 是同一个服务，适合团队或多台电脑共用，每人有自己的令牌和预算。见[自部署](deploy/README.md)。

## 你能得到什么

- **来源可查**：每条结果都带网址，答案标注来源编号。已保存的网页可以反复读，不再花钱。
- **自己选搜索和模型**：可以指定一家，也可以多家合并，还能用各家的特有参数。
- **花费有上限**：每个任务、每天都有限额。实际上报、估算和未知的费用分开显示。
- **断线不丢**：关掉终端，之后再取结果。响应丢失时可以找回，不会重复付费。
- **缺什么说什么**：结果不完整时会写明缺口。

## 和 Agent 自带搜索相比

让 Claude Code 用三种方式回答 13 个问题，每题两遍，78 次全部通过事先写好的事实检查。

| | 占用 Agent 上下文 | 单次最多 | 耗时 |
| --- | --- | --- | --- |
| `soseek answer` | **765 token** | 1,231 | 28 秒 |
| `soseek search` 和 `read` | 829 token | 3,494 | **14 秒** |
| 自带搜索 | 1,320 token | 6,464 | 24 秒 |

表中是中位数。只查一两个事实时，`search` 最快。一个问题包含很多部分时，它占的上下文比自带搜索多，这时更适合用 `answer`。[方法、局限和全部答案](evals/COMPARISON.md)。

## 从源码构建

需要 Go 1.27.1 或更高版本：

```sh
./scripts/build-web.sh   # 网页控制台，需要 Node.js 24+ 和 pnpm；不需要可跳过
go build -trimpath -o ./bin/soseek ./cmd/soseek
install -m 0755 ./bin/soseek "$HOME/.local/bin/soseek"
```

## 更多文档

[命令](docs/USAGE.md) · [服务与模型](docs/PROVIDERS.md) · [费用与恢复](docs/COSTS-AND-RECOVERY.md) · [自部署](deploy/README.md) · [网页控制台](docs/ADMIN.md) · [更新日志](CHANGELOG.md) · [参与贡献](CONTRIBUTING.md) · [安全](SECURITY.md)

## 许可证

Copyright (C) 2026 King Star。soseek 是自由软件，采用 [GNU AGPL 第 3 版](LICENSE)。可以使用、修改，也可以收费；把它分发给别人，或者把改过的版本架成网络服务让别人用，就要按同样的协议向他们提供源码。
