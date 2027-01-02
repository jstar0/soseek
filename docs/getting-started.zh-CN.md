# 开始使用 soseek

[English](getting-started.md) · [文档目录](README.zh-CN.md)

## 让 Agent 安装

把下面两行发给 Claude Code、Codex 或其他能在你电脑上运行命令的 Agent。

```text
按这份指南安装 soseek，再试着搜一次。
https://soseek.jstar0.com/install.md
```

Agent 会安装命令行工具和技能，配置搜索，再试搜一次确认能拿到来源。装好后开个新会话，Agent 就能加载技能。

## 手动安装

在 Agent 能运行命令的环境里打开终端。安装脚本从 [Releases](https://github.com/jstar0/soseek/releases) 下载适合当前系统和处理器的版本，并核对 SHA-256 校验值。默认装到你的用户目录，无需管理员权限。

**macOS 和 Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

程序装在 `~/.local/bin`。如果终端找不到命令，可以直接运行 `~/.local/bin/soseek`，也可以在 shell 设置里把该目录加入 `PATH`。

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

程序装在 `%LOCALAPPDATA%\Programs\soseek`。新开一个终端即可使用更新后的用户 `PATH`，也可以在当前 PowerShell 里直接运行 `& "$env:LOCALAPPDATA\Programs\soseek\soseek.exe"`。

**检查版本并安装技能**

```sh
soseek version
soseek skill install
```

命令会显示技能装在了哪里。默认查找 Claude Code 的 `~/.claude/skills`，以及 Codex 等客户端使用的 `~/.agents/skills`。如果你的客户端用其他目录，把下面的 `PATH_TO_SKILLS` 换成实际目录。

```sh
soseek skill install --dir PATH_TO_SKILLS
```

## 试搜一次

运行 `soseek setup` 打开本机设置页。如果团队已经部署了 soseek，可直接[连接服务器](#连接服务器)。

首次设置会开启 Exa、Tavily、Firecrawl 的免 key 搜索和网页读取。哪家服务处理请求，哪家就会收到搜索词或网页地址。各家按网络地址限制用量，使用 VPN、代理或机房网络时可能被拒绝。[隐私与数据](privacy.zh-CN.md)

想用自己的 key，可以运行 `soseek setup --no-keyless`，再到设置页里填写。初次设置时如果没有浏览器，可以运行 `soseek setup --no-browser` 配置免 key 搜索，也可以运行 `soseek local add tavily`，按终端提示私下输入 Tavily key。[获取 API key](KEYS.zh-CN.md)

```sh
soseek search "Go HTTP client timeout"
```

看看结果里有没有相关网页的链接和摘要。搜索摘要会显示哪家服务返回了结果。如果没有找到来源，先看哪一步出了问题，再决定要不要改配置。[遇到问题](troubleshooting.zh-CN.md)

## 在 Agent 里试试

新开一个会话，发一个可以用公开资料验证的问题。

> 用 soseek 查一下，Go 的 HTTP 客户端默认设置了超时时间吗？请引用官方文档。

搜索和阅读网页无需另配模型。想让 soseek 自己查阅资料或写出带出处的回答，可以接入一个支持工具调用的模型。[使用示例](examples.zh-CN.md) · [接入研究模型（英文）](PROVIDERS.md#research-models)

## 连接服务器

向管理员获取服务器地址和个人访问令牌。把示例地址换成实际地址，在终端的隐藏提示里输入令牌。远程服务器使用 HTTPS。

```sh
soseek auth login --server https://soseek.example.com
soseek doctor --json
soseek capabilities --json
```

`doctor` 检查连接时不会调用付费服务。如果也想在本机搜索，可以先配置一家本机服务，比如运行 `soseek local add tavily --keyless`。用 `soseek local on` 切到本机，再用 `soseek local off` 切回已保存的服务器。[连接说明（英文）](USAGE.md#on-a-server) · [部署指南（英文）](../deploy/README.md)

## 更新

在同一个环境里再运行一次安装脚本，然后用 `soseek version` 检查版本，运行 `soseek skill install` 更新技能。之前用过 `--dir` 的话，仍指定同一个目录。更新后开一个新的 Agent 会话。

## 停用和卸载

运行 `soseek local stop` 可以停止本机后台服务。下次运行需要服务的命令时，它会重新启动。如果你登录了团队服务器，运行 `soseek auth logout` 可以清除此客户端保存的登录信息。要在服务器上撤销令牌，请联系管理员。

卸载时，从安装目录移除命令行程序，并在 Agent 的技能目录里移除 `soseek` 技能。如果技能由包管理器或符号链接管理，请沿用原来的管理方式。在 Windows 上也可以从用户 `PATH` 移除 soseek 的安装目录。

本机设置默认保存在 `~/.config/soseek`，历史结果保存在 `~/.local/state/soseek`。如果配置过 `XDG_CONFIG_HOME` 或 `XDG_STATE_HOME`，对应的 `soseek` 目录会在设置的路径下。以后还想沿用设置或查看历史时，保留这两个目录。要清除本机设置、凭据和结果时，再删除对应目录。[本机文件说明（英文）](USAGE.md#local-files-and-overrides)

## 从源码构建

使用 Go 1.27.1 或更新版本。要把网页控制台打进程序，还需安装 Node.js 24 和 pnpm，并在编译 Go 代码前运行 `./scripts/build-web.sh`。在仓库根目录编译。

```sh
go build -trimpath -o ./bin/soseek ./cmd/soseek
```

Windows 用 `-o ./bin/soseek.exe`。可以直接运行编译出来的程序，也可以复制到 `PATH` 中的目录。服务器程序是 `soseekd`。[部署指南（英文）](../deploy/README.md) · [参与贡献（英文）](../CONTRIBUTING.md)
