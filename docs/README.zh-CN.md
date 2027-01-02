# <img src="images/mark.svg" width="28" height="28" alt=""> soseek 文档

[English](README.md) · [项目首页](../README.zh-CN.md)

## 开始使用

- [安装并试搜](getting-started.zh-CN.md)适用于 macOS、Linux 和 Windows，也介绍如何在 Claude Code、Codex 里用。
- [更新](getting-started.zh-CN.md#更新)或[卸载](getting-started.zh-CN.md#停用和卸载)命令行工具和技能。
- [遇到问题](troubleshooting.zh-CN.md)里可以查命令找不到、搜索服务拒绝请求、任务中途断开等问题。

## 搜索、阅读和研究

- [使用示例](examples.zh-CN.md)演示如何核对原文、合并多家搜索结果、得到带引用的回答。
- [命令行参考（英文）](USAGE.md)列出命令、输出格式和后台任务用法。
- [搜索服务和模型（英文）](PROVIDERS.md)列出各家支持的功能，也说明怎样接入其他服务。
- [获取 API key](KEYS.zh-CN.md)介绍如何挑选服务、领取并保存 key。
- [网页控制台](ADMIN.zh-CN.md)可以查看查询记录、原文出处和费用。

## 数据、费用和实测

- [隐私与数据](privacy.zh-CN.md)说明查询会发给谁、密钥和结果存在哪里。
- [费用与恢复（英文）](COSTS-AND-RECOVERY.md)说明怎样限制开销、查看账目，以及断线后接回原来的任务。
- [实测结果（英文）](../evals/README.md)比较了 soseek 和 Agent 自带的网页工具，也说明了多家一起搜在什么情况下有帮助。

## 团队和开发者

- [连接团队服务器](getting-started.zh-CN.md#连接服务器)需要服务器地址和个人访问令牌。
- [部署指南（英文）](../deploy/README.md)介绍自建服务、配置 HTTPS 和发放令牌。[备份与恢复测试（英文）](BACKUP-ACCEPTANCE.md)记录了一次恢复过程。
- [从源码构建](getting-started.zh-CN.md#从源码构建) · [设计](../DESIGN.md) · [参与贡献](../CONTRIBUTING.md) · [更新日志](../CHANGELOG.md) · [报告安全问题](../SECURITY.md)

## 参与开发

[使用场景](SCENARIOS.md) · [Grok 接入](GROK.md) · [验收记录](ACCEPTANCE.md) · [早期评测](../evals/RESULTS.md) · [配图来源](images/README.md)

开发时运行 `go test ./...`、`go test -race ./...` 和 `go vet ./...`。测试使用本地样例。运行 `scripts/release.sh VERSION` 可以在本机构建发行包和校验文件，发布需要另外操作。
