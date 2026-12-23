# soseek

给编程 Agent 和终端用的联网搜索与研究工具。用自己的 key，接任意模型，来源可查，花费有上限。

[English](README.md)

## 快速开始

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
soseek local add exa
soseek search "Go HTTP client timeout"
```

`local add` 会让你输入 key；如果设置了 `EXA_API_KEY`，就直接使用。本机模式需要 0.3.0 或更高版本，支持 macOS 和 Linux。该版本出现在[发布页](https://github.com/jstar0/soseek/releases)之前，请[从源码构建](#从源码构建)。

再加一个模型，就能把整个问题交给它。支持函数调用的 OpenAI 兼容接口都可以，包括你自己电脑上的模型：

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek answer "小型任务服务应该测试哪些故障？"
```

`soseek local` 查看当前配置。Exa、Tavily、Firecrawl、Serper、Brave、SearXNG、Jina、Grok 和 OpenAI 兼容模型可以直接按名字添加，其他服务[写一个 JSON 文件](docs/PROVIDERS.md)就能接入。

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

让 Claude Code 用三种方式回答 13 个有标准答案的问题，39 次全部答对。

| | 耗时中位数 | 占用 Agent 上下文 |
| --- | --- | --- |
| `soseek search` 和 `read` | 13 秒 | 2,993 token |
| 自带搜索 | 18 秒 | 1,579 token |
| `soseek answer` | 44 秒 | 1,730 token |

soseek 搜索更快，但不省上下文，因为 Claude Code 自带的工具已经会总结网页。如果你想自己掌握服务、模型、来源和费用，或者你的 Agent 没有联网工具，就适合用 soseek。这只是一次小规模测试，[方法和局限](evals/COMPARISON.md)都写明了。

## 从源码构建

需要 Go 1.27.1 或更高版本：

```sh
go build -trimpath -o ./bin/soseek ./cmd/soseek
install -m 0755 ./bin/soseek "$HOME/.local/bin/soseek"
```

## 更多文档

[命令](docs/USAGE.md) · [服务与模型](docs/PROVIDERS.md) · [费用与恢复](docs/COSTS-AND-RECOVERY.md) · [自部署](deploy/README.md) · [管理面板](docs/ADMIN.md) · [更新日志](CHANGELOG.md) · [参与贡献](CONTRIBUTING.md) · [安全](SECURITY.md)

## 许可证

[GNU AGPL 第 3 版](LICENSE)
