# soseek 遇到问题怎么办

[English](troubleshooting.md) · [文档首页](README.zh-CN.md)

## 终端找不到 soseek

- macOS 或 Linux 上，先运行 `~/.local/bin/soseek version`。如果能显示版本，把安装目录加到 shell 的 `PATH`，也可以继续用完整路径。
- Windows 上，安装好后重新打开 PowerShell。也可以直接运行 `& "$env:LOCALAPPDATA\Programs\soseek\soseek.exe" version`。
- 如果完整路径也用不了，检查安装输出以及能否下载。安装程序会校验与你的系统和处理器匹配的压缩包。如果校验失败，从 Releases 重新下载。 [安装和更新](getting-started.zh-CN.md) · [Releases](https://github.com/jstar0/soseek/releases)

## Agent 没有找到 Skill

用 Agent 执行命令时的同一个账号和环境，运行 `soseek skill install --json`。确认输出里的安装位置，再开一个新的 Agent 会话。如果没检测到你的客户端，运行 `soseek skill install --dir PATH_TO_SKILLS`，把参数换成客户端平时存放各个 Skill 的目录。

出现 `managed_elsewhere`，说明安装路径里有链接或其他特殊路径，soseek 保留了原来的文件。通过管理这条链接的工具更新对应 Skill。更新 CLI 后，可以再运行一次 `soseek skill install` 更新已安装的说明。 [在 Agent 中使用](getting-started.zh-CN.md)

## 搜索或读取网页失败

先运行 `soseek doctor`。它只检查能否连接并通过身份验证，不会调用搜索服务或模型。在本机使用时，运行 `soseek local` 看启用了哪些服务。如果连的是团队服务器，用 `soseek providers --fresh` 查看当前账号可用的服务。

| 遇到的情况 | 怎么办 |
| --- | --- |
| 本机设置提示 `no_search_service` | 运行 `soseek setup`，启用至少一家支持搜索的服务。有些服务只能读取网页。 |
| 所有免 key 服务都拒绝请求 | 免 key 用量按 IP 地址限制，VPN、代理或机房网络也可能被拒绝。可以在本机设置页添加 API key，或连接团队服务器。 [领取和添加 API key](KEYS.zh-CN.md) |
| 已配置 key 但被服务拒绝 | 到服务商的控制台检查 key 和额度。保存或测试新 key 时会发出一次验证请求，计入对应服务的用量。 |
| 同时搜几家时只返回了部分结果 | 查看提示里哪家失败了，其他服务的结果仍可用。指定 `--provider NAME` 时，该请求只使用指定的服务。 |
| 能搜，但 `research` 或 `answer` 失败 | 检查是否配置了支持工具调用的研究模型。搜索和阅读网页可以单独使用。 [配置研究模型](PROVIDERS.md#research-models) |

改完搜索设置后，先用一个公开问题试一次，看看是否返回可打开的链接和相关摘录。

```sh
soseek search "Go HTTP client timeout"
```

## 连不上团队服务器，或打不开控制台

- `doctor` 提示身份验证失败时，确认服务器地址，向管理员核对令牌是否有效。需要重新登录时，运行 `soseek auth login --server URL`，按提示输入令牌。
- 遇到 `EOF`、超时或 TLS 错误时，先看网络和代理设置。默认的 `environment` 模式会读取代理环境变量。如果所在网络允许直连，可以在 Unix shell 里用 `SOSEEK_CONNECTION=direct soseek doctor --json` 比较两种连接方式，无需再发起搜索。诊断后按所在网络要求继续使用。 [连接服务器](USAGE.md#login-and-discovery)
- 控制台的登录码过期后，重新运行 `soseek open`。没有浏览器时可以运行 `soseek open --print` 获取短时有效的私密链接，本机模式下需要在同一台电脑打开。团队服务器的控制台需要管理员权限。 [控制台使用说明](ADMIN.zh-CN.md)

## 等不到结果，如何接着查

有任务 ID 时，用 `soseek runs get RUN_ID` 查看状态，或用 `soseek runs wait RUN_ID` 继续等待。若终端给出了 pending ID，按提示执行恢复命令，例如 `soseek pending resume PENDING_ID --json`。它会用同一个服务器和令牌身份接续原来的提交。重新发一次搜索可能产生新任务和新费用。 [恢复和费用说明](COSTS-AND-RECOVERY.md)

## 反馈问题

请附上 `soseek version` 的输出、操作系统、使用本机还是团队服务器，以及去掉私密信息后的命令和报错。把私密问题和网址换成公开示例。API key、访问令牌、登录链接和完整日志请留在本机。疑似安全漏洞请走私密报告渠道。 [提交问题](https://github.com/jstar0/soseek/issues/new/choose) · [报告安全漏洞](../SECURITY.md)
